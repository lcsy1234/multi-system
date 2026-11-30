package middleware_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	"multi-system/yq-tablehandle-system/backend/utility/middleware"
)

type envelope struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	RequestId string `json:"requestId"`
}

// TestResponseEnvelope exercises the middleware chain the API uses. GoFrame
// catches handler panics itself and writes a raw 500 body; HandlerResponse has
// to replace that body with the envelope.
func TestResponseEnvelope(t *testing.T) {
	s := g.Server("middleware-response-test")
	s.SetPort(0)
	s.Use(middleware.RequestID, middleware.HandlerResponse)

	s.BindHandler("GET:/panic", func(r *ghttp.Request) {
		panic("boom")
	})
	s.BindHandler("GET:/internal", func(r *ghttp.Request) {
		r.SetError(gerror.New("pq: select * from secret_table"))
	})
	s.BindHandler("GET:/validation", func(r *ghttp.Request) {
		r.SetError(gerror.NewCode(gcode.CodeValidationFailed, "name is required"))
	})
	// 字段级 gcode（53/54）与 51 一样对外映射成 422，文案原样透出。
	s.BindHandler("GET:/invalid-param", func(r *ghttp.Request) {
		r.SetError(gerror.NewCode(gcode.CodeInvalidParameter, "id must be positive"))
	})
	s.BindHandler("GET:/missing-param", func(r *ghttp.Request) {
		r.SetError(gerror.NewCode(gcode.CodeMissingParameter, "id is required"))
	})
	// 六位业务码：文案是写给调用方的，必须原样透出。
	s.BindHandler("GET:/business", func(r *ghttp.Request) {
		r.SetError(gerror.NewCode(gcode.New(602010, "提交校验不通过", nil), "部门未配置经理，无法提交报销单"))
	})
	// 内置码 401/422：同为调用方错误，文案原样透出。
	s.BindHandler("GET:/field-invalid", func(r *ghttp.Request) {
		r.SetError(gerror.NewCode(gcode.New(422, "字段验证失败", nil), "name is required"))
	})
	s.BindHandler("GET:/unauthorized", func(r *ghttp.Request) {
		r.SetError(gerror.NewCode(gcode.New(401, "权限不足", nil), "权限不足!"))
	})
	// gcode 的 61（未授权）同样映射成 401，文案原样透出。
	s.BindHandler("GET:/not-authorized", func(r *ghttp.Request) {
		r.SetError(gerror.NewCode(gcode.CodeNotAuthorized, "未登录"))
	})
	// gcode 的 65（不存在）映射成 404，文案原样透出。
	s.BindHandler("GET:/not-found", func(r *ghttp.Request) {
		r.SetError(gerror.NewCode(gcode.CodeNotFound, "报销单不存在"))
	})

	if err := s.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	defer s.Shutdown()

	cases := []struct {
		path    string
		code    int
		message string
	}{
		{"/panic", gcode.CodeNil.Code(), "系统错误，请稍后重试！"},
		{"/internal", gcode.CodeNil.Code(), "系统错误，请稍后重试！"},
		{"/validation", 422, "name is required"},
		{"/invalid-param", 422, "id must be positive"},
		{"/missing-param", 422, "id is required"},
		{"/business", 602010, "部门未配置经理，无法提交报销单"},
		{"/field-invalid", 422, "name is required"},
		{"/unauthorized", 401, "权限不足!"},
		{"/not-authorized", 401, "未登录"},
		{"/not-found", 404, "报销单不存在"},
	}

	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			url := fmt.Sprintf("http://127.0.0.1:%d%s", s.GetListenedPort(), tc.path)
			resp, err := http.Get(url)
			if err != nil {
				t.Fatalf("GET %s: %v", url, err)
			}
			defer resp.Body.Close()

			var body envelope
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Code != tc.code {
				t.Fatalf("code = %d, want %d (%s)", body.Code, tc.code, body.Message)
			}
			if body.Message != tc.message {
				t.Fatalf("message = %q, want %q", body.Message, tc.message)
			}
			if body.RequestId == "" {
				t.Fatal("requestId is empty")
			}
			if got := resp.Header.Get("X-Request-Id"); got != body.RequestId {
				t.Fatalf("X-Request-Id = %q, body requestId = %q", got, body.RequestId)
			}
		})
	}
}
