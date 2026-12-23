package middleware

import (
	"strings"

	"library-management-api/internal/platform/jwt"
	"library-management-api/internal/shared/errors"

	"github.com/labstack/echo/v4"
)

const (
	UserIDKey = "user_id"
	EmailKey  = "email"
	RolesKey  = "roles"
)

func Auth(jwtManager *jwt.Manager) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			header := c.Request().Header.Get("Authorization")
			if header == "" {
				return errors.Unauthorized("UNAUTHORIZED", "Missing authorization header")
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				return errors.Unauthorized("UNAUTHORIZED", "Invalid authorization header")
			}

			claims, err := jwtManager.ParseAccessToken(parts[1])
			if err != nil {
				return errors.Unauthorized("UNAUTHORIZED", "Invalid or expired token")
			}

			c.Set(UserIDKey, claims.UserID)
			c.Set(EmailKey, claims.Email)
			c.Set(RolesKey, claims.Roles)
			return next(c)
		}
	}
}

// Helpers to read values set by Auth middleware
func UserID(c echo.Context) string {
	v, _ := c.Get(UserIDKey).(string)
	return v
}

func UserEmail(c echo.Context) string {
	v, _ := c.Get(EmailKey).(string)
	return v
}

func UserRoles(c echo.Context) []string {
	v, _ := c.Get(RolesKey).([]string)
	return v
}