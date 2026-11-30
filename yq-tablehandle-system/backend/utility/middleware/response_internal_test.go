package middleware

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"multi-system/yq-tablehandle-system/backend/utility/errcode"
)

// TestResultOf 钉住「码 → 对外 code/message」的映射，HTTP 层用例只覆盖链路，
// 这里覆盖每条分支本身。
func TestResultOf(t *testing.T) {
	cases := []struct {
		name        string
		err         error
		wantCode    int
		wantMessage string
	}{
		{name: "成功", wantCode: gcode.CodeOK.Code(), wantMessage: messageOK},
		{
			name:        "v 校验 51 映射 422",
			err:         gerror.NewCode(gcode.CodeValidationFailed, "name is required"),
			wantCode:    errcode.CodeFieldInvalid.Code(),
			wantMessage: "name is required",
		},
		{
			name:        "参数非法 53 映射 422",
			err:         gerror.NewCode(gcode.CodeInvalidParameter, "id must be positive"),
			wantCode:    errcode.CodeFieldInvalid.Code(),
			wantMessage: "id must be positive",
		},
		{
			name:        "参数缺失 54 映射 422",
			err:         gerror.NewCode(gcode.CodeMissingParameter, "id is required"),
			wantCode:    errcode.CodeFieldInvalid.Code(),
			wantMessage: "id is required",
		},
		{
			name:        "未授权 61 映射 401",
			err:         gerror.NewCode(gcode.CodeNotAuthorized, "未登录"),
			wantCode:    errcode.CodeUnauthorized.Code(),
			wantMessage: "未登录",
		},
		{
			name:        "未命中 65 映射 404",
			err:         gerror.NewCode(gcode.CodeNotFound, "报销单不存在"),
			wantCode:    errcode.CodeResourceNotFound.Code(),
			wantMessage: "报销单不存在",
		},
		{
			name:        "六位业务码原样透传",
			err:         gerror.NewCode(gcode.New(602010, "提交校验不通过", nil), "部门未配置经理"),
			wantCode:    602010,
			wantMessage: "部门未配置经理",
		},
		{
			name:        "裸 error 兜底 -1",
			err:         gerror.New("pq: select * from secret"),
			wantCode:    gcode.CodeNil.Code(),
			wantMessage: errcode.MessageSystemError,
		},
		{
			name:        "panic 兜底 -1",
			err:         gerror.NewCode(gcode.CodeInternalPanic),
			wantCode:    gcode.CodeNil.Code(),
			wantMessage: errcode.MessageSystemError,
		},
		{
			name:        "库错误脱敏",
			err:         gerror.NewCode(gcode.CodeDbOperationError, "pq: select * from secret"),
			wantCode:    gcode.CodeDbOperationError.Code(),
			wantMessage: messageInternal,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotCode, gotMessage := resultOf(context.Background(), tc.err)
			if gotCode != tc.wantCode {
				t.Fatalf("code = %d, want %d", gotCode, tc.wantCode)
			}
			if gotMessage != tc.wantMessage {
				t.Fatalf("message = %q, want %q", gotMessage, tc.wantMessage)
			}
		})
	}
}
