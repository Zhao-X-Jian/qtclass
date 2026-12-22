package handler

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/quanttide/qtclass-provider/internal/auth/authtest"
)

var (
	testKey        *authtest.Key
	testUserToken  string
	testAdminToken string
	testMiddleware func(http.Handler) http.Handler
)

func TestMain(m *testing.M) {
	key, err := authtest.Generate()
	if err != nil {
		panic(err)
	}
	testKey = key
	testUserToken, err = key.Sign(map[string]any{"sub": "sub-user"})
	if err != nil {
		panic(err)
	}
	testAdminToken, err = key.Sign(map[string]any{"sub": "sub-admin"})
	if err != nil {
		panic(err)
	}
	testMiddleware, err = key.Middleware()
	if err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

// signTestToken 用测试密钥签发令牌（角色等自定义 claims 用）。
func signTestToken(t *testing.T, claims map[string]any) string {
	t.Helper()
	token, err := testKey.Sign(claims)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

// testAuthorization 把测试里写的短名（user-token / admin-token）换成真实签名的 Bearer 头。
func testAuthorization(name string) string {
	switch strings.TrimSpace(name) {
	case "":
		return ""
	case "Bearer user-token":
		return "Bearer " + testUserToken
	case "Bearer admin-token":
		return "Bearer " + testAdminToken
	default:
		return name
	}
}
