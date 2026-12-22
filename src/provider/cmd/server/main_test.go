package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/quanttide/qtclass-provider/internal/auth/authtest"
	"github.com/quanttide/qtclass-provider/internal/config"
)

// startMockUpstream 起一个身份云 + 学习云 mock：/userinfo 透传 Authorization 判定，
// 与生产部署形态（api.quanttide.com/qtcloud-auth）一致；/qtcloud-learn/classes
// 回放合成夹具（学习云班级导出）。
func startMockUpstream(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /qtcloud-auth/userinfo", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		_, _ = w.Write([]byte(`{"sub":"sub-1","username":"zhangsan","nickname":"张三"}`))
	})
	classesPath := filepath.Join("..", "..", "..", "..", "tests", "fixtures", "sample-content", "learn", "classes.json")
	mux.HandleFunc("GET /qtcloud-learn/classes", func(w http.ResponseWriter, _ *http.Request) {
		raw, err := os.ReadFile(classesPath)
		if err != nil {
			http.Error(w, "classes fixture missing", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

// newTestServer 起服务并返回可用的 Bearer 令牌（测试密钥本地签发，公钥配进服务）。
func newTestServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	up := startMockUpstream(t)
	key, err := authtest.Generate()
	if err != nil {
		t.Fatalf("generate auth key: %v", err)
	}
	token, err := key.Sign(map[string]any{"sub": "sub-1", "username": "zhangsan"})
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	cfg := &config.Config{
		Addr:       ":0",
		APIBaseURL: up.URL,
		// 内容走合成夹具目录（不引用线上内容快照）
		ContentDir:    filepath.Join("..", "..", "..", "..", "tests", "fixtures", "sample-content"),
		AuthPublicKey: key.PublicPEM,
	}
	app, err := buildRouter(cfg)
	if err != nil {
		t.Fatalf("buildRouter: %v", err)
	}
	srv := httptest.NewServer(app.Handler())
	t.Cleanup(srv.Close)
	return srv, token
}

func TestCourses(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, err := http.Get(srv.URL + "/courses")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), `"sample-studio-course"`) {
		t.Fatalf("courses body missing course id: %.200s", body)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("content-type = %s", ct)
	}
}

func TestCohorts(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, err := http.Get(srv.URL + "/cohorts")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	body, _ := io.ReadAll(resp.Body)
	for _, id := range []string{"demo-programming-1", "demo-intern-1"} {
		if !strings.Contains(string(body), `"`+id+`"`) {
			t.Fatalf("cohorts body missing %s", id)
		}
	}
}

func TestTasksOffline(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, err := http.Get(srv.URL + "/tasks")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
}

func TestUpdateCohortRejectsNonAdmin(t *testing.T) {
	srv, token := newTestServer(t)
	req, err := http.NewRequest(http.MethodPut, srv.URL+"/admin/cohorts/demo-programming-1", strings.NewReader(`{"quota":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
}

func TestContent(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, err := http.Get(srv.URL + "/content")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Version  int               `json:"version"`
		Courses  []json.RawMessage `json:"courses"`
		Cohorts  []json.RawMessage `json:"cohorts"`
		Examples []json.RawMessage `json:"examples"`
		Lessons  []json.RawMessage `json:"lessons"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("payload is not valid JSON: %v", err)
	}
	if payload.Version != 3 {
		t.Fatalf("version = %d", payload.Version)
	}
	// 四类集合一次给全，缺一类页面就少一块
	for name, n := range map[string]int{
		"courses": len(payload.Courses), "cohorts": len(payload.Cohorts),
		"examples": len(payload.Examples), "lessons": len(payload.Lessons),
	} {
		if n == 0 {
			t.Fatalf("content.%s is empty", name)
		}
	}
	// 众包任务面已下线：/content 不再下发 tasks / taskProgress
	for _, gone := range []string{`"tasks":`, `"taskProgress":`} {
		if strings.Contains(string(body), gone) {
			t.Fatalf("content 载荷不应再含 %s", gone)
		}
	}
	// 课堂货架：只有 online 课程 + published 课时下发（draft 不出现）
	if len(payload.Lessons) != 15 {
		t.Fatalf("lessons = %d, want 15", len(payload.Lessons))
	}
	if strings.Contains(string(body), "office-99-draft") {
		t.Fatal("draft 课时不应下发到课堂载荷")
	}
	if strings.Contains(string(body), "demo-hidden") {
		t.Fatal("online=false 课程不应下发到课堂载荷")
	}
	if !strings.Contains(string(body), `"sourceLessonId":"create-01-one"`) ||
		!strings.Contains(string(body), `"scenes":[`) ||
		!strings.Contains(string(body), `"criteria":[`) {
		t.Fatal("课时载荷缺课程云内容（content / scenes / criteria）")
	}
}

func TestMeRequiresAuthorization(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, err := http.Get(srv.URL + "/me")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}
}

func TestMeProxiesUserinfo(t *testing.T) {
	srv, token := newTestServer(t)
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), `"zhangsan"`) {
		t.Fatalf("me body = %.200s", body)
	}
}

func TestCORS(t *testing.T) {
	srv, _ := newTestServer(t)
	req, err := http.NewRequest(http.MethodOptions, srv.URL+"/content", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", "https://demo.example.com")
	req.Header.Set("Access-Control-Request-Method", "GET")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("preflight status = %d", resp.StatusCode)
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://demo.example.com" {
		t.Fatalf("allow-origin = %q", got)
	}

	get, err := http.Get(srv.URL + "/content")
	if err != nil {
		t.Fatal(err)
	}
	defer get.Body.Close() //nolint:errcheck
	if get.StatusCode != http.StatusOK {
		t.Fatalf("content status = %d", get.StatusCode)
	}
}

func TestPayUnavailableWhenNotConfigured(t *testing.T) {
	srv, token := newTestServer(t)
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/wallet", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", resp.StatusCode)
	}
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), `"pay unavailable"`) {
		t.Fatalf("body = %s", body)
	}
}

func TestHealthz(t *testing.T) {
	srv, _ := newTestServer(t)
	resp, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}
