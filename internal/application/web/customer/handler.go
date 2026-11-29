package customer

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	domain "github.com/joaofilippe/driploop-club-api/internal/domain/customer"
	"github.com/joaofilippe/driploop-club-api/internal/domain/customer/model"
	"github.com/joaofilippe/driploop-club-api/internal/application/web/common"
)

type CustomerHandler struct {
	service domain.Service
}

func NewCustomerHandler(customerService domain.Service) *CustomerHandler {
	return &CustomerHandler{service: customerService}
}

// Create godoc
// @Summary      Create a customer
// @Description  Creates a new customer in the system
// @Tags         customers
// @Accept       json
// @Produce      json
// @Param        customer  body      CustomerInputDTO  true  "Customer data"
// @Success      201       {object}  common.Response{data=CustomerDTO}
// @Failure      400       {object}  common.Response
// @Failure      500       {object}  common.Response
// @Router       /v1/customers [post]
func (h *CustomerHandler) Create(c echo.Context) error {
	var input CustomerInputDTO
	if err := c.Bind(&input); err != nil {
		return common.Error(c, http.StatusBadRequest, "invalid request body")
	}

	ucInput := model.CreateCustomerInput{
		Name:     input.Name,
		Email:    input.Email,
		Phone:    input.Phone,
		Document: input.Document,
		Active:   input.Active,
		Address:  mapAddressDTOToDomain(input.Address),
	}

	cust, err := h.service.Create(c.Request().Context(), ucInput)
	if err != nil {
		return common.Error(c, http.StatusInternalServerError, err.Error())
	}

	return common.Success(c, http.StatusCreated, "Customer created", mapDomainToDTO(cust))
}

// Get godoc
// @Summary      Get a customer by ID
// @Description  Retrieves a customer by their UUID
// @Tags         customers
// @Produce      json
// @Param        id      path      string  true  "Customer ID"
// @Success      200     {object}  common.Response{data=CustomerDTO}
// @Failure      404     {object}  common.Response
// @Router       /v1/customers/{id} [get]
func (h *CustomerHandler) Get(c echo.Context) error {
	cust, err := h.service.GetByID(c.Request().Context(), c.Param("id"))
	if err != nil {
		return common.Error(c, http.StatusNotFound, "customer not found")
	}
	return common.Success(c, http.StatusOK, "OK", mapDomainToDTO(cust))
}

// Update godoc
// @Summary      Update a customer
// @Description  Updates an existing customer
// @Tags         customers
// @Accept       json
// @Produce      json
// @Param        id        path      string            true  "Customer ID"
// @Param        customer  body      CustomerInputDTO  true  "Updated customer data"
// @Success      200       {object}  common.Response{data=CustomerDTO}
// @Failure      400       {object}  common.Response
// @Failure      404       {object}  common.Response
// @Failure      500       {object}  common.Response
// @Router       /v1/customers/{id} [put]
func (h *CustomerHandler) Update(c echo.Context) error {
	var input CustomerInputDTO
	if err := c.Bind(&input); err != nil {
		return common.Error(c, http.StatusBadRequest, "invalid request body")
	}

	ucInput := model.UpdateCustomerInput{
		ID:       c.Param("id"),
		Name:     input.Name,
		Email:    input.Email,
		Phone:    input.Phone,
		Document: input.Document,
		Active:   input.Active,
		Address:  mapAddressDTOToDomain(input.Address),
	}

	result, err := h.service.Update(c.Request().Context(), ucInput)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return common.Error(c, http.StatusNotFound, "customer not found")
		}
		return common.Error(c, http.StatusInternalServerError, err.Error())
	}

	return common.Success(c, http.StatusOK, "Customer updated", mapDomainToDTO(result))
}

// Delete godoc
// @Summary      Delete a customer
// @Description  Soft deletes a customer by ID
// @Tags         customers
// @Produce      json
// @Param        id   path      string  true  "Customer ID"
// @Success      200  {object}  common.Response
// @Failure      500  {object}  common.Response
// @Router       /v1/customers/{id} [delete]
func (h *CustomerHandler) Delete(c echo.Context) error {
	if err := h.service.Delete(c.Request().Context(), c.Param("id")); err != nil {
		return common.Error(c, http.StatusInternalServerError, err.Error())
	}
	return common.Success(c, http.StatusOK, "Customer deleted", nil)
}

// List godoc
// @Summary      List customers
// @Description  Get a paginated list of customers
// @Tags         customers
// @Produce      json
// @Param        search    query     string  false  "Search by name or email"
// @Param        active    query     bool    false  "Filter by active status"
// @Param        page      query     int     false  "Page number"
// @Param        pageSize  query     int     false  "Page size"
// @Success      200       {object}  common.Response{data=PaginatedCustomerResponse}
// @Failure      500       {object}  common.Response
// @Router       /v1/customers [get]
func (h *CustomerHandler) List(c echo.Context) error {
	filter := model.Filter{}

	if s := c.QueryParam("search"); s != "" {
		filter.Search = &s
	}
	if act := c.QueryParam("active"); act != "" {
		active := act == "true"
		filter.IsActive = &active
	}

	page := 1
	if p, err := strconv.Atoi(c.QueryParam("page")); err == nil && p > 0 {
		page = p
	}
	pageSize := 10
	if ps, err := strconv.Atoi(c.QueryParam("pageSize")); err == nil && ps > 0 {
		pageSize = ps
	}
	filter.Page = page
	filter.PageSize = pageSize

	paginatedList, err := h.service.List(c.Request().Context(), filter)
	if err != nil {
		return common.Error(c, http.StatusInternalServerError, err.Error())
	}

	response := PaginatedCustomerResponse{
		Items:      make([]CustomerDTO, 0, len(paginatedList.Items)),
		TotalCount: paginatedList.TotalCount,
	}
	for _, item := range paginatedList.Items {
		response.Items = append(response.Items, mapDomainToDTO(item))
	}
	return common.Success(c, http.StatusOK, "OK", response)
}

func mapAddressDTOToDomain(a *AddressDTO) *model.Address {
	if a == nil {
		return nil
	}
	return &model.Address{
		ZipCode:      a.ZipCode,
		Street:       a.Street,
		Number:       a.Number,
		Complement:   a.Complement,
		Neighborhood: a.Neighborhood,
		City:         a.City,
		State:        a.State,
	}
}

func mapDomainToDTO(c *model.Customer) CustomerDTO {
	var addressDTO *AddressDTO
	if c.Address != nil {
		addressDTO = &AddressDTO{
			ZipCode:      c.Address.ZipCode,
			Street:       c.Address.Street,
			Number:       c.Address.Number,
			Complement:   c.Address.Complement,
			Neighborhood: c.Address.Neighborhood,
			City:         c.Address.City,
			State:        c.Address.State,
		}
	}
	return CustomerDTO{
		ID:        c.ID,
		Name:      c.Name,
		Email:     c.Email,
		Phone:     c.Phone,
		Document:  c.Document,
		Active:    c.Active,
		CreatedAt: c.CreatedAt.Format(time.RFC3339),
		Address:   addressDTO,
	}
}
