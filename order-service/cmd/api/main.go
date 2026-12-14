package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/DevendraSankhla/go-atomic-ledger/order-service/internal/order"
	"github.com/DevendraSankhla/go-atomic-ledger/order-service/internal/order/adapters"
	"github.com/DevendraSankhla/go-atomic-ledger/order-service/internal/platform/health"
)

func main() {
	repo := adapters.NewMemoryOrderRepo()
	orderService := order.NewService(repo)

	_, _ = orderService.CreateOrder(context.Background(), "1", 200)

	httpHandler := adapters.NewHTTPHandler(orderService)

	publicMux := http.NewServeMux()
	publicMux.HandleFunc("POST /createorder", httpHandler.HandleCreateOrder)

	publicServer := &http.Server{
		Addr:    ":8080",
		Handler: publicMux,
	}

	healthHandler := health.NewHealthHandler(orderService)
	internalMux := http.NewServeMux()
	internalMux.HandleFunc("GET /livez", healthHandler.Livez)
	internalMux.HandleFunc("GET /readyz", healthHandler.Readyz)

	internalServer := &http.Server{
		Addr:    ":8081",
		Handler: internalMux,
	}

	errCh := make(chan error, 2)

	go func() {
		log.Println("Order API listening on :8080")
		if err := publicServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	go func() {
		log.Println("Health API listening on :8081")
		if err := internalServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		log.Fatal("server failed unexpectedly", "error", err)
		os.Exit(1)
	case sig := <-shutdown:
		log.Println("shutdown signal recieved", sig.String())
		healthHandler.MarkDraining()

		log.Println("waiting for endpoint propogation")
		time.Sleep(2 * time.Second)

		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		if err := publicServer.Shutdown(ctx); err != nil {
			log.Fatal("graceful shutdown failed.", orderService.HealthName())
			publicServer.Close()
			os.Exit(1)
		}

		if err := internalServer.Shutdown(ctx); err != nil {
			log.Fatal("graceful shutdown failed.")
			internalServer.Close()
			os.Exit(1)
		}

		log.Println("server gracefully closed.")
	}
}
