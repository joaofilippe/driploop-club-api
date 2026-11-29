package database

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"github.com/joaofilippe/driploop-club-api/ent"
	_ "modernc.org/sqlite"
)

func TestTenantSchemaName(t *testing.T) {
	id := "550e8400-e29b-41d4-a716-446655440000"
	got := tenantSchemaName(id)
	want := "account_550e8400_e29b_41d4_a716_446655440000"
	if got != want {
		t.Fatalf("tenantSchemaName(%q) = %q, want %q", id, got, want)
	}
}

func TestTenantClientManager_ResolveAndIsAccountAccessible(t *testing.T) {
	db, err := sql.Open("sqlite", "file:tenant_manager_test?mode=memory&cache=shared&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.SQLite, db)))
	t.Cleanup(func() { client.Close() })

	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	plan, err := client.AccountPlan.Create().
		SetID(uuid.New()).
		SetName("Basic").
		SetPrice(10).
		SetActive(true).
		Save(ctx)
	if err != nil {
		t.Fatalf("create account plan: %v", err)
	}

	activeAcc, err := client.Account.Create().
		SetID(uuid.New()).
		SetName("Demo").
		SetEmail("demo@demo.com").
		SetDocument("00.000.000/0001-00").
		SetSlug("demo").
		SetAccountPlanID(plan.ID).
		SetSubscriptionStatus("trial").
		SetActive(true).
		Save(ctx)
	if err != nil {
		t.Fatalf("create active account: %v", err)
	}

	_, err = client.Account.Create().
		SetID(uuid.New()).
		SetName("Suspended").
		SetEmail("susp@demo.com").
		SetDocument("00.000.000/0001-01").
		SetSlug("suspended").
		SetAccountPlanID(plan.ID).
		SetSubscriptionStatus("suspended").
		SetActive(true).
		Save(ctx)
	if err != nil {
		t.Fatalf("create suspended account: %v", err)
	}

	mgr := NewTenantClientManager("", nil, client, false)

	resolvedID, err := mgr.ResolveAccountID(ctx, "demo")
	if err != nil {
		t.Fatalf("ResolveAccountID(demo) error: %v", err)
	}
	if resolvedID != activeAcc.ID.String() {
		t.Errorf("ResolveAccountID(demo) = %q, want %q", resolvedID, activeAcc.ID.String())
	}

	accessibleID, err := mgr.IsAccountAccessible(ctx, "demo")
	if err != nil {
		t.Fatalf("IsAccountAccessible(demo) error: %v", err)
	}
	if accessibleID != activeAcc.ID.String() {
		t.Errorf("IsAccountAccessible(demo) = %q, want %q", accessibleID, activeAcc.ID.String())
	}

	if _, err := mgr.IsAccountAccessible(ctx, "suspended"); !errors.Is(err, ErrAccountSuspended) {
		t.Errorf("IsAccountAccessible(suspended) err = %v, want ErrAccountSuspended", err)
	}

	if _, err := mgr.IsAccountAccessible(ctx, "missing"); !errors.Is(err, ErrAccountNotFound) {
		t.Errorf("IsAccountAccessible(missing) err = %v, want ErrAccountNotFound", err)
	}
}
