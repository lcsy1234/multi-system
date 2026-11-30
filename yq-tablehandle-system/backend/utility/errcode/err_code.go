// Package errcode holds the built-in response codes shared by every service.
// 数值本身就是对外契约（rules/02-api-validation.md §7.1），业务代码引用这里的
// 常量，不要在调用处写裸数字。
package errcode

import "github.com/gogf/gf/v2/errors/gcode"

// 内置码文案：作为 gcode 的默认 message，调用方可用
// gerror.NewCode(errcode.CodeXxx, "更具体的文案") 覆盖。
const (
	MessageSuccess          = "成功"
	MessageOKCompat         = "操作成功"
	MessageUnauthorized     = "权限不足"
	MessageForbidden        = "禁止访问"
	MessageResourceNotFound = "资源不存在"
	MessageFieldInvalid     = "字段验证失败"
	MessageSystemError      = "系统错误，请稍后重试！"
)

var (
	// CodeSuccess 成功。
	CodeSuccess = gcode.New(0, MessageSuccess, nil)

	// CodeOKCompat 操作成功：仅兼容老系统逻辑，新接口不用。
	CodeOKCompat = gcode.New(200, MessageOKCompat, nil)

	// CodeUnauthorized 权限不足：未登录、凭证错误、越权统一 401。
	CodeUnauthorized = gcode.New(401, MessageUnauthorized, nil)

	// CodeForbidden 禁止访问：框架/网关已判定拒绝时透传。
	CodeForbidden = gcode.New(403, MessageForbidden, nil)

	// CodeResourceNotFound 资源不存在：路径不存在，或请求方法与接口声明不一致。
	CodeResourceNotFound = gcode.New(404, MessageResourceNotFound, nil)

	// CodeFieldInvalid 字段验证失败：v 标签在绑定阶段返回。
	CodeFieldInvalid = gcode.New(422, MessageFieldInvalid, nil)

	// CodeSystemError 系统错误：兜底文案。
	CodeSystemError = gcode.New(-1, MessageSystemError, nil)
)
