// Package auth 提供本服务统一的鉴权中间件。
//
// 令牌有效性在本服务本地验签（RS256，公钥来自身份云 JWKS 或静态公钥），
// 验签通过后把主体（sub）与 claims 注入请求上下文，不再逐次回查 /userinfo。
// 账号资料与平台角色（role）仍以身份云 /userinfo 为准，由需要它们的地方按需读取。
package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/tokenverify"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

type contextKey string

const principalKey contextKey = "qtclass.auth.principal"

// Principal 是验签通过后的认证主体。
type Principal struct {
	Subject     string
	Roles       []string
	Permissions []string
	Claims      *tokenverify.Claims
}

// HasRole 判断主体是否带某个角色（取自令牌 claims 的 roles）。
func (p Principal) HasRole(role string) bool {
	for _, r := range p.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// Verifier 是令牌验签器的最小接口（*tokenverify.Verifier 满足）。
type Verifier interface {
	Verify(ctx context.Context, raw string) (*tokenverify.Claims, error)
}

// Config 是验签公钥来源：静态公钥优先，否则从 JWKS 端点拉取。
type Config struct {
	PublicKey string // PEM 或 base64(PEM) 单行（QTCLASS_AUTH_PUBLIC_KEY）
	JWKSURL   string // 身份云 JWKS 端点（QTCLASS_AUTH_JWKS_URL）
}

// NewVerifier 构建 RS256 验签器。两种公钥来源至少配一个；静态公钥配了就不再拉 JWKS。
func NewVerifier(cfg Config) (*tokenverify.Verifier, error) {
	publicKey := strings.TrimSpace(cfg.PublicKey)
	jwksURL := strings.TrimSpace(cfg.JWKSURL)
	if publicKey != "" {
		jwksURL = ""
	}
	if publicKey == "" && jwksURL == "" {
		return nil, errors.New("auth: no public key source (set QTCLASS_AUTH_PUBLIC_KEY or QTCLASS_AUTH_JWKS_URL)")
	}
	return tokenverify.New(tokenverify.Config{
		StaticPublicPEM:         publicKey,
		JWKSURL:                 jwksURL,
		JWKSRefreshOnUnknownKey: true,
		JWKSStaleOnError:        true,
	})
}

// Middleware 校验 Bearer 访问令牌并注入 Principal。
// 失败口径：缺凭据 / 无效 401 authorization_required，已过期 401 token_expired；
// 本地验签不产生 502（不再回查身份云），已撤销的 access token 本地无法识别。
func Middleware(verifier Verifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := identity.Bearer(r.Header.Get("Authorization"))
			if !ok {
				writeError(w, "authorization_required", identity.ChallengeNoCredentials)
				return
			}
			if verifier == nil {
				writeError(w, "authorization_required", identity.ChallengeInvalidToken)
				return
			}
			claims, err := verifier.Verify(r.Context(), token)
			if err != nil {
				if errors.Is(err, tokenverify.ErrExpiredToken) {
					writeError(w, "token_expired", identity.ChallengeExpired)
					return
				}
				writeError(w, "authorization_required", identity.ChallengeInvalidToken)
				return
			}
			p := Principal{
				Subject:     claims.Subject,
				Roles:       append([]string(nil), claims.Roles...),
				Permissions: append([]string(nil), claims.Permissions...),
				Claims:      claims,
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), principalKey, p)))
		})
	}
}

// FromContext 读取请求上下文中的认证主体。
func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey).(Principal)
	return p, ok
}

func writeError(w http.ResponseWriter, code, challenge string) {
	if challenge != "" {
		w.Header().Set("WWW-Authenticate", challenge)
	}
	httpx.WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": code})
}
