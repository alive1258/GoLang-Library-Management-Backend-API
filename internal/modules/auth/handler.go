package auth

import (
	"library-management-api/internal/middleware"
	"library-management-api/internal/platform/response"
	"library-management-api/internal/platform/validator"
	"library-management-api/internal/shared/errors"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(c echo.Context) error {
	var req RegisterRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	res, err := h.svc.Register(c.Request().Context(), req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.Created(c, "User registered successfully", res)
}

func (h *Handler) Login(c echo.Context) error {
	var req LoginRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	res, err := h.svc.Login(c.Request().Context(), req)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Login successful", res)
}

func (h *Handler) Refresh(c echo.Context) error {
	var req RefreshRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	res, err := h.svc.Refresh(c.Request().Context(), req.RefreshToken)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Token refreshed successfully", res)
}

func (h *Handler) Logout(c echo.Context) error {
	var req RefreshRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	if err := h.svc.Logout(c.Request().Context(), req.RefreshToken); err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Logout successful", nil)
}

func (h *Handler) Me(c echo.Context) error {
	userID := middleware.UserID(c)
	if userID == "" {
		return response.Error(c, errors.Unauthorized("UNAUTHORIZED", "Not authenticated"))
	}
	user, err := h.svc.Me(c.Request().Context(), userID)
	if err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Profile retrieved successfully", user)
}

func (h *Handler) ChangePassword(c echo.Context) error {
	var req ChangePasswordRequest
	if err := validator.BindAndValidate(c, &req); err != nil {
		return response.Error(c, err)
	}
	userID := middleware.UserID(c)
	if err := h.svc.ChangePassword(c.Request().Context(), userID, req); err != nil {
		return response.Error(c, err)
	}
	return response.OK(c, "Password changed successfully", nil)
}