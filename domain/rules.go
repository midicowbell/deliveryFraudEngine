package domain

import "context"

type Rule interface {
	Name() string
	Evaluate(ctx context.Context, order *Order) (int, error)
}
