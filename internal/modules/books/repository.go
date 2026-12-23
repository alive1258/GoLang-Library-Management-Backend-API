package books

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"library-management-api/internal/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Repository struct {
	db database.DBTX
}

func NewRepository(db database.DBTX) *Repository { return &Repository{db: db} }

var ErrDuplicateISBN = errors.New("isbn already exists")

// CreateWithCopies inserts a book, its author associations, and initial copies
// all inside one transaction (caller passes the tx as DBTX).
func (r *Repository) CreateWithCopies(ctx context.Context, req CreateRequest) (*Book, error) {
	var b Book
	var isbn *string
	if req.ISBN != "" {
		isbn = &req.ISBN
	}
	var lang *string
	if req.Language != "" {
		lang = &req.Language
	}

	err := r.db.QueryRow(ctx, `
		INSERT INTO books (title, isbn, description, category_id, publisher_id, publication_year, language)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id, title, COALESCE(isbn,''), COALESCE(description,''),
		          category_id, publisher_id, publication_year,
		          COALESCE(language,''), created_at, updated_at
	`, req.Title, isbn, req.Description, req.CategoryID, req.PublisherID, req.PublicationYear, lang).
		Scan(&b.ID, &b.Title, &b.ISBN, &b.Description, &b.CategoryID, &b.PublisherID,
			&b.PublicationYear, &b.Language, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateISBN
		}
		return nil, err
	}

	for _, aid := range req.AuthorIDs {
		if _, err := r.db.Exec(ctx, `
			INSERT INTO book_authors (book_id, author_id) VALUES ($1, $2)
			ON CONFLICT DO NOTHING
		`, b.ID, aid); err != nil {
			return nil, err
		}
	}

	b.AuthorIDs = req.AuthorIDs

	// Create initial copies
	for i := 0; i < req.InitialCopies; i++ {
		barcode := fmt.Sprintf("BC-%s-%04d", strings.ToUpper(b.ID[:8]), i+1)
		if _, err := r.db.Exec(ctx, `
			INSERT INTO book_copies (book_id, barcode, status, condition)
			VALUES ($1, $2, 'AVAILABLE', 'GOOD')
		`, b.ID, barcode); err != nil {
			return nil, err
		}
	}
	b.TotalCopies = req.InitialCopies
	b.AvailableCopies = req.InitialCopies

	return &b, nil
}

func (r *Repository) FindByID(ctx context.Context, id string) (*Book, error) {
	var b Book
	err := r.db.QueryRow(ctx, `
		SELECT b.id, b.title, COALESCE(b.isbn,''), COALESCE(b.description,''),
		       b.category_id, b.publisher_id, b.publication_year,
		       COALESCE(b.language,''), b.created_at, b.updated_at,
		       (SELECT COUNT(*) FROM book_copies bc WHERE bc.book_id = b.id),
		       (SELECT COUNT(*) FROM book_copies bc WHERE bc.book_id = b.id AND bc.status = 'AVAILABLE')
		FROM books b WHERE b.id = $1
	`, id).Scan(&b.ID, &b.Title, &b.ISBN, &b.Description,
		&b.CategoryID, &b.PublisherID, &b.PublicationYear, &b.Language,
		&b.CreatedAt, &b.UpdatedAt, &b.TotalCopies, &b.AvailableCopies)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	// Authors
	rows, err := r.db.Query(ctx, `SELECT author_id FROM book_authors WHERE book_id = $1`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var aid string
		if err := rows.Scan(&aid); err != nil {
			return nil, err
		}
		b.AuthorIDs = append(b.AuthorIDs, aid)
	}

	return &b, nil
}

func (r *Repository) Update(ctx context.Context, id string, req UpdateRequest) (*Book, error) {
	_, err := r.db.Exec(ctx, `
		UPDATE books
		SET title = COALESCE($2, title),
		    isbn = COALESCE($3, isbn),
		    description = COALESCE($4, description),
		    category_id = COALESCE($5, category_id),
		    publisher_id = COALESCE($6, publisher_id),
		    publication_year = COALESCE($7, publication_year),
		    language = COALESCE($8, language),
		    updated_at = NOW()
		WHERE id = $1
	`, id, req.Title, req.ISBN, req.Description, req.CategoryID,
		req.PublisherID, req.PublicationYear, req.Language)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrDuplicateISBN
		}
		return nil, err
	}

	if req.AuthorIDs != nil {
		if _, err := r.db.Exec(ctx, `DELETE FROM book_authors WHERE book_id = $1`, id); err != nil {
			return nil, err
		}
		for _, aid := range req.AuthorIDs {
			if _, err := r.db.Exec(ctx, `
				INSERT INTO book_authors (book_id, author_id) VALUES ($1, $2)
				ON CONFLICT DO NOTHING
			`, id, aid); err != nil {
				return nil, err
			}
		}
	}

	return r.FindByID(ctx, id)
}

