package pagination

import "strconv"

const (
	DefaultPageSize = 10
	MaxPageSize     = 100
)

// Params holds a validated page window for list queries.
type Params struct {
	Page     int
	PageSize int
	Offset   int
}

// PageResult is the common list envelope for paginated report APIs.
type PageResult[T any] struct {
	Items      []T   `json:"items"`
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalCount int64 `json:"total_count"`
}

// FromQueryValues normalizes page and page_size from HTTP query strings.
func FromQueryValues(pageRaw, pageSizeRaw string) Params {
	page := parsePositiveInt(pageRaw, 1)
	pageSize := parsePositiveInt(pageSizeRaw, DefaultPageSize)
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}
	return Params{
		Page:     page,
		PageSize: pageSize,
		Offset:   (page - 1) * pageSize,
	}
}

func parsePositiveInt(raw string, defaultValue int) int {
	if raw == "" {
		return defaultValue
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return defaultValue
	}
	return n
}

// NewPageResult builds a JSON-ready page for the given slice (already limited in SQL).
func NewPageResult[T any](items []T, params Params, totalCount int64) PageResult[T] {
	if items == nil {
		items = []T{}
	}
	return PageResult[T]{
		Items:      items,
		Page:       params.Page,
		PageSize:   params.PageSize,
		TotalCount: totalCount,
	}
}