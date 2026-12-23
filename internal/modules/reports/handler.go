package reports

import (
	"library-management-api/internal/platform/response"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{pool: pool} }

type PopularBook struct {
	BookID       string `json:"book_id"`
	Title        string `json:"title"`
	BorrowCount  int    `json:"borrow_count"`
}

func (h *Handler) PopularBooks(c echo.Context) error {
	rows, err := h.pool.Query(c.Request().Context(), `
		SELECT b.id, b.title, COUNT(l.id) AS borrow_count
		FROM books b
		JOIN book_copies bc ON bc.book_id = b.id
		JOIN loans l ON l.book_copy_id = bc.id
		GROUP BY b.id, b.title
		ORDER BY borrow_count DESC
		LIMIT 10
	`)
	if err != nil {
		return response.Error(c, err)
	}
	defer rows.Close()

	var list []PopularBook
	for rows.Next() {
		var p PopularBook
		if err := rows.Scan(&p.BookID, &p.Title, &p.BorrowCount); err != nil {
			return response.Error(c, err)
		}
		list = append(list, p)
	}
	return response.OK(c, "Popular books retrieved", list)
}

type OverdueReport struct {
	LoanID      string  `json:"loan_id"`
	MemberCode  string  `json:"member_code"`
	BookTitle   string  `json:"book_title"`
	DaysOverdue int     `json:"days_overdue"`
	FineAmount  float64 `json:"fine_amount"`
}

func (h *Handler) Overdue(c echo.Context) error {
	rows, err := h.pool.Query(c.Request().Context(), `
		SELECT l.id, m.member_code, b.title,
		       GREATEST(1, EXTRACT(EPOCH FROM (NOW() - l.due_at)) / 86400)::int AS days_overdue,
		       GREATEST(1, EXTRACT(EPOCH FROM (NOW() - l.due_at)) / 86400)::int * 5 AS fine_amount
		FROM loans l
		JOIN members m ON m.id = l.member_id
		JOIN book_copies bc ON bc.id = l.book_copy_id
		JOIN books b ON b.id = bc.book_id
		WHERE l.status IN ('ACTIVE','OVERDUE') AND l.due_at < NOW()
		ORDER BY l.due_at
	`)
	if err != nil {
		return response.Error(c, err)
	}
	defer rows.Close()

	var list []OverdueReport
	for rows.Next() {
		var r OverdueReport
		if err := rows.Scan(&r.LoanID, &r.MemberCode, &r.BookTitle, &r.DaysOverdue, &r.FineAmount); err != nil {
			return response.Error(c, err)
		}
		list = append(list, r)
	}
	return response.OK(c, "Overdue report retrieved", list)
}

func (h *Handler) Borrowing(c echo.Context) error {
	rows, err := h.pool.Query(c.Request().Context(), `
		SELECT DATE_TRUNC('day', borrowed_at)::date AS day, COUNT(*)
		FROM loans
		WHERE borrowed_at >= NOW() - INTERVAL '30 days'
		GROUP BY 1 ORDER BY 1
	`)
	if err != nil {
		return response.Error(c, err)
	}
	defer rows.Close()

	type Row struct {
		Day   string `json:"day"`
		Count int    `json:"count"`
	}
	var list []Row
	for rows.Next() {
		var r Row
		if err := rows.Scan(&r.Day, &r.Count); err != nil {
			return response.Error(c, err)
		}
		list = append(list, r)
	}
	return response.OK(c, "Borrowing report retrieved", list)
}

func (h *Handler) Inventory(c echo.Context) error {
	rows, err := h.pool.Query(c.Request().Context(), `
		SELECT bc.status, COUNT(*) FROM book_copies bc GROUP BY bc.status
	`)
	if err != nil {
		return response.Error(c, err)
	}
	defer rows.Close()

	result := map[string]int{}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return response.Error(c, err)
		}
		result[status] = count
	}
	return response.OK(c, "Inventory report retrieved", result)
}