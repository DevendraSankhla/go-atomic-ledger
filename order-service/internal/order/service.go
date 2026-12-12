package order

import "context"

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
