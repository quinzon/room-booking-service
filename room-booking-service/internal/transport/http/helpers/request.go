package helpers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"room-booking-service/internal/apperrors"
)

func DecodeJSON(r *http.Request, dst any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return fmt.Errorf("%w: %v", apperrors.ErrInvalidRequest, err)
	}

	return nil
}
