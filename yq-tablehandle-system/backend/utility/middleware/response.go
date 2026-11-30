// Package middleware contains the HTTP middleware chain.
package middleware

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"

	"multi-system/yq-tablehandle-system/backend/utility/errcode"
	"multi-system/yq-tablehandle-system/backend/utility/requestid"
)

// APIResponse is the envelope returned by every API endpoint.
type APIResponse struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Data      any    `json:"data"`
	RequestId string `json:"requestId,omitempty"`
}

// 内置码统一定义在 utility/errcode（rules/02-api-validation.md §7.1），
// 这里只做 gf 内置码 → 对外契约码的映射，不再重复写数值。
const (
	messageOK       = "OK"
	messageInternal = "内部错误，请联系管理员"
)

var (
	// builtinCode 把 gf 内置码收敛到对外契约码：字段级 51/53/54 → 422，
	// 未授权 61 → 401，未命中 65 → 404。命中时沿用原码 message。
	builtinCode = map[int]int{
		gcode.CodeValidationFailed.Code(): errcode.CodeFieldInvalid.Code(),
		gcode.CodeInvalidParameter.Code(): errcode.CodeFieldInvalid.Code(),
		gcode.CodeMissingParameter.Code(): errcode.CodeFieldInvalid.Code(),
		gcode.CodeNotAuthorized.Code():    errcode.CodeUnauthorized.Code(),
		gcode.CodeNotFound.Code():         errcode.CodeResourceNotFound.Code(),
	}

	// clientErrorCodes 是六位业务码之外、允许把原始文案透给调用方的码。
	clientErrorCodes = map[int]struct{}{
		gcode.CodeInvalidRequest.Code():           {},
		gcode.CodeBusinessValidationFailed.Code(): {},
		errcode.CodeUnauthorized.Code():           {},
		errcode.CodeForbidden.Code():              {},
		errcode.CodeResourceNotFound.Code():       {},
		errcode.CodeFieldInvalid.Code():           {},
	}
)

// HandlerResponse wraps the structured handler result (or error) into
// APIResponse. Handlers that write directly to the response bypass it.
//
// Panics are caught inside ghttp.Middleware.Next, which answers with
// "500 + raw exception text" before control returns here. That body is
// cleared for CodeInternalPanic so the caller still gets the envelope, and the
// raw panic text never leaves the process.
func HandlerResponse(r *ghttp.Request) {
	r.Middleware.Next()

	err := r.GetError()
	if r.Response.BytesWritten() > 0 {
		return
	}
	if r.Response.BufferLength() > 0 {
		if err == nil || gerror.Code(err).Code() != gcode.CodeInternalPanic.Code() {
			return
		}
		r.Response.ClearBuffer()
	}

	code, message := resultOf(r.Context(), err)
	r.Response.WriteJson(APIResponse{
		Code:      code,
		Message:   message,
		Data:      r.GetHandlerResponse(),
		RequestId: requestid.From(r.Context()),
	})
}

// resultOf 把 handler 的错误收敛成对外 code 与 message：
// 成功 → 0 / "OK"；调用方错误 → 对外码 + 原文案；其余 → -1 或脱敏文案，
// 细节只进日志，避免 SQL、连接串、堆栈泄漏给调用方。
func resultOf(ctx context.Context, err error) (int, string) {
	if err == nil {
		return errcode.CodeSuccess.Code(), messageOK
	}
	code := normalizeCode(gerror.Code(err))
	// panic 与裸 error 统一兜底成 -1（系统错误）。
	if code.Code() == gcode.CodeInternalPanic.Code() {
		code = gcode.CodeNil
	}
	if isClientError(code.Code()) {
		return code.Code(), err.Error()
	}
	glog.Errorf(ctx, "request failed: %+v", err)
	if code.Code() == gcode.CodeNil.Code() {
		return code.Code(), errcode.MessageSystemError
	}
	return code.Code(), messageInternal
}

// normalizeCode 把 gf 内置码映射成对外契约码；未登记的码原样返回。
func normalizeCode(code gcode.Code) gcode.Code {
	if mapped, ok := builtinCode[code.Code()]; ok {
		return gcode.New(mapped, code.Message(), nil)
	}
	return code
}

// isClientError 判断文案能否原样透给调用方：六位业务码一律透传，
// 其余只认 clientErrorCodes 白名单。
func isClientError(code int) bool {
	if isBusinessCode(code) {
		return true
	}
	_, ok := clientErrorCodes[code]
	return ok
}

// isBusinessCode reports whether code is a six-digit business code registered
// in consts (100000–999999). Their messages are written for the caller and must
// reach the client verbatim; gcode built-ins stay below 100.
func isBusinessCode(code int) bool {
	return code >= 100000 && code <= 999999
}
