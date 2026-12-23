package middleware

import (
	"log/slog"
	"net/http"

	"library-management-api/internal/platform/response"
	"library-management-api/internal/shared/errors"

	"github.com/labstack/echo/v4"
)

func ErrorHandler() echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed {
			return
		}

		if appErr, ok := errors.AsAppError(err); ok {
			_ = response.Error(c, appErr)
			return
		}

		// Echo's own errors (404, 405, etc.)
		if he, ok := err.(*echo.HTTPError); ok {
			code := "HTTP_ERROR"
			switch he.Code {
			case http.StatusNotFound:
				code = "NOT_FOUND"
			case http.StatusMethodNotAllowed:
				code = "METHOD_NOT_ALLOWED"
			}
			_ = response.Error(c, errors.New(he.Code, code, he.Message.(string)))
			return
		}

		slog.Error("unhandled error", "error", err)
		_ = response.Error(c, errors.Internal("Internal server error"))
	}
}