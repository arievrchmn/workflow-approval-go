package response

import "math"

type PaginationMeta struct {
	TotalItems  int64 `json:"total_items"`
	TotalPages  int   `json:"total_pages"`
	CurrentPage int   `json:"current_page"`
	Limit       int   `json:"limit"`
}

type PaginatedResponse[T any] struct {
	Items T              `json:"items"`
	Meta  PaginationMeta `json:"meta"`
}

func NewPaginatedResponse[T any](items T, totalItems int64, page, limit int) PaginatedResponse[T] {
	totalPages := int(math.Ceil(float64(totalItems) / float64(limit)))

	return PaginatedResponse[T]{
		Items: items,
		Meta: PaginationMeta{
			TotalItems:  totalItems,
			TotalPages:  totalPages,
			CurrentPage: page,
			Limit:       limit,
		},
	}
}
