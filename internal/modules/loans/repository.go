package loans

import (
	"context"
	"errors"
	"time"

	"library-management-api/internal/database"

	"github.com/jackc/pgx/v5"
)

type Repository struct {
	db database.DBTX
}

func NewRepository(db database.DBTX) *Repository { return &Repository{db: db} }

// LockCopy locks a book_copies row FOR UPDATE and returns its status.
// Returns empty string if the copy doesn't exist.
func (r *Repository) LockCopy(ctx context.Context, copyID string) (string, error) {
	var status string
	err := r.db.QueryRow(ctx, `
		SELECT status FROM book_copies WHERE id = $1 FOR UPDATE
	`, copyID).Scan(&status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return status, nil
}

func (r *Repository) UpdateCopyStatus(ctx context.Context, copyID, status string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE book_copies SET status = $2, updated_at = NOW() WHERE id = $1
	`, copyID, status)
	return err
}

func (r *Repository) CountActiveLoans(ctx context.Context, memberID string) (int, error) {
	var n int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM loans
		WHERE member_id = $1 AND status IN ('ACTIVE','OVERDUE')
	`, memberID).Scan(&n)
	return n, err
}

func (r *Repository) CountUnpaidFines(ctx context.Context, memberID string) (float64, error) {
	var amount float64
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount - paid_amount), 0)
		FROM fines
		WHERE member_id = $1 AND status IN ('UNPAID','PARTIALLY_PAID')
	`, memberID).Scan(&amount)
	return amount, err
}

func (r *Repository) Create(ctx context.Context, memberID, copyID, issuedBy string, dueAt time.Time) (*Loan, error) {
	var l Loan
	err := r.db.QueryRow(ctx, `
		INSERT INTO loans (member_id, book_copy_id, issued_by, due_at, status)
		VALUES ($1, $2, $3, $4, 'ACTIVE')
		RETURNING id, member_id, book_copy_id, issued_by, returned_to,
		          borrowed_at, due_at, returned_at, status, created_at
	`, memberID, copyID, issuedBy, dueAt).
		Scan(&l.ID, &l.MemberID, &l.BookCopyID, &l.IssuedBy, &l.ReturnedTo,
			&l.BorrowedAt, &l.DueAt, &l.ReturnedAt, &l.Status, &l.CreatedAt)
	return &l, err
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Loan, error) {
	var l Loan
	err := r.db.QueryRow(ctx, `
		SELECT id, member_id, book_copy_id, issued_by, returned_to,
		       borrowed_at, due_at, returned_at, status, created_at
		FROM loans WHERE id = $1
	`, id).Scan(&l.ID, &l.MemberID, &l.BookCopyID, &l.IssuedBy, &l.ReturnedTo,
		&l.BorrowedAt, &l.DueAt, &l.ReturnedAt, &l.Status, &l.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &l, nil
}

// LockLoan locks a loan row FOR UPDATE. Returns nil if not found.
func (r *Repository) LockLoan(ctx context.Context, id string) (*Loan, error) {
	var l Loan
	err := r.db.QueryRow(ctx, `
		SELECT id, member_id, book_copy_id, issued_by, returned_to,
		       borrowed_at, due_at, returned_at, status, created_at
		FROM loans WHERE id = $1 FOR UPDATE
	`, id).Scan(&l.ID, &l.MemberID, &l.BookCopyID, &l.IssuedBy, &l.ReturnedTo,
		&l.BorrowedAt, &l.DueAt, &l.ReturnedAt, &l.Status, &l.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &l, nil
}

func (r *Repository) MarkReturned(ctx context.Context, id, returnedTo string, at time.Time) (*Loan, error) {
	var l Loan
	err := r.db.QueryRow(ctx, `
		UPDATE loans
		SET status = 'RETURNED', returned_at = $2, returned_to = $3
		WHERE id = $1
		RETURNING id, member_id, book_copy_id, issued_by, returned_to,
		          borrowed_at, due_at, returned_at, status, created_at
	`, id, at, returnedTo).
		Scan(&l.ID, &l.MemberID, &l.BookCopyID, &l.IssuedBy, &l.ReturnedTo,
			&l.BorrowedAt, &l.DueAt, &l.ReturnedAt, &l.Status, &l.CreatedAt)
	return &l, err
}

func (r *Repository) List(ctx context.Context, limit, offset int) ([]Loan, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM loans`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, member_id, book_copy_id, issued_by, returned_to,
		       borrowed_at, due_at, returned_at, status, created_at
		FROM loans ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []Loan
	for rows.Next() {
		var l Loan
		if err := rows.Scan(&l.ID, &l.MemberID, &l.BookCopyID, &l.IssuedBy, &l.ReturnedTo,
			&l.BorrowedAt, &l.DueAt, &l.ReturnedAt, &l.Status, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, l)
	}
	return list, total, rows.Err()
}

func (r *Repository) ListActive(ctx context.Context, limit, offset int) ([]Loan, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM loans WHERE status IN ('ACTIVE','OVERDUE')
	`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, member_id, book_copy_id, issued_by, returned_to,
		       borrowed_at, due_at, returned_at, status, created_at
		FROM loans
		WHERE status IN ('ACTIVE','OVERDUE')
		ORDER BY due_at
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []Loan
	for rows.Next() {
		var l Loan
		if err := rows.Scan(&l.ID, &l.MemberID, &l.BookCopyID, &l.IssuedBy, &l.ReturnedTo,
			&l.BorrowedAt, &l.DueAt, &l.ReturnedAt, &l.Status, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, l)
	}
	return list, total, rows.Err()
}

func (r *Repository) ListOverdue(ctx context.Context, limit, offset int) ([]Loan, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM loans
		WHERE status IN ('ACTIVE','OVERDUE') AND due_at < NOW()
	`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, member_id, book_copy_id, issued_by, returned_to,
		       borrowed_at, due_at, returned_at, status, created_at
		FROM loans
		WHERE status IN ('ACTIVE','OVERDUE') AND due_at < NOW()
		ORDER BY due_at
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []Loan
	for rows.Next() {
		var l Loan
		if err := rows.Scan(&l.ID, &l.MemberID, &l.BookCopyID, &l.IssuedBy, &l.ReturnedTo,
			&l.BorrowedAt, &l.DueAt, &l.ReturnedAt, &l.Status, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, l)
	}
	return list, total, rows.Err()
}

func (r *Repository) ListByMember(ctx context.Context, memberID string, limit, offset int) ([]Loan, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM loans WHERE member_id = $1`, memberID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, member_id, book_copy_id, issued_by, returned_to,
		       borrowed_at, due_at, returned_at, status, created_at
		FROM loans WHERE member_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, memberID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []Loan
	for rows.Next() {
		var l Loan
		if err := rows.Scan(&l.ID, &l.MemberID, &l.BookCopyID, &l.IssuedBy, &l.ReturnedTo,
			&l.BorrowedAt, &l.DueAt, &l.ReturnedAt, &l.Status, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, l)
	}
	return list, total, rows.Err()
}