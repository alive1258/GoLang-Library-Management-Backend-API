package authors

import (
	"context"

	apperr "library-management-api/internal/shared/errors"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(ctx context.Context, req CreateRequest) (*Author, error) {
	return s.repo.Create(ctx, req.Name, req.Bio)
}

func (s *Service) List(ctx context.Context, limit, offset int) ([]Author, int, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *Service) Get(ctx context.Context, id string) (*Author, error) {
	a, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, apperr.NotFound("AUTHOR_NOT_FOUND", "Author not found")
	}
	return a, nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateRequest) (*Author, error) {
	a, err := s.repo.Update(ctx, id, req.Name, req.Bio)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return nil, apperr.NotFound("AUTHOR_NOT_FOUND", "Author not found")
	}
	return a, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}