func (r *Repository) Search(ctx context.Context, f SearchFilter) ([]Book, int, error) {
	where := []string{"1=1"}
	args := []any{}
	idx := 1

	if f.Search != "" {
		where = append(where, fmt.Sprintf("(b.title ILIKE $%d OR COALESCE(b.isbn,'') ILIKE $%d)", idx, idx))
		args = append(args, "%"+f.Search+"%")
		idx++
	}
	if f.CategoryID != "" {
		where = append(where, fmt.Sprintf("b.category_id = $%d", idx))
		args = append(args, f.CategoryID)
		idx++
	}
	if f.AuthorID != "" {
		where = append(where, fmt.Sprintf(`EXISTS (SELECT 1 FROM book_authors ba WHERE ba.book_id = b.id AND ba.author_id = $%d)`, idx))
		args = append(args, f.AuthorID)
		idx++
	}
	if f.Available != nil && *f.Available {
		where = append(where, `EXISTS (SELECT 1 FROM book_copies bc WHERE bc.book_id = b.id AND bc.status = 'AVAILABLE')`)
	}

	whereSQL := strings.Join(where, " AND ")

	sortCol := "b.title"
	if f.SortBy != "" {
		switch f.SortBy {
		case "title", "created_at", "publication_year":
			sortCol = "b." + f.SortBy
		}
	}
	order := "ASC"
	if strings.EqualFold(f.Order, "desc") {
		order = "DESC"
	}

	var total int
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM books b WHERE %s", whereSQL)
	if err := r.db.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	querySQL := fmt.Sprintf(`
		SELECT b.id, b.title, COALESCE(b.isbn,''), COALESCE(b.description,''),
		       b.category_id, b.publisher_id, b.publication_year,
		       COALESCE(b.language,''), b.created_at, b.updated_at,
		       (SELECT COUNT(*) FROM book_copies bc WHERE bc.book_id = b.id),
		       (SELECT COUNT(*) FROM book_copies bc WHERE bc.book_id = b.id AND bc.status = 'AVAILABLE')
		FROM books b
		WHERE %s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d
	`, whereSQL, sortCol, order, idx, idx+1)
	args = append(args, f.Limit, f.Offset)

	rows, err := r.db.Query(ctx, querySQL, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []Book
	for rows.Next() {
		var b Book
		if err := rows.Scan(&b.ID, &b.Title, &b.ISBN, &b.Description,
			&b.CategoryID, &b.PublisherID, &b.PublicationYear, &b.Language,
			&b.CreatedAt, &b.UpdatedAt, &b.TotalCopies, &b.AvailableCopies); err != nil {
			return nil, 0, err
		}
		list = append(list, b)
	}
	return list, total, rows.Err()
}

// --- Copies ---

func (r *Repository) ListCopies(ctx context.Context, bookID string) ([]BookCopy, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, book_id, barcode, status, condition, created_at, updated_at
		FROM book_copies WHERE book_id = $1 ORDER BY barcode
	`, bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []BookCopy
	for rows.Next() {
		var c BookCopy
		if err := rows.Scan(&c.ID, &c.BookID, &c.Barcode, &c.Status, &c.Condition, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func (r *Repository) AddCopies(ctx context.Context, bookID string, count int) error {
	for i := 0; i < count; i++ {
		barcode := fmt.Sprintf("BC-%s-%s", strings.ToUpper(bookID[:8]), uuid.NewString()[:8])
		if _, err := r.db.Exec(ctx, `
			INSERT INTO book_copies (book_id, barcode, status, condition)
			VALUES ($1, $2, 'AVAILABLE', 'GOOD')
		`, bookID, barcode); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM books WHERE id = $1`, id)
	return err
}