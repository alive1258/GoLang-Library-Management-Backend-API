package members

import (
	"context"
	"errors"
	"fmt"
	"time"

	apperr "library-management-api/internal/shared/errors"
)

type Service struct{ repo *Repository }

func NewService(repo *Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(ctx context.Context, req CreateRequest) (*Member, error) {
	if req.MemberCode == "" {
		req.MemberCode = fmt.Sprintf("MEM-%d", time.Now().Unix())
	}
	m, err := s.repo.Create(ctx, req)
	if err != nil {
		if errors.Is(err, ErrDuplicateCode) {
			return nil, apperr.Conflict("MEMBER_CODE_EXISTS", "Member code already exists")
		}
		return nil, err
	}
	return m, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Member, error) {
	m, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, apperr.NotFound("MEMBER_NOT_FOUND", "Member not found")
	}
	return m, nil
}

func (s *Service) GetByUserID(ctx context.Context, userID string) (*Member, error) {
	m, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, apperr.NotFound("MEMBER_NOT_FOUND", "Member profile not found")
	}
	return m, nil
}

func (s *Service) List(ctx context.Context, limit, offset int) ([]Member, int, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *Service) Update(ctx context.Context, id string, req UpdateRequest) (*Member, error) {
	m, err := s.repo.Update(ctx, id, req)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, apperr.NotFound("MEMBER_NOT_FOUND", "Member not found")
	}
	return m, nil
}

func (s *Service) UpdateStatus(ctx context.Context, id string, req StatusUpdateRequest) (*Member, error) {
	m, err := s.repo.UpdateStatus(ctx, id, req.Status)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, apperr.NotFound("MEMBER_NOT_FOUND", "Member not found")
	}
	return m, nil
}