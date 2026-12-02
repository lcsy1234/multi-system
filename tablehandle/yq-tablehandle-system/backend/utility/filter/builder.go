// Package filter provides reusable query builders shared by DAO helpers.
// A builder mutates nothing global: it receives the current model and returns
// the model to continue with, so builders can be composed in any order.
package filter

import "github.com/gogf/gf/v2/database/gdb"

const (
	PageSizeDefault = 20   // Page default when PageSize is omitted.
	PageSizeMax     = 300  // Upper bound for PageSize.
	LimitDefault    = 20   // Limit applied for invalid Limiter values.
	LimitMax        = 1000 // Upper bound for Limit.
)

// QueryBuilder applies a query fragment to a model.
type QueryBuilder interface {
	Build(*gdb.Model) *gdb.Model
}

// QueryBuilderFunc adapts a function to QueryBuilder.
type QueryBuilderFunc func(*gdb.Model) *gdb.Model

// Build runs the function; a nil function leaves the model unchanged.
func (f QueryBuilderFunc) Build(m *gdb.Model) *gdb.Model {
	if f == nil {
		return m
	}
	return f(m)
}

// Build applies every non-nil builder to the model in order.
func Build(m *gdb.Model, builders ...QueryBuilder) *gdb.Model {
	for _, builder := range builders {
		if builder == nil {
			continue
		}
		m = builder.Build(m)
	}
	return m
}

// Order applies ORDER BY. An empty OrderBy is ignored.
type Order struct {
	OrderBy string `json:"orderBy" v:"max-length:32" example:"id"`                    // Column to sort by.
	Desc    bool   `json:"desc"    v:"boolean"       default:"false" example:"false"` // Sort descending.
}

// Build applies the ordering to the model.
func (o *Order) Build(m *gdb.Model) *gdb.Model {
	if o == nil || o.OrderBy == "" {
		return m
	}
	if o.Desc {
		return m.OrderDesc(o.OrderBy)
	}
	return m.OrderAsc(o.OrderBy)
}

// Pager applies OFFSET/LIMIT. Out-of-range values are normalized instead of
// failing the query.
type Pager struct {
	Page     int `json:"page"     v:"min:1"         default:"1"  example:"1"  dc:"Page number"`    // 1-based page number.
	PageSize int `json:"pageSize" v:"between:1,300" default:"20" example:"20" dc:"Items per page"` // Items per page.
}

// Build applies the pagination to the model.
func (p *Pager) Build(m *gdb.Model) *gdb.Model {
	if p == nil {
		return m
	}
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize <= 0 {
		p.PageSize = PageSizeDefault
	} else if p.PageSize > PageSizeMax {
		p.PageSize = PageSizeMax
	}
	return m.Page(p.Page, p.PageSize)
}

// Limiter applies LIMIT. A nil Limiter or Limit == -1 means "no limit"; any
// other out-of-range value falls back to LimitDefault.
type Limiter struct {
	Limit int `json:"limit" v:"between:1,1000" default:"50" example:"20" dc:"Maximum rows to return"` // Maximum rows; -1 disables the limit.
}

// Build applies the limit to the model.
func (l *Limiter) Build(m *gdb.Model) *gdb.Model {
	if l == nil || l.Limit == -1 {
		return m
	}
	if l.Limit < 1 || l.Limit > LimitMax {
		l.Limit = LimitDefault
	}
	return m.Limit(l.Limit)
}
