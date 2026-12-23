package validator

import (
	"library-management-api/internal/shared/errors"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type CustomValidator struct {
	v *validator.Validate
}

func New() *CustomValidator {
	return &CustomValidator{v: validator.New()}
}

func (cv *CustomValidator) Validate(i any) error {
	if err := cv.v.Struct(i); err != nil {
		if ve, ok := err.(validator.ValidationErrors); ok {
			msgs := make(map[string]string, len(ve))
			for _, fe := range ve {
				msgs[fe.Field()] = fe.Tag()
			}
			return errors.Validation("VALIDATION_ERROR", "Validation failed").
				WithDetails(msgs)
		}
		return errors.Validation("VALIDATION_ERROR", "Validation failed")
	}
	return nil
}

func BindAndValidate(c echo.Context, i any) error {
	if err := c.Bind(i); err != nil {
		return errors.BadRequest("INVALID_REQUEST", "Invalid request body")
	}
	if err := c.Validate(i); err != nil {
		return err
	}
	return nil
}