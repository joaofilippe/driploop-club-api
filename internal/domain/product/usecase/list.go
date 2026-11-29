package usecase

import (
	"context"

	"github.com/joaofilippe/driploop-club-api/internal/domain/product"
	"github.com/joaofilippe/driploop-club-api/internal/domain/product/model"
)

type ListProductsUseCase struct {
	repo product.Repository
}

func NewListProductsUseCase(repo product.Repository) *ListProductsUseCase {
	return &ListProductsUseCase{repo: repo}
}

func (uc *ListProductsUseCase) Execute(ctx context.Context, filter model.Filter) (*model.PaginatedList, error) {
	return uc.repo.List(ctx, filter)
}
