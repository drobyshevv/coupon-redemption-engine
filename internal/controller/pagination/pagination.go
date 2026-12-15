package pagination

import (
	"net/http"
	"strconv"
)

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
	MaxPageNumber   = 1000
)

type PaginationMetadata struct {
	CurrentPage  int `json:"current_page"`
	PageSize     int `json:"page_size"`
	TotalRecords int `json:"total_records"`
	TotalPages   int `json:"total_pages"`
}

type PaginatedResponse[T any] struct {
	Metadata PaginationMetadata `json:"metadata"`
	Data     []T                `json:"data"`
}

type PaginationParams struct {
	Page  int
	Limit int
}

func (p PaginationParams) Offset() int {
	return (p.Page - 1) * p.Limit
}

func NewPagination(r *http.Request, defaultLimit int64, maxLimit int64) *PaginationParams {
	if (defaultLimit > maxLimit) || (defaultLimit <= 0) || (maxLimit <= 0) {
		defaultLimit = DefaultPageSize
		maxLimit = MaxPageSize
	}

	var page int64 = 1
	rawPage := r.URL.Query().Get("page")
	parsedPage, err := strconv.ParseInt(rawPage, 10, 64)
	if err == nil && parsedPage > 1 && parsedPage < MaxPageNumber {
		page = parsedPage
	}

	var limit int64 = defaultLimit
	rawLimit := r.URL.Query().Get("limit")
	parsedLimit, err := strconv.ParseInt(rawLimit, 10, 64)
	if err == nil && parsedLimit > 0 && parsedLimit <= maxLimit {
		limit = parsedLimit
	}

	return &PaginationParams{
		Page:  int(page),
		Limit: int(limit),
	}
}

func NewPaginatedResponse[T any](data []T, totalRecords int, pagination *PaginationParams) *PaginatedResponse[T] {
	totalPages := (totalRecords + pagination.Limit - 1) / pagination.Limit

	return &PaginatedResponse[T]{
		Metadata: PaginationMetadata{
			CurrentPage:  pagination.Page,
			PageSize:     pagination.Limit,
			TotalRecords: totalRecords,
			TotalPages:   totalPages,
		},
		Data: data,
	}
}
