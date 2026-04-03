package validation

import (
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
	"room-booking-service/internal/apperrors"
)

var validatorInstance = validator.New(validator.WithRequiredStructEnabled())

func Validate(value any) error {
	err := validatorInstance.Struct(value)
	if err == nil {
		return nil
	}

	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return err
	}

	return fmt.Errorf("%w: %v", apperrors.ErrInvalidRequest, err)
}
