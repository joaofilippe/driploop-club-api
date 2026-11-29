package accountplan

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	domain "github.com/joaofilippe/driploop-club-api/internal/domain/accountplan"
	"github.com/joaofilippe/driploop-club-api/internal/domain/accountplan/model"
	"github.com/joaofilippe/driploop-club-api/internal/application/web/common"
)

type AccountPlanHandler struct {
	service domain.Service
}

func NewAccountPlanHandler(service domain.Service) *AccountPlanHandler {
	return &AccountPlanHandler{service: service}
}

// Create godoc
// @Summary      Create an account plan
// @Description  Creates a new Drip Loop subscription plan
// @Tags         account-plans
// @Accept       json
// @Produce      json
// @Param        plan  body      AccountPlanInputDTO  true  "Account plan data"
// @Success      201   {object}  common.Response{data=AccountPlanDTO}
// @Failure      400   {object}  common.Response
// @Failure      500   {object}  common.Response
// @Router       /v1/account-plans [post]
func (h *AccountPlanHandler) Create(c echo.Context) error {
	var input AccountPlanInputDTO
	if err := c.Bind(&input); err != nil {
		return common.Error(c, http.StatusBadRequest, "invalid request body")
	}

	result, err := h.service.Create(c.Request().Context(), model.CreateAccountPlanInput{
		Name:         input.Name,
		Description:  input.Description,
		Price:        input.Price,
		MaxCustomers: input.MaxCustomers,
		MaxPlans:     input.MaxPlans,
		MaxProducts:  input.MaxProducts,
	})
	if err != nil {
		return common.Error(c, http.StatusInternalServerError, err.Error())
	}
	return common.Success(c, http.StatusCreated, "Account plan created", mapDomainToDTO(result))
}

// Get godoc
// @Summary      Get an account plan by ID
// @Description  Retrieves a Drip Loop subscription plan by UUID
// @Tags         account-plans
// @Produce      json
// @Param        id   path      string  true  "Account Plan ID"
// @Success      200  {object}  common.Response{data=AccountPlanDTO}
// @Failure      404  {object}  common.Response
// @Router       /v1/account-plans/{id} [get]
func (h *AccountPlanHandler) Get(c echo.Context) error {
	result, err := h.service.GetByID(c.Request().Context(), c.Param("id"))
	if err != nil {
		return common.Error(c, http.StatusNotFound, "account plan not found")
	}
	return common.Success(c, http.StatusOK, "OK", mapDomainToDTO(result))
}

// Update godoc
// @Summary      Update an account plan
// @Description  Updates an existing Drip Loop subscription plan
// @Tags         account-plans
// @Accept       json
// @Produce      json
// @Param        id    path      string               true  "Account Plan ID"
// @Param        plan  body      AccountPlanInputDTO  true  "Updated plan data"
// @Success      200   {object}  common.Response{data=AccountPlanDTO}
// @Failure      400   {object}  common.Response
// @Failure      404   {object}  common.Response
// @Failure      500   {object}  common.Response
// @Router       /v1/account-plans/{id} [put]
func (h *AccountPlanHandler) Update(c echo.Context) error {
	var input AccountPlanInputDTO
	if err := c.Bind(&input); err != nil {
		return common.Error(c, http.StatusBadRequest, "invalid request body")
	}

	result, err := h.service.Update(c.Request().Context(), model.UpdateAccountPlanInput{
		ID:           c.Param("id"),
		Name:         input.Name,
		Description:  input.Description,
		Price:        input.Price,
		MaxCustomers: input.MaxCustomers,
		MaxPlans:     input.MaxPlans,
		MaxProducts:  input.MaxProducts,
		Active:       input.Active,
	})
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return common.Error(c, http.StatusNotFound, "account plan not found")
		}
		return common.Error(c, http.StatusInternalServerError, err.Error())
	}
	return common.Success(c, http.StatusOK, "Account plan updated", mapDomainToDTO(result))
}

// Delete godoc
// @Summary      Delete an account plan
// @Description  Soft deletes an account plan by ID
// @Tags         account-plans
// @Produce      json
// @Param        id   path      string  true  "Account Plan ID"
// @Success      200  {object}  common.Response
// @Failure      500  {object}  common.Response
// @Router       /v1/account-plans/{id} [delete]
func (h *AccountPlanHandler) Delete(c echo.Context) error {
	if err := h.service.Delete(c.Request().Context(), c.Param("id")); err != nil {
		return common.Error(c, http.StatusInternalServerError, err.Error())
	}
	return common.Success(c, http.StatusOK, "Account plan deleted", nil)
}

// List godoc
// @Summary      List account plans
// @Description  Returns all active Drip Loop subscription plans
// @Tags         account-plans
// @Produce      json
// @Success      200  {object}  common.Response{data=[]AccountPlanDTO}
// @Failure      500  {object}  common.Response
// @Router       /v1/account-plans [get]
func (h *AccountPlanHandler) List(c echo.Context) error {
	results, err := h.service.List(c.Request().Context())
	if err != nil {
		return common.Error(c, http.StatusInternalServerError, err.Error())
	}
	dtos := make([]AccountPlanDTO, 0, len(results))
	for _, p := range results {
		dtos = append(dtos, mapDomainToDTO(p))
	}
	return common.Success(c, http.StatusOK, "OK", dtos)
}

func mapDomainToDTO(p *model.AccountPlan) AccountPlanDTO {
	return AccountPlanDTO{
		ID:           p.ID,
		Name:         p.Name,
		Description:  p.Description,
		Price:        p.Price,
		MaxCustomers: p.MaxCustomers,
		MaxPlans:     p.MaxPlans,
		MaxProducts:  p.MaxProducts,
		Active:       p.Active,
		CreatedAt:    p.CreatedAt.Format(time.RFC3339),
	}
}
