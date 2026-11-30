package filter

// ListInput is a reusable request shape for list endpoints. Filter is any
// struct understood by BuildFilter.
type ListInput[T any] struct {
	Filter T       `json:"filter"`
	Order  Order   `json:"order"`
	Limit  Limiter `json:"limit"`
}

// ListOutput is the matching list response.
type ListOutput[T any] struct {
	List []*T `json:"list"`
}

// PaginationInput is a reusable request shape for paginated endpoints.
type PaginationInput[T any] struct {
	Filter T     `json:"filter"`
	Order  Order `json:"order"`
	Pager  Pager `json:"pager"`
}

// PaginationOutput is the matching paginated response.
type PaginationOutput[T any] struct {
	List     []*T  `json:"list"`
	Page     int   `json:"page"`
	PageSize int   `json:"pageSize"`
	Total    int64 `json:"total"`
}
