package main

import (
	"context"
	"log"
	"net/http"

	"github.com/DevendraSankhla/go-atomic-ledger/order-service/internal/order"
	"github.com/DevendraSankhla/go-atomic-ledger/order-service/internal/order/adapters"
)

func main() {
	repo := adapters.NewMemoryOrderRepo()
	orderService := order.NewService(repo)

	_, _ = orderService.CreateOrder(context.Background(), "1", 200)

	httpHandler := adapters.NewHTTPHandler(orderService)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /createorder", httpHandler.HandleCreateOrder)

	log.Println("Order API listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
