// Package requestid carries a per-request identifier across HTTP, gRPC and
// asynq boundaries without depending on any of those packages.
package requestid

import (
	"context"

	"github.com/gogf/gf/v2/util/guid"
)

type contextKey struct{}

// New returns a new request identifier.
func New() string {
	return guid.S()
}

// With stores id in ctx.
func With(ctx context.Context, id string) context.Context {
	if id == "" {
		return ctx
	}
	return context.WithValue(ctx, contextKey{}, id)
}

// From returns the identifier stored in ctx, or "".
func From(ctx context.Context) string {
	id, _ := ctx.Value(contextKey{}).(string)
	return id
}
