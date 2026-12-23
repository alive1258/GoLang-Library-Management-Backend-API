package dashboard

import (
	"library-management-api/internal/platform/response"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{pool: pool} }

type Overview struct {
	TotalBooks         int     `json:"total_books"`
	TotalCopies        int     `json:"total_copies"`
	AvailableCopies    int     `json:"available_copies"`
	TotalMembers       int     `json:"total_members"`
	ActiveLoans        int     `json:"active_loans"`
	OverdueLoans       int     `json:"overdue_loans"`
	PendingReservations int    `json:"pending_reservations"`
	OutstandingFines   float64 `json:"outstanding_fines"`
}

func (h *Handler) Overview(c echo.Context) error {
	ctx := c.Request().Context()
	var o Overview

	queries := []struct {
		sql  string
		dest any
	}{
		{`SELECT COUNT(*) FROM books`, &o.TotalBooks},
		{`SELECT COUNT(*) FROM book_copies`, &o.TotalCopies},
		{`SELECT COUNT(*) FROM book_copies WHERE status='AVAILABLE'`, &o.AvailableCopies},
		{`SELECT COUNT(*) FROM members`, &o.TotalMembers},
		{`SELECT COUNT(*) FROM loans WHERE status IN ('ACTIVE','OVERDUE')`, &o.ActiveLoans},
		{`SELECT COUNT(*) FROM loans WHERE status IN ('ACTIVE','OVERDUE') AND due_at < NOW()`, &o.OverdueLoans},
		{`SELECT COUNT(*) FROM reservations WHERE status='PENDING'`, &o.PendingReservations},
		{`SELECT COALESCE(SUM(amount - paid_amount), 0) FROM fines WHERE status IN ('UNPAID','PARTIALLY_PAID')`, &o.OutstandingFines},
	}
	for _, q := range queries {
		if err := h.pool.QueryRow(ctx, q.sql).Scan(q.dest); err != nil {
			return response.Error(c, err)
		}
	}
	return response.OK(c, "Overview retrieved successfully", o)
}