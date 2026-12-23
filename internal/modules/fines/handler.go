package fines

import (
	"library-management-api/internal/middleware"
	"library-management-api/internal/platform/response"
	"library-management-api/internal/platform/validator"
	"library-management-api/internal/shared/pagination"

	"github.com/labstack/echo/v4"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) List(c echo.Context) error {
	p := pagination.FromContext(c)
	list, total, err := h.svc.List(c.Request().Context(), p.Limit, p.Offset())
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Fines retrieved successfully", list, pagination.BuildMeta(p, total))
}

func (h *Handler) Get(c echo.Context) error {
	f, err := h.svc.Get(c.Request().Context(), c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Fine retrieved successfully", f)
}

func (h *Handler) MyFines(c echo.Context) error {
	memberID := c.QueryParam("member_id")
	if memberID == "" {
		return response.Error(c, echo.NewHTTPError(400, "member_id required"))
	}
	p := pagination.FromContext(c)
	list, total, err := h.svc.ListByMember(c.Request().Context(), memberID, p.Limit, p.Offset())
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Fines retrieved successfully", list, pagination.BuildMeta(p, total))
}

func (h *Handler) Pay(c echo.Context) error {
	var req PayRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	f, err := h.svc.Pay(c.Request().Context(), c.Param("id"), req, middleware.UserID(c))
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Payment recorded successfully", f)
}

func (h *Handler) Waive(c echo.Context) error {
	var req WaiveRequest
	_ = c.Bind(&req) // optional body
	f, err := h.svc.Waive(c.Request().Context(), c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Fine waived successfully", f)
}

func (h *Handler) Payments(c echo.Context) error {
	// List all payments (simple implementation)
	rows, err := h.svc.pool.Query(c.Request().Context(), `
		SELECT id, fine_id, amount, paid_by, paid_at, COALESCE(note,'')
		FROM payments ORDER BY paid_at DESC LIMIT 100
	`)
	if err != nil {
		return response.Error(c, err)
	}
	defer rows.Close()

	var list []Payment
	for rows.Next() {
		var p Payment
		if err := rows.Scan(&p.ID, &p.FineID, &p.Amount, &p.PaidBy, &p.PaidAt, &p.Note); err != nil {
			return response.Error(c, err)
		}
		list = append(list, p)
	}
	return response.OK(c, "Payments retrieved successfully", list)
}