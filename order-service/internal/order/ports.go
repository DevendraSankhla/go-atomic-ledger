package order

import "context"

type OrderUseCase interface {
	CreateOrder(ctx context.Context, id string, amount int) (Order, error)
	CheckOrderStatus(ctx context.Context, id string) (string, error)
}

type OrderRepository interface {
	Save(ctx context.Context, o Order) error
	FindById(ctx context.Context, id string) (Order, error)
	CheckStatus(ctx context.Context, id string) (string, error)
}
