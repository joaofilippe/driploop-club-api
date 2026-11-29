package customer

import (
	"context"

	"github.com/joaofilippe/driploop-club-api/internal/domain/customer/model"
)

type Service interface {
	Create(ctx context.Context, input model.CreateCustomerInput) (*model.Customer, error)
	GetByID(ctx context.Context, id string) (*model.Customer, error)
	Update(ctx context.Context, input model.UpdateCustomerInput) (*model.Customer, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter model.Filter) (*model.PaginatedList, error)
}
