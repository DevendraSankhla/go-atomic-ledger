package order

import "errors"

var (
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrAmountNotValid    = errors.New("Amount not valid")
)

type Order struct {
	ID     string
	Amount int64
	status string
}
