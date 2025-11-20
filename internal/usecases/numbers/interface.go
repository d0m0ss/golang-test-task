package numbers

import (
	"context"
)

type Repository interface {
	AddNumber(ctx context.Context, value int) error
	GetNumbersSorted(ctx context.Context) ([]int, error)
}
