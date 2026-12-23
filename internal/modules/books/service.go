package books

import (
	"context"
	"errors"

	"library-management-api/internal/database"
	apperr "library-management-api/internal/shared/errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	repo *Repository
	pool *pgxpool.Pool
}

func NewService(repo *Repository, pool *pgxpool.Pool) *Service {
	return &Service{repo: repo, pool: pool}
}

// Create runs the book + copies creation in a single transaction.
func (s *Service) Create(ctx context.Context, req CreateRequest) (*Book, error) {
	var book *Book
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		txRepo := NewRepository(tx)
		var err error
		book, err = txRepo.CreateWithCopies(ctx, req)
		if err != nil {
			if errors.Is(err, ErrDuplicateISBN) {
				return apperr.Conflict("ISBN_EXISTS", "A book with this ISBN already exists")
			}
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return book, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Book, error) {
	b, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, apperr.NotFound("BOOK_NOT_FOUND", "Book not found")
	}
	return b, nil
}

func (s *Service) Search(ctx context.Context, f SearchFilter) ([]Book, int, error) {
	return s.repo.Search(ctx, f)
}

func (s *Service) Update(ctx context.Context, id string, req UpdateRequest) (*Book, error) {
	b, err := s.repo.Update(ctx, id, req)
	if err != nil {
		if errors.Is(err, ErrDuplicateISBN) {
			return nil, apperr.Conflict("ISBN_EXISTS", "A book with this ISBN already exists")
		}
		return nil, err
	}
	if b == nil {
		return nil, apperr.NotFound("BOOK_NOT_FOUND", "Book not found")
	}
	return b, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) ListCopies(ctx context.Context, bookID string) ([]BookCopy, error) {
	if _, err := s.Get(ctx, bookID); err != nil {
		return nil, err
	}
	return s.repo.ListCopies(ctx, bookID)
}

func (s *Service) AddCopies(ctx context.Context, bookID string, count int) error {
	if _, err := s.Get(ctx, bookID); err != nil {
		return err
	}
	return s.repo.AddCopies(ctx, bookID, count)
}