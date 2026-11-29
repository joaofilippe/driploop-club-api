package application

import (
	"context"
	"database/sql"
	"log"

	"github.com/joaofilippe/driploop-club-api/ent"
	accountrepo "github.com/joaofilippe/driploop-club-api/internal/application/repository/account"
	accountdomainrepo "github.com/joaofilippe/driploop-club-api/internal/application/repository/accountdomain"
	accountplanrepo "github.com/joaofilippe/driploop-club-api/internal/application/repository/accountplan"
	customerrepo "github.com/joaofilippe/driploop-club-api/internal/application/repository/customer"
	modulerepo "github.com/joaofilippe/driploop-club-api/internal/application/repository/module"
	planrepo "github.com/joaofilippe/driploop-club-api/internal/application/repository/plan"
	productrepo "github.com/joaofilippe/driploop-club-api/internal/application/repository/product"
	subrepo "github.com/joaofilippe/driploop-club-api/internal/application/repository/subscription"
	tenantauthrepo "github.com/joaofilippe/driploop-club-api/internal/application/repository/tenantauth"
	tenantuserrepo "github.com/joaofilippe/driploop-club-api/internal/application/repository/tenantuser"
	userrepo "github.com/joaofilippe/driploop-club-api/internal/application/repository/user"
	accountsvc "github.com/joaofilippe/driploop-club-api/internal/application/service/account"
	accountplansvc "github.com/joaofilippe/driploop-club-api/internal/application/service/accountplan"
	authsvc "github.com/joaofilippe/driploop-club-api/internal/application/service/auth"
	customersvc "github.com/joaofilippe/driploop-club-api/internal/application/service/customer"
	modulesvc "github.com/joaofilippe/driploop-club-api/internal/application/service/module"
	plansvc "github.com/joaofilippe/driploop-club-api/internal/application/service/plan"
	productsvc "github.com/joaofilippe/driploop-club-api/internal/application/service/product"
	subsvc "github.com/joaofilippe/driploop-club-api/internal/application/service/subscription"
	tenantusersvc "github.com/joaofilippe/driploop-club-api/internal/application/service/tenantuser"
	usersvc "github.com/joaofilippe/driploop-club-api/internal/application/service/user"
	authusecase "github.com/joaofilippe/driploop-club-api/internal/domain/auth/usecase"
	"github.com/joaofilippe/driploop-club-api/internal/config"
	"github.com/joaofilippe/driploop-club-api/internal/infra/database"

	entsql "entgo.io/ent/dialect/sql"
)

type Application struct {
	dbConnection        *database.Connection
	entClient           *ent.Client
	TenantManager       *database.TenantClientManager
	AuthService         *authsvc.AuthService
	AccountService      *accountsvc.AccountService
	AccountPlanService  *accountplansvc.AccountPlanService
	ModuleService       *modulesvc.ModuleService
	UserService         *usersvc.UserService
	TenantUserService   *tenantusersvc.TenantUserService
	CustomerService     *customersvc.CustomerService
	PlanService         *plansvc.PlanService
	ProductService      *productsvc.ProductService
	SubscriptionService *subsvc.SubscriptionService
}

func New(db *database.Connection) *Application {
	return &Application{dbConnection: db}
}

func (a *Application) Init(ctx context.Context, cfg *config.Config) error {
	drv := entsql.OpenDB("postgres", a.dbConnection.GetDB().DB)
	client := ent.NewClient(ent.Driver(drv))
	return a.initServices(ctx, client, cfg)
}

func (a *Application) initServices(ctx context.Context, client *ent.Client, cfg *config.Config) error {
	a.entClient = client
	if err := database.MigratePublic(ctx, a.entClient); err != nil {
		log.Printf("Failed migrating public schema: %v", err)
	}

	var sqlDB *sql.DB
	if a.dbConnection != nil && a.dbConnection.GetDB() != nil {
		sqlDB = a.dbConnection.GetDB().DB
	}
	a.TenantManager = database.NewTenantClientManager(cfg.DatabaseURL, sqlDB, a.entClient, cfg.IsDevelopment())

	if sqlDB != nil {
		database.SeedAll(ctx, a.entClient, cfg, a.TenantManager)
	}

	userRepo := userrepo.NewUserEntRepository(a.entClient)
	accountRepo := accountrepo.NewAccountEntRepository(a.entClient)
	accountDomainRepo := accountdomainrepo.NewAccountDomainEntRepository(a.entClient)

	jwtSecret := []byte(cfg.JWTSecret)
	tenantAuthRepo := tenantauthrepo.NewTenantAuthEntRepository(a.TenantManager)
	a.AuthService = authsvc.NewAuthService(
		authusecase.NewLoginUseCase(userRepo, accountRepo, accountDomainRepo, tenantAuthRepo, jwtSecret),
		authusecase.NewLoginByUsernameUseCase(tenantAuthRepo, jwtSecret),
		authusecase.NewLookupUseCase(accountRepo, accountDomainRepo, tenantAuthRepo),
	)
	a.AccountService = accountsvc.NewAccountService(accountRepo, a.TenantManager)
	a.AccountPlanService = accountplansvc.NewAccountPlanService(accountplanrepo.NewAccountPlanEntRepository(a.entClient))
	a.ModuleService = modulesvc.NewModuleService(modulerepo.NewModuleEntRepository(a.entClient))
	a.CustomerService = customersvc.NewCustomerService(customerrepo.NewCustomerEntRepository(a.entClient))
	a.PlanService = plansvc.NewPlanService(planrepo.NewPlanEntRepository(a.entClient))
	a.ProductService = productsvc.NewProductService(productrepo.NewProductEntRepository(a.entClient))
	a.SubscriptionService = subsvc.NewSubscriptionService(subrepo.NewSubscriptionEntRepository(a.entClient))
	a.UserService = usersvc.NewUserService(userRepo)
	a.TenantUserService = tenantusersvc.NewTenantUserService(tenantuserrepo.NewTenantUserEntRepository(a.entClient))

	return nil
}
