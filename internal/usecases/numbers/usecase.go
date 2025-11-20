package numbers

import (
	"context"
)

type UseCases struct {
	numbersRepo Repository
}

func New(repo Repository) *UseCases {
	return &UseCases{numbersRepo: repo}
}

func (uc *UseCases) AddNumber(ctx context.Context, value int) error {
	return uc.numbersRepo.AddNumber(ctx, value)
}

func (uc *UseCases) GetNumbersSorted(ctx context.Context) ([]int, error) {
	return uc.numbersRepo.GetNumbersSorted(ctx)
}
