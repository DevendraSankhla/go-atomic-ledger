package adapters

import (
	"context"
	"sync"

	"github.com/DevendraSankhla/go-atomic-ledger/order-service/internal/order"
)

type MemoryOrderRepo struct {
	mu     *sync.Mutex
	orders map[string]order.Order
}

func NewMemoryOrderRepo(mu *sync.Mutex, orders map[string]order.Order) *MemoryOrderRepo {
	return &MemoryOrderRepo{
		mu:     mu,
		orders: orders,
	}
}

func (r *MemoryOrderRepo) Save(ctx context.Context, o order.Order) error {
	return nil
}
func (r *MemoryOrderRepo) FindById(ctx context.Context, id string) (order.Order, error) {
	return order.Order{}, nil
}
func (r *MemoryOrderRepo) CheckStatus(ctx context.Context, id string) (string, error) {
	return "", nil
}
