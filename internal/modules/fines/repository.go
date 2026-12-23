package fines

import (
	"context"
	"errors"

	"library-management-api/internal/database"

	"github.com/jackc/pgx/v5"
)

type Repository struct {
	db database.DBTX
}

func NewRepository(db database.DBTX) *Repository { return &Repository{db: db} }

func (r *Repository) FindByID(ctx context.Context, id string) (*Fine, error) {
	var f Fine
	err := r.db.QueryRow(ctx, `
		SELECT id, loan_id, member_id, amount, paid_amount, status, created_at
		FROM fines WHERE id = $1
	`, id).Scan(&f.ID, &f.LoanID, &f.MemberID, &f.Amount, &f.PaidAmount, &f.Status, &f.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &f, nil
}

func (r *Repository) List(ctx context.Context, limit, offset int) ([]Fine, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM fines`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, loan_id, member_id, amount, paid_amount, status, created_at
		FROM fines ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []Fine
	for rows.Next() {
		var f Fine
		if err := rows.Scan(&f.ID, &f.LoanID, &f.MemberID, &f.Amount, &f.PaidAmount, &f.Status, &f.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, f)
	}
	return list, total, rows.Err()
}

func (r *Repository) ListByMember(ctx context.Context, memberID string, limit, offset int) ([]Fine, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM fines WHERE member_id = $1`, memberID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, loan_id, member_id, amount, paid_amount, status, created_at
		FROM fines WHERE member_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, memberID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []Fine
	for rows.Next() {
		var f Fine
		if err := rows.Scan(&f.ID, &f.LoanID, &f.MemberID, &f.Amount, &f.PaidAmount, &f.Status, &f.CreatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, f)
	}
	return list, total, rows.Err()
}

func (r *Repository) AddPayment(ctx context.Context, fineID string, amount float64, paidBy *string, note string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO payments (fine_id, amount, paid_by, note)
		VALUES ($1, $2, $3, $4)
	`, fineID, amount, paidBy, note)
	return err
}

func (r *Repository) ApplyPayment(ctx context.Context, fineID string, amount float64) (*Fine, error) {
	var f Fine
	err := r.db.QueryRow(ctx, `
		UPDATE fines
		SET paid_amount = paid_amount + $2,
		    status = CASE
		        WHEN paid_amount + $2 >= amount THEN 'PAID'
		        WHEN paid_amount + $2 > 0 THEN 'PARTIALLY_PAID'
		        ELSE status
		    END
		WHERE id = $1
		RETURNING id, loan_id, member_id, amount, paid_amount, status, created_at
	`, fineID, amount).Scan(&f.ID, &f.LoanID, &f.MemberID, &f.Amount, &f.PaidAmount, &f.Status, &f.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &f, nil
}

func (r *Repository) Waive(ctx context.Context, fineID string) (*Fine, error) {
	var f Fine
	err := r.db.QueryRow(ctx, `
		UPDATE fines SET status = 'WAIVED'
		WHERE id = $1
		RETURNING id, loan_id, member_id, amount, paid_amount, status, created_at
	`, fineID).Scan(&f.ID, &f.LoanID, &f.MemberID, &f.Amount, &f.PaidAmount, &f.Status, &f.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &f, nil
}