package auth_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtclass-provider/internal/auth"
	"github.com/quanttide/qtclass-provider/internal/auth/authtest"
)

func newMiddleware(t *testing.T) func(http.Handler) http.Handler {
	t.Helper()
	key, err := authtest.Generate()
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	mw, err := key.Middleware()
	if err != nil {
		t.Fatalf("middleware: %v", err)
	}
	return mw
}

func signToken(t *testing.T, key *authtest.Key, claims map[string]any) string {
	t.Helper()
	token, err := key.Sign(claims)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return token
}

func TestMiddlewareRejectsMissingAndInvalidTokens(t *testing.T) {
	key, err := authtest.Generate()
	if err != nil {
		t.Fatal(err)
	}
	other, err := authtest.Generate()
	if err != nil {
		t.Fatal(err)
	}
	mw, err := key.Middleware()
	if err != nil {
		t.Fatal(err)
	}
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	cases := []struct {
		name      string
		header    string
		challenge string
	}{
		{"缺凭据", "", "Bearer"},
		{"非 Bearer 方案", "Basic abc", "Bearer"},
		{"畸形令牌", "Bearer not-a-jwt", `Bearer error="invalid_token", error_description="The access token is invalid"`},
		{"签名不匹配", "Bearer " + signToken(t, other, map[string]any{"sub": "sub-1"}), `Bearer error="invalid_token", error_description="The access token is invalid"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/x", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401; body = %s", rec.Code, rec.Body.String())
			}
			if got := rec.Header().Get("WWW-Authenticate"); got != tc.challenge {
				t.Fatalf("challenge = %q, want %q", got, tc.challenge)
			}
			if !strings.Contains(rec.Body.String(), `"authorization_required"`) {
				t.Fatalf("body = %s", rec.Body.String())
			}
		})
	}
}

func TestMiddlewareRejectsExpiredToken(t *testing.T) {
	key, err := authtest.Generate()
	if err != nil {
		t.Fatal(err)
	}
	mw, err := key.Middleware()
	if err != nil {
		t.Fatal(err)
	}
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	token := signToken(t, key, map[string]any{
		"sub": "sub-1",
		"exp": time.Now().Add(-time.Minute).Unix(),
	})
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401; body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"token_expired"`) {
		t.Fatalf("body = %s", rec.Body.String())
	}
	if got := rec.Header().Get("WWW-Authenticate"); !strings.Contains(got, "expired") {
		t.Fatalf("challenge = %q", got)
	}
}

func TestMiddlewareInjectsPrincipal(t *testing.T) {
	key, err := authtest.Generate()
	if err != nil {
		t.Fatal(err)
	}
	mw, err := key.Middleware()
	if err != nil {
		t.Fatal(err)
	}
	var got auth.Principal
	var ok bool
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok = auth.FromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	token := signToken(t, key, map[string]any{
		"sub":         "sub-1",
		"roles":       []string{"admin"},
		"permissions": []string{"admin:write"},
	})
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !ok || got.Subject != "sub-1" || !got.HasRole("admin") || len(got.Permissions) != 1 {
		t.Fatalf("principal = %+v, ok = %v", got, ok)
	}
	if got.Claims == nil || got.Claims.Subject != "sub-1" {
		t.Fatalf("claims = %+v", got.Claims)
	}
}

func TestFromContextWithoutPrincipal(t *testing.T) {
	if _, ok := auth.FromContext(httptest.NewRequest(http.MethodGet, "/x", nil).Context()); ok {
		t.Fatal("expected no principal")
	}
}

func TestMiddlewareVerifiesWithJWKS(t *testing.T) {
	key, err := authtest.Generate()
	if err != nil {
		t.Fatal(err)
	}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(key.JWKS()))
	}))
	defer jwks.Close()

	verifier, err := auth.NewVerifier(auth.Config{JWKSURL: jwks.URL})
	if err != nil {
		t.Fatalf("verifier: %v", err)
	}
	var got auth.Principal
	var ok bool
	handler := auth.Middleware(verifier)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, ok = auth.FromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	token := signToken(t, key, map[string]any{"sub": "sub-jwks"})
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !ok || got.Subject != "sub-jwks" {
		t.Fatalf("principal = %+v, ok = %v", got, ok)
	}
}

func TestNewVerifierRequiresKeySource(t *testing.T) {
	if _, err := auth.NewVerifier(auth.Config{}); err == nil {
		t.Fatal("expected error when no public key source")
	}
}

func TestMiddlewareWritesFlatErrorBody(t *testing.T) {
	mw := newMiddleware(t)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"] != "authorization_required" {
		t.Fatalf("body = %+v", body)
	}
}
