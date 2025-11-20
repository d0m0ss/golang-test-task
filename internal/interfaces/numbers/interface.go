package numbers

import (
	"context"
)

type UseCases interface {
	AddNumber(ctx context.Context, value int) error
	GetNumbersSorted(ctx context.Context) ([]int, error)
}
