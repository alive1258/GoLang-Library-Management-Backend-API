package members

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

var ErrDuplicateCode = errors.New("member code already exists")

func (r *Repository) Create(ctx context.Context, req CreateRequest) (*Member, error) {
	var m Member
	err := r.db.QueryRow(ctx, `
		INSERT INTO members (user_id, member_code, phone, address, status)
		VALUES ($1, $2, $3, $4, 'ACTIVE')
		RETURNING id, user_id, member_code, COALESCE(phone,''), COALESCE(address,''),
		          membership_start, membership_end, status, created_at, updated_at
	`, req.UserID, req.MemberCode, req.Phone, req.Address).
		Scan(&m.ID, &m.UserID, &m.MemberCode, &m.Phone, &m.Address,
			&m.MembershipStart, &m.MembershipEnd, &m.Status, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateCode
		}
		return nil, err
	}
	return &m, nil
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Member, error) {
	var m Member
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, member_code, COALESCE(phone,''), COALESCE(address,''),
		       membership_start, membership_end, status, created_at, updated_at
		FROM members WHERE id = $1
	`, id).Scan(&m.ID, &m.UserID, &m.MemberCode, &m.Phone, &m.Address,
		&m.MembershipStart, &m.MembershipEnd, &m.Status, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *Repository) FindByUserID(ctx context.Context, userID string) (*Member, error) {
	var m Member
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, member_code, COALESCE(phone,''), COALESCE(address,''),
		       membership_start, membership_end, status, created_at, updated_at
		FROM members WHERE user_id = $1
	`, userID).Scan(&m.ID, &m.UserID, &m.MemberCode, &m.Phone, &m.Address,
		&m.MembershipStart, &m.MembershipEnd, &m.Status, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *Repository) List(ctx context.Context, limit, offset int) ([]Member, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM members`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, member_code, COALESCE(phone,''), COALESCE(address,''),
		       membership_start, membership_end, status, created_at, updated_at
		FROM members ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []Member
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.ID, &m.UserID, &m.MemberCode, &m.Phone, &m.Address,
			&m.MembershipStart, &m.MembershipEnd, &m.Status, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, m)
	}
	return list, total, rows.Err()
}

func (r *Repository) Update(ctx context.Context, id string, req UpdateRequest) (*Member, error) {
	var m Member
	err := r.db.QueryRow(ctx, `
		UPDATE members
		SET phone = COALESCE($2, phone),
		    address = COALESCE($3, address),
		    updated_at = NOW()
		WHERE id = $1
		RETURNING id, user_id, member_code, COALESCE(phone,''), COALESCE(address,''),
		          membership_start, membership_end, status, created_at, updated_at
	`, id, req.Phone, req.Address).
		Scan(&m.ID, &m.UserID, &m.MemberCode, &m.Phone, &m.Address,
			&m.MembershipStart, &m.MembershipEnd, &m.Status, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, id, status string) (*Member, error) {
	var m Member
	err := r.db.QueryRow(ctx, `
		UPDATE members SET status = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, user_id, member_code, COALESCE(phone,''), COALESCE(address,''),
		          membership_start, membership_end, status, created_at, updated_at
	`, id, status).
		Scan(&m.ID, &m.UserID, &m.MemberCode, &m.Phone, &m.Address,
			&m.MembershipStart, &m.MembershipEnd, &m.Status, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}