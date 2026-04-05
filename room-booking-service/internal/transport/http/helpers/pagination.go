package helpers

import (
	"net/http"
	"strconv"

	"room-booking-service/internal/apperrors"
	"room-booking-service/internal/transport/http/dto"
	"room-booking-service/internal/transport/http/validation"
)

func ParsePagination(r *http.Request) (dto.PaginationQuery, error) {
	query := dto.PaginationQuery{
		Page:     dto.DefaultPage,
		PageSize: dto.DefaultPageSize,
	}

	if pageValue := r.URL.Query().Get("page"); pageValue != "" {
		parsedPage, err := strconv.Atoi(pageValue)
		if err != nil {
			return dto.PaginationQuery{}, apperrors.ErrInvalidRequest
		}

		query.Page = parsedPage
	}

	if pageSizeValue := r.URL.Query().Get("pageSize"); pageSizeValue != "" {
		parsedPageSize, err := strconv.Atoi(pageSizeValue)
		if err != nil {
			return dto.PaginationQuery{}, apperrors.ErrInvalidRequest
		}

		query.PageSize = parsedPageSize
	}

	if err := validation.Validate(query); err != nil {
		return dto.PaginationQuery{}, err
	}

	return query, nil
}
