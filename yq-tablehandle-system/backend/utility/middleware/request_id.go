package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"multi-system/yq-tablehandle-system/backend/utility/requestid"
)

// RequestID reuses the incoming X-Request-Id or generates one, stores it in the
// request context (so controllers, tasks and logs share it) and echoes it back.
func RequestID(r *ghttp.Request) {
	id := r.GetHeader("X-Request-Id")
	if id == "" {
		id = requestid.New()
	}
	r.SetCtx(requestid.With(r.Context(), id))
	r.Response.Header().Set("X-Request-Id", id)
	r.Middleware.Next()
}
