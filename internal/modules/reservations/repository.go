package reservations

import (
	"context"
	"errors"

	"library-management-api/internal/database"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Repository struct {
	db database.DBTX
}

func NewRepository(db database.DBTX) *Repository { return &Repository{db: db} }

var ErrDuplicateActive = errors.New("duplicate active reservation")

func (r *Repository) Create(ctx context.Context, memberID, bookID string) (*Reservation, error) {
	var res Reservation
	err := r.db.QueryRow(ctx, `
		INSERT INTO reservations (member_id, book_id, status)
		VALUES ($1, $2, 'PENDING')
		RETURNING id, member_id, book_id, status, reserved_at, expires_at
	`, memberID, bookID).
		Scan(&res.ID, &res.MemberID, &res.BookID, &res.Status, &res.ReservedAt, &res.ExpiresAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateActive
		}
		return nil, err
	}
	return &res, nil
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Reservation, error) {
	var res Reservation
	err := r.db.QueryRow(ctx, `
		SELECT id, member_id, book_id, status, reserved_at, expires_at
		FROM reservations WHERE id = $1
	`, id).Scan(&res.ID, &res.MemberID, &res.BookID, &res.Status, &res.ReservedAt, &res.ExpiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &res, nil
}

func (r *Repository) List(ctx context.Context, limit, offset int) ([]Reservation, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM reservations`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, member_id, book_id, status, reserved_at, expires_at
		FROM reservations ORDER BY reserved_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []Reservation
	for rows.Next() {
		var res Reservation
		if err := rows.Scan(&res.ID, &res.MemberID, &res.BookID, &res.Status, &res.ReservedAt, &res.ExpiresAt); err != nil {
			return nil, 0, err
		}
		list = append(list, res)
	}
	return list, total, rows.Err()
}

func (r *Repository) ListByMember(ctx context.Context, memberID string, limit, offset int) ([]Reservation, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM reservations WHERE member_id = $1`, memberID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, member_id, book_id, status, reserved_at, expires_at
		FROM reservations WHERE member_id = $1
		ORDER BY reserved_at DESC
		LIMIT $2 OFFSET $3
	`, memberID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []Reservation
	for rows.Next() {
		var res Reservation
		if err := rows.Scan(&res.ID, &res.MemberID, &res.BookID, &res.Status, &res.ReservedAt, &res.ExpiresAt); err != nil {
			return nil, 0, err
		}
		list = append(list, res)
	}
	return list, total, rows.Err()
}

func (r *Repository) UpdateStatus(ctx context.Context, id, status string) (*Reservation, error) {
	var res Reservation
	err := r.db.QueryRow(ctx, `
		UPDATE reservations SET status = $2 WHERE id = $1
		RETURNING id, member_id, book_id, status, reserved_at, expires_at
	`, id, status).Scan(&res.ID, &res.MemberID, &res.BookID, &res.Status, &res.ReservedAt, &res.ExpiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &res, nil
}