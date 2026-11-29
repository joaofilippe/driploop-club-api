package database

import (
	"context"
	"log"

	"github.com/google/uuid"
	"github.com/joaofilippe/driploop-club-api/ent"
	"github.com/joaofilippe/driploop-club-api/ent/account"
	"github.com/joaofilippe/driploop-club-api/ent/systemuser"
	"github.com/joaofilippe/driploop-club-api/internal/config"
	"github.com/joaofilippe/driploop-club-api/internal/test/faker"
	"golang.org/x/crypto/bcrypt"
)

func SeedAll(ctx context.Context, client *ent.Client, cfg *config.Config, manager *TenantClientManager) {
	if !cfg.IsDevelopment() {
		log.Printf("[Seeder] Skipping: current environment is %q\n", cfg.AppEnv)
		return
	}

	log.Println("[Seeder] Checking public schema state...")

	count, err := client.SystemUser.Query().Count(ctx)
	if err != nil {
		log.Printf("[Seeder] Error counting system users: %v\n", err)
		return
	}

	if count > 0 {
		log.Println("[Seeder] Public schema already populated. Skipping seeds.")
		return
	}

	log.Println("[Seeder] Seeding public schema...")

	// System admin
	hash, err := bcrypt.GenerateFromPassword([]byte("12345678"), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("[Seeder] Error hashing password: %v\n", err)
		return
	}
	_, err = client.SystemUser.Create().
		SetID(uuid.New()).
		SetName("Admin").
		SetEmail("adm@adm.com").
		SetPassword(string(hash)).
		SetType(systemuser.TypeSystem).
		SetRole(systemuser.RoleAdmin).
		Save(ctx)
	if err != nil {
		log.Printf("[Seeder] Failed to seed system user: %v\n", err)
	}

	// AccountPlans
	demoPlan, err := client.AccountPlan.Create().
		SetID(uuid.New()).
		SetName("Demo").
		SetDescription("Plano demonstração para avaliação da plataforma.").
		SetPrice(0).
		SetMaxCustomers(100).
		SetMaxPlans(5).
		SetMaxProducts(20).
		SetActive(true).
		Save(ctx)
	if err != nil {
		log.Printf("[Seeder] Failed to seed demo account plan: %v\n", err)
		return
	}

	proPlan, err := client.AccountPlan.Create().
		SetID(uuid.New()).
		SetName("Pro").
		SetDescription("Plano profissional para clubes em crescimento.").
		SetPrice(99.90).
		SetMaxCustomers(1000).
		SetMaxPlans(20).
		SetMaxProducts(100).
		SetActive(true).
		Save(ctx)
	if err != nil {
		log.Printf("[Seeder] Failed to seed pro account plan: %v\n", err)
		proPlan = demoPlan
	}

	type seedUserSpec struct {
		email    string
		name     string
		username string
		role     string
	}
	type seedAccountSpec struct {
		name               string
		email              string
		document           string
		slug               string
		domain             string
		subscriptionStatus string
		planID             uuid.UUID
		ownerEmail         string
		extraUsers         []seedUserSpec
	}

	accounts := []seedAccountSpec{
		{
			name:               "Demo",
			email:              "demo@demo.com",
			document:           "00.000.000/0001-00",
			slug:               "demo",
			domain:             "demo.com",
			subscriptionStatus: "trial",
			planID:             demoPlan.ID,
			ownerEmail:         "admin@demo.com",
			extraUsers: []seedUserSpec{
				{email: "joao@gmail.com", name: "João Gmail", username: "joao.gmail", role: "operations"},
			},
		},
		{
			name:               "Demot",
			email:              "demot@demot.com",
			document:           "00.000.000/0001-01",
			slug:               "demot",
			domain:             "demot.com",
			subscriptionStatus: "trial",
			planID:             demoPlan.ID,
			ownerEmail:         "admin@demot.com",
			extraUsers: []seedUserSpec{
				{email: "joao@gmail.com", name: "João Gmail", username: "joao.gmail", role: "operations"},
				{email: "maria@outlook.com", name: "Maria Outlook", username: "maria.outlook", role: "operations"},
			},
		},
		{
			name:               "Café do Norte",
			email:              "contato@cafedonorte.com.br",
			document:           "11.111.111/0001-11",
			slug:               "cafe-do-norte",
			domain:             "cafedonorte.com.br",
			subscriptionStatus: "active",
			planID:             proPlan.ID,
			ownerEmail:         "admin@cafedonorte.com.br",
			extraUsers: []seedUserSpec{
				{email: "joao@gmail.com", name: "João Gmail", username: "joao.gmail", role: "operations"},
			},
		},
		{
			name:               "Torra Artesanal",
			email:              "contato@torraartesanal.com.br",
			document:           "22.222.222/0001-22",
			slug:               "torra-artesanal",
			domain:             "torraartesanal.com.br",
			subscriptionStatus: "active",
			planID:             proPlan.ID,
			ownerEmail:         "admin@torraartesanal.com.br",
			extraUsers: []seedUserSpec{
				{email: "maria@outlook.com", name: "Maria Outlook", username: "maria.outlook", role: "operations"},
			},
		},
		{
			name:               "Clube do Grão",
			email:              "contato@clubedograo.com.br",
			document:           "33.333.333/0001-33",
			slug:               "clube-do-grao",
			domain:             "clubedograo.com.br",
			subscriptionStatus: "trial",
			planID:             demoPlan.ID,
			ownerEmail:         "admin@clubedograo.com.br",
			extraUsers: []seedUserSpec{
				{email: "carlos@gmail.com", name: "Carlos Gmail", username: "carlos.gmail", role: "operations"},
			},
		},
	}

	for _, spec := range accounts {
		acc, err := client.Account.Create().
			SetID(uuid.New()).
			SetName(spec.name).
			SetEmail(spec.email).
			SetDocument(spec.document).
			SetSlug(spec.slug).
			SetAccountPlanID(spec.planID).
			SetSubscriptionStatus(account.SubscriptionStatus(spec.subscriptionStatus)).
			SetActive(true).
			Save(ctx)
		if err != nil {
			log.Printf("[Seeder] Failed to seed account %q: %v\n", spec.slug, err)
			continue
		}

		if err := manager.CreateTenantSchema(ctx, acc.ID.String()); err != nil {
			log.Printf("[Seeder] Failed to provision tenant schema for %q: %v\n", spec.slug, err)
			continue
		}

		if _, err := client.AccountDomain.Create().
			SetID(uuid.New()).
			SetDomain(spec.domain).
			SetAccountID(acc.ID).
			Save(ctx); err != nil {
			log.Printf("[Seeder] Failed to seed domain %q: %v\n", spec.domain, err)
		}

		if err := manager.CreateTenantOwner(ctx, acc.ID.String(), spec.ownerEmail, spec.name, "admin", "12345678"); err != nil {
			log.Printf("[Seeder] Failed to create owner for %q: %v\n", spec.slug, err)
		}

		for _, u := range spec.extraUsers {
			if err := manager.CreateTenantUser(ctx, acc.ID.String(), u.email, u.name, u.username, "12345678", u.role); err != nil {
				log.Printf("[Seeder] Failed to create user %q for %q: %v\n", u.email, spec.slug, err)
			}
		}
	}

	log.Println("[Seeder] Done! Admin: adm@adm.com / 12345678 | Tenants: demo, demot, cafe-do-norte, torra-artesanal, clube-do-grao | Generic: joao@gmail.com, maria@outlook.com, carlos@gmail.com / 12345678")
}

