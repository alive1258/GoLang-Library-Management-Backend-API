package loans

import (
	"context"
	"log/slog"
	"time"

	"library-management-api/internal/config"
	"library-management-api/internal/database"
	"library-management-api/internal/shared/constants"
	apperr "library-management-api/internal/shared/errors"

	"github.com/jackc/pgx/v5"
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

// Issue creates a loan transactionally with row-level locking on the copy.
func (s *Service) Issue(ctx context.Context, req IssueRequest, issuedBy string) (*Loan, error) {
	var loan *Loan

	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		txRepo := NewRepository(tx)

		// 1) Verify member is active
		var memberStatus string
		err := tx.QueryRow(ctx, `SELECT status FROM members WHERE id = $1`, req.MemberID).Scan(&memberStatus)
		if err != nil {
			if err == pgx.ErrNoRows {
				return apperr.NotFound("MEMBER_NOT_FOUND", "Member not found")
			}
			return err
		}
		if memberStatus != constants.UserStatusActive {
			return apperr.Forbidden("MEMBER_INACTIVE", "Member account is not active")
		}

		// 2) Borrowing limit
		activeLoans, err := txRepo.CountActiveLoans(ctx, req.MemberID)
		if err != nil {
			return err
		}
		if activeLoans >= s.cfg.MaxBorrowLimit {
			return apperr.Forbidden("BORROW_LIMIT_REACHED",
				"Member has reached the maximum borrowing limit")
		}

		// 3) Outstanding fines
		outstanding, err := txRepo.CountUnpaidFines(ctx, req.MemberID)
		if err != nil {
			return err
		}
		if outstanding > 0 {
			return apperr.Forbidden("OUTSTANDING_FINES",
				"Member has unpaid fines and cannot borrow")
		}

		// 4) Lock the copy and verify status
		copyStatus, err := txRepo.LockCopy(ctx, req.BookCopyID)
		if err != nil {
			return err
		}
		if copyStatus == "" {
			return apperr.NotFound("COPY_NOT_FOUND", "Book copy not found")
		}
		if copyStatus != constants.CopyStatusAvailable {
			return apperr.Conflict("BOOK_COPY_UNAVAILABLE",
				"Book copy is not available for borrowing")
		}

		// 5) Create loan
		dueAt := time.Now().AddDate(0, 0, s.cfg.LoanPeriodDays)
		loan, err = txRepo.Create(ctx, req.MemberID, req.BookCopyID, issuedBy, dueAt)
		if err != nil {
			return err
		}

		// 6) Update copy status
		if err := txRepo.UpdateCopyStatus(ctx, req.BookCopyID, constants.CopyStatusBorrowed); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}
	return loan, nil
}

// Return processes a return transactionally: marks loan returned, updates copy,
// computes fine if overdue, and promotes the next reservation if applicable.
func (s *Service) Return(ctx context.Context, loanID, returnedBy string) (*ReturnResult, error) {
	var result *ReturnResult

	err := database.WithTx(ctx, s.pool, func(tx pgx.Tx) error {
		txRepo := NewRepository(tx)

		loan, err := txRepo.LockLoan(ctx, loanID)
		if err != nil {
			return err
		}
		if loan == nil {
			return apperr.NotFound("LOAN_NOT_FOUND", "Loan not found")
		}
		if loan.Status == constants.LoanStatusReturned {
			return apperr.Conflict("LOAN_ALREADY_RETURNED", "This loan has already been returned")
		}
		if loan.Status == constants.LoanStatusLost {
			return apperr.Conflict("LOAN_LOST", "This loan is marked as lost")
		}

		now := time.Now()
		overdueDays := 0
		fineAmount := 0.0

		if now.After(loan.DueAt) {
			// Day-based overdue calculation
			overdueDays = int(now.Sub(loan.DueAt).Hours() / 24)
			if overdueDays < 1 {
				overdueDays = 1
			}
			fineAmount = float64(overdueDays) * s.cfg.DailyFineRate
		}

		// Mark loan returned
		updated, err := txRepo.MarkReturned(ctx, loan.ID, returnedBy, now)
		if err != nil {
			return err
		}

		// Update copy to available (or reserved if a reservation is waiting)
		nextReservation, err := promoteNextReservation(ctx, tx, loan.BookCopyID)
		if err != nil {
			return err
		}

		if nextReservation != nil {
			if err := txRepo.UpdateCopyStatus(ctx, loan.BookCopyID, constants.CopyStatusReserved); err != nil {
				return err
			}
		} else {
			if err := txRepo.UpdateCopyStatus(ctx, loan.BookCopyID, constants.CopyStatusAvailable); err != nil {
				return err
			}
		}

		// Create fine if overdue
		var fineID *string
		if fineAmount > 0 {
			id, err := createFine(ctx, tx, loan.ID, loan.MemberID, fineAmount)
			if err != nil {
				return err
			}
			fineID = &id
		}

		result = &ReturnResult{
			Loan:        *updated,
			OverdueDays: overdueDays,
			FineAmount:  fineAmount,
			FineID:      fineID,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	slog.Info("loan returned",
		"loan_id", loanID,
		"overdue_days", result.OverdueDays,
		"fine", result.FineAmount)

	return result, nil
}

// promoteNextReservation finds the next eligible reservation for the book
// that owns the given copy, and marks it READY.
func promoteNextReservation(ctx context.Context, tx pgx.Tx, copyID string) (*string, error) {
	var bookID string
	if err := tx.QueryRow(ctx, `SELECT book_id FROM book_copies WHERE id = $1`, copyID).Scan(&bookID); err != nil {
		return nil, err
	}

	var reservationID string
	err := tx.QueryRow(ctx, `
		SELECT id FROM reservations
		WHERE book_id = $1 AND status = 'PENDING'
		ORDER BY reserved_at ASC
		LIMIT 1
		FOR UPDATE SKIP LOCKED
	`, bookID).Scan(&reservationID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	_, err = tx.Exec(ctx, `
		UPDATE reservations
		SET status = 'READY', expires_at = NOW() + INTERVAL '3 days'
		WHERE id = $1
	`, reservationID)
	if err != nil {
		return nil, err
	}
	return &reservationID, nil
}

func createFine(ctx context.Context, tx pgx.Tx, loanID, memberID string, amount float64) (string, error) {
	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO fines (loan_id, member_id, amount, paid_amount, status)
		VALUES ($1, $2, $3, 0, 'UNPAID')
		RETURNING id
	`, loanID, memberID, amount).Scan(&id)
	return id, err
}

func (s *Service) Get(ctx context.Context, id string) (*Loan, error) {
	l, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if l == nil {
		return nil, apperr.NotFound("LOAN_NOT_FOUND", "Loan not found")
	}
	return l, nil
}

func (s *Service) List(ctx context.Context, limit, offset int) ([]Loan, int, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *Service) ListActive(ctx context.Context, limit, offset int) ([]Loan, int, error) {
	return s.repo.ListActive(ctx, limit, offset)
}

func (s *Service) ListOverdue(ctx context.Context, limit, offset int) ([]Loan, int, error) {
	return s.repo.ListOverdue(ctx, limit, offset)
}

func (s *Service) ListByMember(ctx context.Context, memberID string, limit, offset int) ([]Loan, int, error) {
	return s.repo.ListByMember(ctx, memberID, limit, offset)
}