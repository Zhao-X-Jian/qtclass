package handler

import (
	"net/http"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

// MeHandler GET /me：返回当前登录人的账号信息。
// 令牌有效性由鉴权中间件本地验签；账号资料仍以身份云 /userinfo 为准。
type MeHandler struct {
	Auth *identity.Client
}

func NewMeHandler(authClient *identity.Client) *MeHandler { return &MeHandler{Auth: authClient} }

func (h *MeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	user, err := h.Auth.UserInfo(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		writeAuthError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, user)
}

// writeAuthError 是本服务对外的失败口径：状态码、错误码与挑战头都归 toolkit，
// 响应体保持本服务的一层形状 {"error":"<code>"}。
func writeAuthError(w http.ResponseWriter, err error) {
	status, code, _ := identity.HTTPError(err)
	if challenge := identity.WWWAuthenticate(err); challenge != "" {
		w.Header().Set("WWW-Authenticate", challenge)
	}
	httpx.WriteJSON(w, status, map[string]string{"error": code})
}

// isAdmin 管理员判定只看身份云给的角色，本服务不维护管理员名单。
func isAdmin(user identity.User) bool { return user.Role == "admin" }