// SeedTenant seeds a newly provisioned tenant schema with demo data.
// It is called automatically on development environments when a new account is created.
func SeedTenant(ctx context.Context, client *ent.Client, slug string) {
	log.Printf("[Seeder] Seeding tenant schema for %q...\n", slug)

	// 1. Products
	log.Println("[Seeder] Seeding coffee products (10)...")
	coffeeProducts := faker.CoffeeProducts()
	products := make([]*ent.Product, len(coffeeProducts))
	for i, f := range coffeeProducts {
		products[i], _ = client.Product.Create().
			SetID(uuid.New()).
			SetCode(f.Code).
			SetName(f.Name).
			SetDescription(f.Description).
			SetCostPrice(f.CostPrice).
			SetActive(true).
			Save(ctx)
	}

	// 2. Plans
	log.Println("[Seeder] Seeding plans (Básico, Intermediário, Avançado)...")
	fixedPlans := faker.FixedPlans()
	plans := make([]*ent.Plan, len(fixedPlans))
	for i, f := range fixedPlans {
		plans[i], _ = client.Plan.Create().
			SetID(uuid.New()).
			SetCode(f.Code).
			SetName(f.Name).
			SetDescription(f.Description).
			SetProductValue(f.ProductValue).
			SetDiscountValue(f.DiscountValue).
			SetPrice(f.Price).
			SetIntervalDays(f.IntervalDays).
			SetActive(true).
			Save(ctx)
	}

	// 3. Customers
	log.Println("[Seeder] Seeding fake customers (50)...")
	customers := make([]*ent.Customer, 50)
	for i := 0; i < 50; i++ {
		f := faker.FakeCustomer()
		customers[i], _ = client.Customer.Create().
			SetID(uuid.New()).
			SetName(f.Name).
			SetEmail(f.Email).
			SetPhone(f.Phone).
			SetDocument(f.Document).
			SetActive(true).
			Save(ctx)
	}

	// 4. Subscriptions (first 25 customers)
	log.Println("[Seeder] Seeding fake subscriptions (25)...")
	for i, customer := range customers {
		if customer == nil || i >= 25 {
			break
		}
		plan := plans[i%len(plans)]
		if plan != nil {
			_, _ = client.Subscription.Create().
				SetID(uuid.New()).
				SetCustomerID(customer.ID).
				SetPlanID(plan.ID).
				SetStatus("ACTIVE").
				Save(ctx)
		}
	}

	log.Printf("[Seeder] Tenant %q seeded with demo data.\n", slug)
}
