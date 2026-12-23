package middleware

import (
	"library-management-api/internal/shared/errors"

	"github.com/labstack/echo/v4"
)

// RequireRoles allows the request only if the user has at least one of the
// given roles.
func RequireRoles(roles ...string) echo.MiddlewareFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userRoles := UserRoles(c)
			for _, r := range userRoles {
				if _, ok := allowed[r]; ok {
					return next(c)
				}
			}
			return errors.Forbidden("FORBIDDEN", "You do not have permission to access this resource")
		}
	}
}