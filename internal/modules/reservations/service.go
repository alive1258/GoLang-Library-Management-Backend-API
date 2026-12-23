package reservations

import (
	"context"
	"errors"
	"time"

	"library-management-api/internal/config"
	"library-management-api/internal/shared/constants"
	apperr "library-management-api/internal/shared/errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	repo *Repository
	pool *pgxpool.Pool
	cfg  *config.Config
}

func NewService(repo *Repository, pool *pgxpool.Pool, cfg *config.Config) *Service {
	return &Service{repo: repo, pool: pool, cfg: cfg}
}

func (s *Service) Create(ctx context.Context, req CreateRequest) (*Reservation, error) {
	// Verify member is active
	var status string
	err := s.pool.QueryRow(ctx, `SELECT status FROM members WHERE id = $1`, req.MemberID).Scan(&status)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, apperr.NotFound("MEMBER_NOT_FOUND", "Member not found")
		}
		return nil, err
	}
	if status != constants.UserStatusActive {
		return nil, apperr.Forbidden("MEMBER_INACTIVE", "Member is not active")
	}

	// Check the member's current active reservations count
	var count int
	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM reservations
		WHERE member_id = $1 AND status IN ('PENDING','READY')
	`, req.MemberID).Scan(&count); err != nil {
		return nil, err
	}
	if count >= s.cfg.MaxReservations {
		return nil, apperr.Forbidden("RESERVATION_LIMIT_REACHED",
			"Member has reached the maximum reservation limit")
	}

	res, err := s.repo.Create(ctx, req.MemberID, req.BookID)
	if err != nil {
		if errors.Is(err, ErrDuplicateActive) {
			return nil, apperr.Conflict("DUPLICATE_RESERVATION",
				"Member already has an active reservation for this book")
		}
		return nil, err
	}
	return res, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Reservation, error) {
	res, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, apperr.NotFound("RESERVATION_NOT_FOUND", "Reservation not found")
	}
	return res, nil
}

func (s *Service) List(ctx context.Context, limit, offset int) ([]Reservation, int, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *Service) ListByMember(ctx context.Context, memberID string, limit, offset int) ([]Reservation, int, error) {
	return s.repo.ListByMember(ctx, memberID, limit, offset)
}

func (s *Service) Cancel(ctx context.Context, id string) (*Reservation, error) {
	res, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if res.Status != constants.ReservationStatusPending && res.Status != constants.ReservationStatusReady {
		return nil, apperr.Conflict("CANNOT_CANCEL", "Only PENDING or READY reservations can be cancelled")
	}
	return s.repo.UpdateStatus(ctx, id, constants.ReservationStatusCancelled)
}

func (s *Service) Fulfill(ctx context.Context, id string) (*Reservation, error) {
	res, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if res.Status != constants.ReservationStatusReady {
		return nil, apperr.Conflict("CANNOT_FULFILL", "Only READY reservations can be fulfilled")
	}
	return s.repo.UpdateStatus(ctx, id, constants.ReservationStatusFulfilled)
}

// ExpireOld marks READY reservations whose expires_at has passed as EXPIRED.
func (s *Service) ExpireOld(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE reservations SET status = 'EXPIRED'
		WHERE status = 'READY' AND expires_at IS NOT NULL AND expires_at < $1
	`, time.Now())
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}