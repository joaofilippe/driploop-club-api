package usecase

import (
	"context"

	"github.com/joaofilippe/driploop-club-api/internal/domain/subscription"
)

type DeleteSubscriptionUseCase struct {
	repo subscription.Repository
}

func NewDeleteSubscriptionUseCase(repo subscription.Repository) *DeleteSubscriptionUseCase {
	return &DeleteSubscriptionUseCase{repo: repo}
}

func (uc *DeleteSubscriptionUseCase) Execute(ctx context.Context, id string) error {
	return uc.repo.Delete(ctx, id)
}
