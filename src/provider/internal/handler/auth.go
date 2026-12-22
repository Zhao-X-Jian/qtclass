package handler

import (
	"net/http"

	"github.com/quanttide/qtclass-provider/internal/auth"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

// principal 取出鉴权中间件注入的认证主体；缺失（未挂中间件）回 401。
func principal(w http.ResponseWriter, r *http.Request) (auth.Principal, bool) {
	p, ok := auth.FromContext(r.Context())
	if !ok {
		httpx.WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "authorization_required"})
		return auth.Principal{}, false
	}
	return p, true
}

// requireAdmin 判定当前登录人是否为管理员。
// 身份云 access token 目前只签 sub / aud / exp（无角色 claim）：先看令牌 claims 的 roles，
// 没有时回查身份云 /userinfo 取 role——角色事实源仍是身份云，本服务不维护管理员名单。
func requireAdmin(w http.ResponseWriter, r *http.Request, authClient *identity.Client) bool {
	p, ok := principal(w, r)
	if !ok {
		return false
	}
	if p.HasRole("admin") {
		return true
	}
	if authClient != nil {
		user, err := authClient.UserInfo(r.Context(), r.Header.Get("Authorization"))
		if err != nil {
			writeAuthError(w, err)
			return false
		}
		if isAdmin(user) {
			return true
		}
	}
	httpx.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "admin required"})
	return false
}
