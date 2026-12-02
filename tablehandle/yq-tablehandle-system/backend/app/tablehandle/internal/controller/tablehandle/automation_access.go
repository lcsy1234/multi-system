package tablehandle

import (
	"crypto/sha256"
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/google/uuid"
)

const automationSessionCookie = "tablehandle_automation"
const automationSessionLifetime = 8 * time.Hour

type automationPrincipal struct {
	Name      string   `json:"name"`
	Manage    bool     `json:"manage"`
	Factories []string `json:"factories"`
}

type automationSession struct {
	principal automationPrincipal
	expires   time.Time
}

type automationAccess struct {
	tokens   map[[32]byte]automationPrincipal
	mutex    sync.Mutex
	sessions map[string]automationSession
	secure   bool
}

func loadAutomationAccess() *automationAccess {
	access := &automationAccess{tokens: map[[32]byte]automationPrincipal{}, sessions: map[string]automationSession{}, secure: os.Getenv("TABLEHANDLE_AUTOMATION_SECURE_COOKIE") == "1"}
	var configured []struct {
		automationPrincipal
		Token string `json:"token"`
	}
	raw := os.Getenv("TABLEHANDLE_AUTOMATION_ACCESS")
	if raw == "" {
		return access
	}
	if err := json.Unmarshal([]byte(raw), &configured); err != nil {
		glog.Warning(nil, "自动巡检访问配置无效")
		return access
	}
	for _, item := range configured {
		if len(item.Token) < 32 || strings.TrimSpace(item.Name) == "" || len(item.Factories) == 0 || len(item.Factories) > 500 || slices.Contains(item.Factories, "") {
			glog.Warning(nil, "忽略缺少工厂授权或访问密钥的巡检身份")
			continue
		}
		access.tokens[sha256.Sum256([]byte(item.Token))] = item.automationPrincipal
	}
	return access
}

func (access *automationAccess) signIn(req *ghttp.Request) {
	req.Response.Header().Set("Cache-Control", "no-store")
	token, err := readAutomationToken(req)
	if err != nil {
		writeJSON(req, 400, map[string]string{"error": "访问密钥请求无效"})
		return
	}
	principal, ok := access.tokens[sha256.Sum256([]byte(token))]
	if !ok {
		writeJSON(req, 401, map[string]string{"error": "访问密钥无效或服务端尚未配置权限"})
		return
	}
	cookie, err := access.issueSession(principal, req.TLS != nil)
	if err != nil {
		writeJSON(req, 500, map[string]string{"error": "无法创建会话"})
		return
	}
	http.SetCookie(req.Response.RawWriter(), cookie)
	writeJSON(req, 200, principal)
}

func readAutomationToken(req *ghttp.Request) (string, error) {
	var input struct{ Token string }
	body := http.MaxBytesReader(req.Response.RawWriter(), req.Body, 4096)
	err := json.NewDecoder(body).Decode(&input)
	return input.Token, err
}

func (access *automationAccess) issueSession(principal automationPrincipal, tls bool) (*http.Cookie, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	expires := now.Add(automationSessionLifetime)
	access.mutex.Lock()
	for token, session := range access.sessions {
		if !session.expires.After(now) {
			delete(access.sessions, token)
		}
	}
	access.sessions[id.String()] = automationSession{principal, expires}
	access.mutex.Unlock()
	return &http.Cookie{
		Name: automationSessionCookie, Value: id.String(), Path: "/api/automation",
		Expires: expires, HttpOnly: true, Secure: access.secure || tls, SameSite: http.SameSiteStrictMode,
	}, nil
}

func (access *automationAccess) principal(req *ghttp.Request) (automationPrincipal, bool) {
	cookie, err := req.Request.Cookie(automationSessionCookie)
	if err != nil {
		return automationPrincipal{}, false
	}
	access.mutex.Lock()
	defer access.mutex.Unlock()
	session, ok := access.sessions[cookie.Value]
	return session.principal, ok && session.expires.After(time.Now())
}

func (principal automationPrincipal) covers(factories []string) bool {
	if len(factories) == 0 {
		return false
	}
	for _, factory := range factories {
		if !slices.Contains(principal.Factories, factory) {
			return false
		}
	}
	return true
}
