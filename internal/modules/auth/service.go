package auth

import (
	"context"
	"errors"
	"time"

	"library-management-api/internal/config"
	"library-management-api/internal/platform/jwt"
	"library-management-api/internal/platform/password"
	"library-management-api/internal/shared/constants"
	apperr "library-management-api/internal/shared/errors"
)

type Service struct {
	repo       *Repository
	hasher     *password.Hasher
	jwtManager *jwt.Manager
	cfg        *config.Config
}

func NewService(repo *Repository, hasher *password.Hasher, jwtManager *jwt.Manager, cfg *config.Config) *Service {
	return &Service{repo: repo, hasher: hasher, jwtManager: jwtManager, cfg: cfg}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error) {
	if existing, err := s.repo.FindUserByEmail(ctx, req.Email); err != nil {
		return nil, err
	} else if existing != nil {
		return nil, apperr.Conflict("EMAIL_EXISTS", "Email is already registered")
	}

	hash, err := s.hasher.Hash(req.Password)
	if err != nil {
		return nil, apperr.Internal("failed to hash password")
	}

	user, err := s.repo.CreateUser(ctx, req.Name, req.Email, hash, constants.UserStatusActive)
	if err != nil {
		if errors.Is(err, ErrDuplicateEmail) {
			return nil, apperr.Conflict("EMAIL_EXISTS", "Email is already registered")
		}
		return nil, err
	}

	if err := s.repo.AssignRoleByName(ctx, user.ID, constants.RoleMember); err != nil {
		return nil, err
	}
	user.Roles = []string{constants.RoleMember}

	return s.issueTokens(ctx, user)
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	user, err := s.repo.FindUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apperr.Unauthorized("INVALID_CREDENTIALS", "Invalid email or password")
	}
	if user.Status != constants.UserStatusActive {
		return nil, apperr.Forbidden("ACCOUNT_DISABLED", "Account is not active")
	}
	if err := s.hasher.Compare(user.PasswordHash, req.Password); err != nil {
		return nil, apperr.Unauthorized("INVALID_CREDENTIALS", "Invalid email or password")
	}
	return s.issueTokens(ctx, user)
}

func (s *Service) Refresh(ctx context.Context, rawRefreshToken string) (*AuthResponse, error) {
	hash := jwt.HashRefreshToken(rawRefreshToken)
	token, err := s.repo.FindRefreshToken(ctx, hash)
	if err != nil {
		return nil, err
	}
	if token == nil || token.Revoked {
		return nil, apperr.Unauthorized("INVALID_REFRESH_TOKEN", "Invalid or revoked refresh token")
	}
	if time.Now().After(token.ExpiresAt) {
		return nil, apperr.Unauthorized("REFRESH_TOKEN_EXPIRED", "Refresh token has expired")
	}

	// Rotation: revoke the old token, issue a new one
	if err := s.repo.RevokeRefreshToken(ctx, hash); err != nil {
		return nil, err
	}

	user, err := s.repo.FindUserByID(ctx, token.UserID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apperr.Unauthorized("USER_NOT_FOUND", "User not found")
	}
	return s.issueTokens(ctx, user)
}

func (s *Service) Logout(ctx context.Context, rawRefreshToken string) error {
	hash := jwt.HashRefreshToken(rawRefreshToken)
	return s.repo.RevokeRefreshToken(ctx, hash)
}

func (s *Service) ChangePassword(ctx context.Context, userID string, req ChangePasswordRequest) error {
	user, err := s.repo.FindUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if user == nil {
		return apperr.NotFound("USER_NOT_FOUND", "User not found")
	}
	if err := s.hasher.Compare(user.PasswordHash, req.OldPassword); err != nil {
		return apperr.BadRequest("INVALID_PASSWORD", "Current password is incorrect")
	}
	newHash, err := s.hasher.Hash(req.NewPassword)
	if err != nil {
		return apperr.Internal("failed to hash password")
	}
	if err := s.repo.UpdatePassword(ctx, userID, newHash); err != nil {
		return err
	}
	// Revoke all refresh tokens for security
	return s.repo.RevokeAllUserTokens(ctx, userID)
}

func (s *Service) Me(ctx context.Context, userID string) (*User, error) {
	user, err := s.repo.FindUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, apperr.NotFound("USER_NOT_FOUND", "User not found")
	}
	return user, nil
}

func (s *Service) issueTokens(ctx context.Context, user *User) (*AuthResponse, error) {
	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID, user.Email, user.Roles)
	if err != nil {
		return nil, apperr.Internal("failed to generate access token")
	}

	rawRefresh, refreshHash, expiresAt := s.jwtManager.GenerateRefreshToken()
	if err := s.repo.StoreRefreshToken(ctx, user.ID, refreshHash, expiresAt); err != nil {
		return nil, err
	}

	return &AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		User:         *user,
	}, nil
}