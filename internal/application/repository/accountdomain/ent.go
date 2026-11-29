package repository

import (
	"context"

	"github.com/joaofilippe/driploop-club-api/ent"
	entaccountdomain "github.com/joaofilippe/driploop-club-api/ent/accountdomain"
	"github.com/joaofilippe/driploop-club-api/internal/domain/accountdomain"
)

type AccountDomainEntRepository struct {
	client *ent.Client
}

func NewAccountDomainEntRepository(client *ent.Client) accountdomain.Repository {
	return &AccountDomainEntRepository{client: client}
}

func (r *AccountDomainEntRepository) GetByDomain(ctx context.Context, domain string) (*accountdomain.Info, error) {
	d, err := r.client.AccountDomain.Query().
		Where(entaccountdomain.DomainEQ(domain)).
		WithAccount().
		Only(ctx)
	if err != nil {
		return nil, err
	}
	return &accountdomain.Info{
		Slug: d.Edges.Account.Slug,
		Name: d.Edges.Account.Name,
	}, nil
}
