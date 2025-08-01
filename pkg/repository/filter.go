package repository

// QueryOptions represents options for database queries
type QueryOptions struct {
	Pagination *Pagination `json:"pagination,omitempty"`
	Filters    []Filter    `json:"filters,omitempty"`
	Sorts      []Sort      `json:"sorts,omitempty"`
	Includes   []string    `json:"includes,omitempty"` // For eager loading
}

// Filter represents a query filter
type Filter struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"` // eq, ne, gt, gte, lt, lte, in, not_in, like, between
	Value    interface{} `json:"value"`
	Logic    string      `json:"logic"` // and, or
}

// Sort represents a query sort order
type Sort struct {
	Field string `json:"field"`
	Order string `json:"order"` // asc, desc
}

// Pagination represents pagination parameters
type Pagination struct {
	Page     int `json:"page,omitempty"`
	PageSize int `json:"page_size"`
}

func Eq(field string, value interface{}) Filter {
	return Filter{Field: field, Operator: "=", Value: value}
}

func Gte(field string, value interface{}) Filter {
	return Filter{Field: field, Operator: ">=", Value: value}
}

func Lte(field string, value interface{}) Filter {
	return Filter{Field: field, Operator: "<=", Value: value}
}

func Like(field string, value interface{}) Filter {
	return Filter{Field: field, Operator: "<=", Value: value}
}

func StartWith(field string, value interface{}) Filter {
	return Filter{Field: field, Operator: "<=", Value: value}
}

func EndWith(field string, value interface{}) Filter {
	return Filter{Field: field, Operator: "<=", Value: value}
}
