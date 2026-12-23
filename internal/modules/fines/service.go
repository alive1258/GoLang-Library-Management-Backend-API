package fines

import (
	"context"

	"library-management-api/internal/database"
	"library-management-api/internal/shared/constants"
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

func (s *Service) Get(ctx context.Context, id string) (*Fine, error) {
	f, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, apperr.NotFound("FINE_NOT_FOUND", "Fine not found")
	}
	return f, nil
}

func (s *Service) List(ctx context.Context, limit, offset int) ([]Fine, int, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *Service) ListByMember(ctx context.Context, memberID string, limit, offset int) ([]Fine, int, error) {
	return s.repo.ListByMember(ctx, memberID, limit, offset)
}

// Pay records a payment and updates fine status atomically.
func (s *Service) Pay(ctx context.Context, fineID string, req PayRequest, paidBy string) (*Fine, error) {
	var fine *Fine
	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		txRepo := NewRepository(tx)

		existing, err := txRepo.FindByID(ctx, fineID)
		if err != nil {
			return err
		}
		if existing == nil {
			return apperr.NotFound("FINE_NOT_FOUND", "Fine not found")
		}
		if existing.Status == constants.FineStatusPaid || existing.Status == constants.FineStatusWaived {
			return apperr.Conflict("FINE_ALREADY_SETTLED", "This fine is already paid or waived")
		}

		outstanding := existing.Amount - existing.PaidAmount
		if req.Amount > outstanding {
			return apperr.BadRequest("OVERPAYMENT",
				"Payment amount exceeds the outstanding balance")
		}

		if err := txRepo.AddPayment(ctx, fineID, req.Amount, &paidBy, req.Note); err != nil {
			return err
		}
		fine, err = txRepo.ApplyPayment(ctx, fineID, req.Amount)
		return err
	})
	if err != nil {
		return nil, err
	}
	return fine, nil
}

func (s *Service) Waive(ctx context.Context, fineID string) (*Fine, error) {
	f, err := s.Get(ctx, fineID)
	if err != nil {
		return nil, err
	}
	if f.Status == constants.FineStatusPaid {
		return nil, apperr.Conflict("FINE_ALREADY_PAID", "Cannot waive a fully paid fine")
	}
	return s.repo.Waive(ctx, fineID)
}