package categories

import (
	"context"
	"errors"

	apperr "library-management-api/internal/shared/errors"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(ctx context.Context, req CreateRequest) (*Category, error) {
	c, err := s.repo.Create(ctx, req.Name, req.Description)
	if err != nil {
		if errors.Is(err, ErrDuplicate) {
			return nil, apperr.Conflict("CATEGORY_EXISTS", "Category with this name already exists")
		}
		return nil, err
	}
	return c, nil
}

func (s *Service) List(ctx context.Context, limit, offset int) ([]Category, int, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *Service) Get(ctx context.Context, id string) (*Category, error) {
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, apperr.NotFound("CATEGORY_NOT_FOUND", "Category not found")
	}
	return c, nil
}

func (s *Service) Update(ctx context.Context, id string, req UpdateRequest) (*Category, error) {
	c, err := s.repo.Update(ctx, id, req.Name, req.Description)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, apperr.NotFound("CATEGORY_NOT_FOUND", "Category not found")
	}
	return c, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}