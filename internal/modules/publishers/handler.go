package publishers

import (
	"library-management-api/internal/platform/response"
	"library-management-api/internal/platform/validator"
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
	res, err := h.svc.Create(c.Request().Context(), req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "Publisher created successfully", res)
}
func (h *Handler) List(c echo.Context) error {
	p := pagination.FromContext(c)
	list, total, err := h.svc.List(c.Request().Context(), p.Limit, p.Offset())
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Publishers retrieved successfully", list, pagination.BuildMeta(p, total))
}
func (h *Handler) Get(c echo.Context) error {
	res, err := h.svc.Get(c.Request().Context(), c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Publisher retrieved successfully", res)
}
func (h *Handler) Update(c echo.Context) error {
	var req UpdateRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	res, err := h.svc.Update(c.Request().Context(), c.Param("id"), req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Publisher updated successfully", res)
}
func (h *Handler) Delete(c echo.Context) error {
	if err := h.svc.Delete(c.Request().Context(), c.Param("id")); err != nil {
		return response.Error(c, err)
	}
	return response.NoContent(c)
}