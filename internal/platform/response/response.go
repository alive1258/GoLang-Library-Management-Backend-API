package response

import (
	"net/http"

	"library-management-api/internal/shared/errors"
	"library-management-api/internal/shared/pagination"

	"github.com/labstack/echo/v4"
)

type SuccessEnvelope struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Meta    any    `json:"meta,omitempty"`
}

type ErrorEnvelope struct {
	Success bool         `json:"success"`
	Message string       `json:"message"`
	Error   ErrorDetails `json:"error"`
}

type ErrorDetails struct {
	Code    string `json:"code"`
	Details any    `json:"details"`
}

func OK(c echo.Context, message string, data any) error {
	return c.JSON(http.StatusOK, SuccessEnvelope{
		Success: true, Message: message, Data: data,
	})
}

func Created(c echo.Context, message string, data any) error {
	return c.JSON(http.StatusCreated, SuccessEnvelope{
		Success: true, Message: message, Data: data,
	})
}

func OKPaginated(c echo.Context, message string, data any, meta pagination.Meta) error {
	return c.JSON(http.StatusOK, SuccessEnvelope{
		Success: true, Message: message, Data: data, Meta: meta,
	})
}

func NoContent(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

// Error writes an error envelope. If err is an *AppError, its status/code
// are used; otherwise it becomes a 500.
func Error(c echo.Context, err error) error {
	if appErr, ok := errors.AsAppError(err); ok {
		return c.JSON(appErr.Status, ErrorEnvelope{
			Success: false,
			Message: appErr.Message,
			Error: ErrorDetails{
				Code:    appErr.Code,
				Details: appErr.Details,
			},
		})
	}

	return c.JSON(http.StatusInternalServerError, ErrorEnvelope{
		Success: false,
		Message: "Internal server error",
		Error: ErrorDetails{
			Code:    "INTERNAL_ERROR",
			Details: nil,
		},
	})
}