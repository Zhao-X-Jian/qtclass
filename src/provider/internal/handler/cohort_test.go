package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtclass-provider/internal/content"
	"github.com/quanttide/qtclass-provider/internal/learn"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

// stubLearning 是学习云假实现：记录 UpdateClass 收到的补丁，并按输入模拟 404 / 400 / 409。
type stubLearning struct {
	gotID    string
	gotAuth  string
	gotPatch learn.ClassPatch
}

func (s *stubLearning) ListClasses(context.Context) ([]learn.Class, error) { return nil, nil }

func (s *stubLearning) UpdateClass(_ context.Context, id string, patch learn.ClassPatch, auth string) (learn.Class, error) {
	s.gotID, s.gotPatch, s.gotAuth = id, patch, auth
	switch {
	case id == "no-such":
		return learn.Class{}, &learn.APIError{StatusCode: http.StatusNotFound, Code: "class not found"}
	case patch.Status != nil && *patch.Status == "paused":
		return learn.Class{}, &learn.APIError{StatusCode: http.StatusBadRequest, Code: "invalid status"}
	case patch.Status != nil && *patch.Status == "closed":
		return learn.Class{}, &learn.APIError{StatusCode: http.StatusConflict, Code: "invalid status transition", ClassStatus: "recruiting"}
	}
	row := learn.Class{
		ID: "demo-a", Course: "c1", Name: "首期", Status: "recruiting", Quota: "免费 3 名",
		Start:  "旧日期",
		Signup: &learn.Signup{Label: "示例入口", Href: "https://example.com/entry"},
	}
	if patch.Status != nil {
		row.Status = *patch.Status
	}
	if patch.Quota != nil {
		row.Quota = *patch.Quota
	}
	if patch.Start != nil {
		row.Start = *patch.Start
	}
	return row, nil
}

func newCohortServer(t *testing.T) (http.Handler, *stubLearning) {
	t.Helper()
	authMux := http.NewServeMux()
	authMux.HandleFunc("GET /userinfo", func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch token {
		case testAdminToken:
			_, _ = w.Write([]byte(`{"sub":"sub-admin","username":"admin","role":"admin"}`))
		case testUserToken:
			_, _ = w.Write([]byte(`{"sub":"sub-user","username":"user"}`))
		default:
			w.WriteHeader(http.StatusUnauthorized)
		}
	})
	up := httptest.NewServer(authMux)
	t.Cleanup(up.Close)

	learning := &stubLearning{}
	h := NewCohortHandler(identity.New(up.URL), content.NewDirSource(t.TempDir(), learning))
	mux := http.NewServeMux()
	mux.Handle("PUT /admin/cohorts/{id}", testMiddleware(http.HandlerFunc(h.Update)))
	return mux, learning
}

func doCohortPut(t *testing.T, h http.Handler, path, authorization, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, path, strings.NewReader(body))
	if authorization != "" {
		req.Header.Set("Authorization", testAuthorization(authorization))
	}
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestCohortUpdateRequiresAdmin(t *testing.T) {
	h, _ := newCohortServer(t)

	if rec := doCohortPut(t, h, "/admin/cohorts/demo-a", "", `{"quota":"x"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if rec := doCohortPut(t, h, "/admin/cohorts/demo-a", "Bearer user-token", `{"quota":"x"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

// 写回落学习云 Class：只发请求里出现的字段，响应即学习云班级实体（展示投影随 Class 返回）。
func TestCohortUpdateDelegatesToLearning(t *testing.T) {
	h, learning := newCohortServer(t)

	rec := doCohortPut(t, h, "/admin/cohorts/demo-a", "Bearer admin-token",
		`{"status":"running","quota":"免费 5 名","start":""}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if learning.gotID != "demo-a" || learning.gotAuth != "Bearer "+testAdminToken {
		t.Fatalf("学习云收到 id=%q auth=%q", learning.gotID, learning.gotAuth)
	}
	if learning.gotPatch.Status == nil || *learning.gotPatch.Status != "running" ||
		learning.gotPatch.Quota == nil || *learning.gotPatch.Quota != "免费 5 名" ||
		learning.gotPatch.Start == nil || *learning.gotPatch.Start != "" {
		t.Fatalf("学习云收到补丁 = %+v", learning.gotPatch)
	}

	var row map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &row); err != nil {
		t.Fatal(err)
	}
	if row["status"] != "running" || row["quota"] != "免费 5 名" {
		t.Fatalf("row = %+v", row)
	}
	if _, ok := row["start"]; ok {
		t.Fatalf("空串应清空 start: %+v", row)
	}
	if row["signup"] == nil {
		t.Fatalf("学习云返回的展示投影应透传: %+v", row)
	}
}

func TestCohortUpdateErrors(t *testing.T) {
	h, _ := newCohortServer(t)

	cases := []struct {
		name   string
		path   string
		body   string
		status int
		want   string
	}{
		{"未知字段", "/admin/cohorts/demo-a", `{"unknown":"x"}`, http.StatusBadRequest, "invalid body"},
		{"非法状态", "/admin/cohorts/demo-a", `{"status":"paused"}`, http.StatusBadRequest, "invalid status"},
		{"回退", "/admin/cohorts/demo-a", `{"status":"closed"}`, http.StatusConflict, "invalid status transition"},
		{"不存在", "/admin/cohorts/no-such", `{"quota":"x"}`, http.StatusNotFound, "cohort not found"},
		{"空课程键", "/admin/cohorts/demo-a", `{"course":""}`, http.StatusBadRequest, "invalid body"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := doCohortPut(t, h, tc.path, "Bearer admin-token", tc.body)
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d, body = %s", rec.Code, tc.status, rec.Body.String())
			}
			body, _ := io.ReadAll(rec.Body)
			if !strings.Contains(string(body), tc.want) {
				t.Fatalf("body = %s, want %q", body, tc.want)
			}
		})
	}
}

// 令牌 claims 带 roles 时直接据此判管理员，不再回查 /userinfo（身份云不可达也能过）。
func TestCohortUpdateAdminFromTokenRoles(t *testing.T) {
	learning := &stubLearning{}
	h := NewCohortHandler(identity.New("http://127.0.0.1:1"), content.NewDirSource(t.TempDir(), learning))
	mux := http.NewServeMux()
	mux.Handle("PUT /admin/cohorts/{id}", testMiddleware(http.HandlerFunc(h.Update)))
	token := signTestToken(t, map[string]any{"sub": "sub-admin", "roles": []string{"admin"}})
	rec := doCohortPut(t, mux, "/admin/cohorts/demo-a", "Bearer "+token, `{"quota":"x"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}
