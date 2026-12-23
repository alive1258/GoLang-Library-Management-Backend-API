package middleware

import (
	"log/slog"
	"time"

	"github.com/labstack/echo/v4"
)

func Logger() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			if err != nil {
				c.Error(err)
			}

			req := c.Request()
			res := c.Response()

			attrs := []any{
				"method", req.Method,
				"uri", req.RequestURI,
				"status", res.Status,
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", c.Get(RequestIDKey),
				"remote_ip", c.RealIP(),
			}
			if err != nil {
				slog.Error("request failed", append(attrs, "error", err.Error())...)
			} else {
				slog.Info("request", attrs...)
			}

			return nil
		}
	}
}