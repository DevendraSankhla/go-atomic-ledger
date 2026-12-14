package order

import (
	"context"
)

type OrderService struct {
	repo OrderRepository
}

func NewService(repo OrderRepository) *OrderService {
	return &OrderService{repo: repo}
}

func (o *OrderService) CreateOrder(ctx context.Context, id string, amount int) (Order, error) {
	return Order{}, nil
}

func (o *OrderService) CheckOrderStatus(ctx context.Context, id string) (string, error) {
	return "", nil
}

func (o *OrderService) HealthName() string {
	return "order_service"
}

func (o *OrderService) CheckHealth(ctx context.Context) error {
	//return errors.New("someIssue")
	return nil
}
