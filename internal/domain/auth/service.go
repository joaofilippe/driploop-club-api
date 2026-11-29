package auth

import (
	"context"

	authmodel "github.com/joaofilippe/driploop-club-api/internal/domain/auth/model"
)

type Service interface {
	Login(ctx context.Context, input authmodel.LoginInput) (*authmodel.TokenOutput, error)
	LoginByUsername(ctx context.Context, input authmodel.UsernameLoginInput) (*authmodel.TokenOutput, error)
	Lookup(ctx context.Context, input authmodel.LookupInput) ([]authmodel.AccountInfo, error)
}
