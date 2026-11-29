package web

import (
	"github.com/joaofilippe/driploop-club-api/internal/application"
	authhandler "github.com/joaofilippe/driploop-club-api/internal/application/web/auth"
	"github.com/joaofilippe/driploop-club-api/internal/application/web/account"
	"github.com/joaofilippe/driploop-club-api/internal/application/web/accountplan"
	"github.com/joaofilippe/driploop-club-api/internal/application/web/customer"
	"github.com/joaofilippe/driploop-club-api/internal/application/web/module"
	"github.com/joaofilippe/driploop-club-api/internal/application/web/plan"
	"github.com/joaofilippe/driploop-club-api/internal/application/web/product"
	"github.com/joaofilippe/driploop-club-api/internal/application/web/subscription"
	tenantuserweb "github.com/joaofilippe/driploop-club-api/internal/application/web/tenantuser"
	userhandler "github.com/joaofilippe/driploop-club-api/internal/application/web/user"
)

type Handlers struct {
	Auth         *authhandler.AuthHandler
	Account      *account.AccountHandler
	AccountPlan  *accountplan.AccountPlanHandler
	Module       *module.ModuleHandler
	Customer     *customer.CustomerHandler
	Plan         *plan.PlanHandler
	Product      *product.ProductHandler
	Subscription *subscription.SubscriptionHandler
	User         *userhandler.UserHandler
	TenantUser   *tenantuserweb.TenantUserHandler
}

func NewHandlers(app *application.Application) *Handlers {
	return &Handlers{
		Auth:         authhandler.NewAuthHandler(app.AuthService),
		Account:      account.NewAccountHandler(app.AccountService),
		AccountPlan:  accountplan.NewAccountPlanHandler(app.AccountPlanService),
		Module:       module.NewModuleHandler(app.ModuleService),
		Customer:     customer.NewCustomerHandler(app.CustomerService),
		Plan:         plan.NewPlanHandler(app.PlanService),
		Product:      product.NewProductHandler(app.ProductService),
		Subscription: subscription.NewSubscriptionHandler(app.SubscriptionService),
		User:         userhandler.NewUserHandler(app.UserService),
		TenantUser:   tenantuserweb.NewTenantUserHandler(app.TenantUserService),
	}
}
