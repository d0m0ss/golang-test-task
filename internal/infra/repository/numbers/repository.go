package numbers

import (
	"context"
	"fmt"
	"task/internal/infra/repository"
)

type Repository struct {
	BaseRepository *repository.BaseRepository
}

func New() *Repository {
	baseRepo, err := repository.NewBaseRepository()
	if err != nil {
		panic(fmt.Errorf("error initializing base repository: %w", err))
	}
	return &Repository{BaseRepository: baseRepo}
}

func (r *Repository) AddNumber(ctx context.Context, value int) error {
	_, err := r.BaseRepository.DB.ExecContext(ctx, AddNumber, value)
	if err != nil {
		return fmt.Errorf("insert number: %w", err)
	}
	return nil
}

func (r *Repository) GetNumbersSorted(ctx context.Context) ([]int, error) {
	var numbers []int
	err := r.BaseRepository.DB.SelectContext(ctx, &numbers, GetNumbersSorted)
	if err != nil {
		return nil, fmt.Errorf("select numbers: %w", err)
	}
	return numbers, nil
}
