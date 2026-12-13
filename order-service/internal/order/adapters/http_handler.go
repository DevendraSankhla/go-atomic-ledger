package adapters

import (
	"encoding/json"
	"net/http"

	"github.com/DevendraSankhla/go-atomic-ledger/order-service/internal/order"
)

type HTTPHandler struct {
	orderUseCase order.OrderUseCase
}

func NewHTTPHandler(o order.OrderUseCase) *HTTPHandler {
	return &HTTPHandler{orderUseCase: o}
}

type OrderRequest struct {
	ID     int   `json:"id"`
	Amount int64 `json:"amount"`
}

func (h *HTTPHandler) HandleCreateOrder(w http.ResponseWriter, r *http.Request) {
	var orderReq order.Order
	if err := json.NewDecoder(r.Body).Decode(&orderReq); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	order, err := h.orderUseCase.CreateOrder(r.Context(), orderReq.ID, int(orderReq.Amount))
	if err != nil {
		return
	}

	data, err := json.Marshal(order)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}
