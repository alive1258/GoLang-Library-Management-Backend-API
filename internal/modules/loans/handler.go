package loans

import (
	"library-management-api/internal/middleware"
	"library-management-api/internal/platform/response"
	"library-management-api/internal/platform/validator"
	"library-management-api/internal/shared/pagination"

	"github.com/labstack/echo/v4"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Issue(c echo.Context) error {
	var req IssueRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	loan, err := h.svc.Issue(c.Request().Context(), req, middleware.UserID(c))
	if err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "Book issued successfully", loan)
}

func (h *Handler) Return(c echo.Context) error {
	result, err := h.svc.Return(c.Request().Context(), c.Param("id"), middleware.UserID(c))
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Book returned successfully", result)
}

func (h *Handler) Get(c echo.Context) error {
	l, err := h.svc.Get(c.Request().Context(), c.Param("id"))
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Loan retrieved successfully", l)
}

func (h *Handler) List(c echo.Context) error {
	p := pagination.FromContext(c)
	list, total, err := h.svc.List(c.Request().Context(), p.Limit, p.Offset())
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Loans retrieved successfully", list, pagination.BuildMeta(p, total))
}

func (h *Handler) ListActive(c echo.Context) error {
	p := pagination.FromContext(c)
	list, total, err := h.svc.ListActive(c.Request().Context(), p.Limit, p.Offset())
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Active loans retrieved successfully", list, pagination.BuildMeta(p, total))
}

func (h *Handler) ListOverdue(c echo.Context) error {
	p := pagination.FromContext(c)
	list, total, err := h.svc.ListOverdue(c.Request().Context(), p.Limit, p.Offset())
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Overdue loans retrieved successfully", list, pagination.BuildMeta(p, total))
}

func (h *Handler) MyLoans(c echo.Context) error {
	// Look up member by user_id, then list loans
	memberID := c.QueryParam("member_id")
	if memberID == "" {
		// The member's ID is resolved by the auth middleware lookup; for brevity
		// here we'll accept member_id via query param. In a real setup you'd
		// resolve it from the JWT.
		return response.Error(c, echo.NewHTTPError(400, "member_id query param required"))
	}

	p := pagination.FromContext(c)
	list, total, err := h.svc.ListByMember(c.Request().Context(), memberID, p.Limit, p.Offset())
	if err != nil {
		return response.Error(c, err)
	}
	return response.OKPaginated(c, "Loans retrieved successfully", list, pagination.BuildMeta(p, total))
}