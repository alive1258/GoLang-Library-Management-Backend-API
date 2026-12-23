package members

import (
	"library-management-api/internal/middleware"
	"library-management-api/internal/platform/response"
	"library-management-api/internal/platform/validator"
	"library-management-api/internal/shared/constants"
	"library-management-api/internal/shared/errors"
	"library-management-api/internal/shared/pagination"

	"github.com/labstack/echo/v4"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Create(c echo.Context) error {
	var req CreateRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	m, err := h.svc.Create(c.Request().Context(), req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "Member created successfully", m)
}

func (h *Handler) List(c echo.Context) error {
	p := pagination.FromContext(c)
	list, total, err := h.svc.List(c.Request().Context(), p.Limit, p.Offset())
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Members retrieved successfully", list, pagination.BuildMeta(p, total))
}

func (h *Handler) Get(c echo.Context) error {
	id := c.Param("id")
	m, err := h.svc.Get(c.Request().Context(), id)
	if err != nil {
		return response.Error(c, err)
	}

	// Ownership check: members can only view their own profile
	roles := middleware.UserRoles(c)
	if !hasRole(roles, constants.RoleAdmin) && !hasRole(roles, constants.RoleLibrarian) {
		if m.UserID != middleware.UserID(c) {
			return response.Error(c, errors.Forbidden("FORBIDDEN", "Access denied"))
		}
	}

	return response.OK(c, "Member retrieved successfully", m)
}

func (h *Handler) Update(c echo.Context) error {
	var req UpdateRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	m, err := h.svc.Update(c.Request().Context(), c.Param("id"), req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Member updated successfully", m)
}

func (h *Handler) UpdateStatus(c echo.Context) error {
	var req StatusUpdateRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	m, err := h.svc.UpdateStatus(c.Request().Context(), c.Param("id"), req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Member status updated successfully", m)
}

func hasRole(roles []string, target string) bool {
	for _, r := range roles {
		if r == target {
			return true
		}
	}
	return false
}