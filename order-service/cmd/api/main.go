package main

import (
	"context"
	"errors"
	"log"
	"net/http"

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
	internalMux.HandleFunc("GET /livz", healthHandler.Livez)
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

	select {
	case err := <-errCh:
		log.Fatal("server failed unexpectedly", "error", err)
	}
}
