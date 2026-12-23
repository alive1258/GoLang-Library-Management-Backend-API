package publishers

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

func (r *Repository) Create(ctx context.Context, req CreateRequest) (*Publisher, error) {
	var p Publisher
	err := r.db.QueryRow(ctx, `
		INSERT INTO publishers (name, address, phone, email) VALUES ($1,$2,$3,$4)
		RETURNING id, name, COALESCE(address,''), COALESCE(phone,''), COALESCE(email,''), created_at, updated_at
	`, req.Name, req.Address, req.Phone, req.Email).
		Scan(&p.ID, &p.Name, &p.Address, &p.Phone, &p.Email, &p.CreatedAt, &p.UpdatedAt)
	return &p, err
}

func (r *Repository) List(ctx context.Context, limit, offset int) ([]Publisher, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM publishers`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, name, COALESCE(address,''), COALESCE(phone,''), COALESCE(email,''), created_at, updated_at
		FROM publishers ORDER BY name
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []Publisher
	for rows.Next() {
		var p Publisher
		if err := rows.Scan(&p.ID, &p.Name, &p.Address, &p.Phone, &p.Email, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, p)
	}
	return list, total, rows.Err()
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Publisher, error) {
	var p Publisher
	err := r.db.QueryRow(ctx, `
		SELECT id, name, COALESCE(address,''), COALESCE(phone,''), COALESCE(email,''), created_at, updated_at
		FROM publishers WHERE id = $1
	`, id).Scan(&p.ID, &p.Name, &p.Address, &p.Phone, &p.Email, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *Repository) Update(ctx context.Context, id string, req UpdateRequest) (*Publisher, error) {
	var p Publisher
	err := r.db.QueryRow(ctx, `
		UPDATE publishers
		SET name = COALESCE($2, name),
		    address = COALESCE($3, address),
		    phone = COALESCE($4, phone),
		    email = COALESCE($5, email),
		    updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, COALESCE(address,''), COALESCE(phone,''), COALESCE(email,''), created_at, updated_at
	`, id, req.Name, req.Address, req.Phone, req.Email).
		Scan(&p.ID, &p.Name, &p.Address, &p.Phone, &p.Email, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM publishers WHERE id = $1`, id)
	return err
}