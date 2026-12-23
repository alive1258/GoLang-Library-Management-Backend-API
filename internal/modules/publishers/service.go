package publishers

import (
	"context"

	apperr "library-management-api/internal/shared/errors"
)

type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(ctx context.Context, req CreateRequest) (*Publisher, error) {
	return s.repo.Create(ctx, req)
}
func (s *Service) List(ctx context.Context, limit, offset int) ([]Publisher, int, error) {
	return s.repo.List(ctx, limit, offset)
}
func (s *Service) Get(ctx context.Context, id string) (*Publisher, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, apperr.NotFound("PUBLISHER_NOT_FOUND", "Publisher not found")
	}
	return p, nil
}
func (s *Service) Update(ctx context.Context, id string, req UpdateRequest) (*Publisher, error) {
	p, err := s.repo.Update(ctx, id, req)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, apperr.NotFound("PUBLISHER_NOT_FOUND", "Publisher not found")
	}
	return p, nil
}
func (s *Service) Delete(ctx context.Context, id string) error {
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}