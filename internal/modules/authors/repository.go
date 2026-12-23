package authors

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

func (r *Repository) Create(ctx context.Context, name, bio string) (*Author, error) {
	var a Author
	err := r.db.QueryRow(ctx, `
		INSERT INTO authors (name, bio) VALUES ($1, $2)
		RETURNING id, name, COALESCE(bio,''), created_at, updated_at
	`, name, bio).Scan(&a.ID, &a.Name, &a.Bio, &a.CreatedAt, &a.UpdatedAt)
	return &a, err
}

func (r *Repository) List(ctx context.Context, limit, offset int) ([]Author, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM authors`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, name, COALESCE(bio,''), created_at, updated_at
		FROM authors ORDER BY name
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []Author
	for rows.Next() {
		var a Author
		if err := rows.Scan(&a.ID, &a.Name, &a.Bio, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, 0, err
		}
		list = append(list, a)
	}
	return list, total, rows.Err()
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Author, error) {
	var a Author
	err := r.db.QueryRow(ctx, `
		SELECT id, name, COALESCE(bio,''), created_at, updated_at
		FROM authors WHERE id = $1
	`, id).Scan(&a.ID, &a.Name, &a.Bio, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *Repository) Update(ctx context.Context, id string, name, bio *string) (*Author, error) {
	var a Author
	err := r.db.QueryRow(ctx, `
		UPDATE authors
		SET name = COALESCE($2, name),
		    bio  = COALESCE($3, bio),
		    updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, COALESCE(bio,''), created_at, updated_at
	`, id, name, bio).Scan(&a.ID, &a.Name, &a.Bio, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &a, nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM authors WHERE id = $1`, id)
	return err
}