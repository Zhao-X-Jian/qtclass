package content

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func canonicalCrowdTaskJSON(slug, title string) string {
	return `{
		"slug": "` + slug + `",
		"title": "` + title + `",
		"description": "摘要",
		"status": "published",
		"tags": {"requirement": "precise", "acceptance": "closed"},
		"detail": {
			"business": "量潮课堂",
			"category": "测评",
			"status": "待认领",
			"background": "任务背景",
			"content": ["第一步"],
			"inputs": ["输入"],
			"deliverable": "交付物",
			"acceptance": ["验收一"],
			"notes": ["备注"]
		}
	}`
}

func TestHTTPCrowd_PublishedTasksCanonicalShape(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("status") != "published" {
			t.Fatalf("status query = %q, want published", r.URL.Query().Get("status"))
		}
		_, _ = w.Write([]byte(`[` + canonicalCrowdTaskJSON("qtdata-lite", "测评量潮数据 Lite") + `]`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	crowd := NewHTTPCrowd(srv.URL)
	rows, err := crowd.PublishedTasks(context.Background())
	if err != nil {
		t.Fatalf("PublishedTasks: %v", err)
	}
	if len(rows) != 1 || rows[0].Slug != "qtdata-lite" || rows[0].Title != "测评量潮数据 Lite" {
		t.Fatalf("rows = %+v", rows)
	}
	// 众包侧扩展字段（category）不进课堂载荷；detail 必须是 qtclass 任务书字段。
	detail := string(rows[0].Detail)
	for _, want := range []string{`"business":"量潮课堂"`, `"status":"待认领"`, `"acceptance":["验收一"]`} {
		if !strings.Contains(detail, want) {
			t.Fatalf("detail 缺 %s: %s", want, detail)
		}
	}
	if strings.Contains(detail, `"category"`) {
		t.Fatalf("detail 不应带 category: %s", detail)
	}
	if rows[0].Status != "" {
		t.Fatalf("众包生命周期不应变成学员进度: %q", rows[0].Status)
	}
}

func TestHTTPCrowd_DropsNonPublishedTasks(t *testing.T) {
	// qtcloud-crowd 忽略 ?status，照样回全量：客户端得自己按载荷 status 过滤
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[
			` + canonicalCrowdTaskJSON("live-task", "已上架任务") + `,
			{"slug":"pulled-task","title":"已下线任务","description":"摘要","status":"pending","detail":{"business":"量潮课堂","status":"待认领","background":"bg","content":[],"inputs":[],"deliverable":"d","acceptance":[],"notes":[]}}
		]`))
	}))
	defer srv.Close()

	rows, err := NewHTTPCrowd(srv.URL).PublishedTasks(context.Background())
	if err != nil {
		t.Fatalf("PublishedTasks: %v", err)
	}
	if len(rows) != 1 || rows[0].Slug != "live-task" {
		t.Fatalf("非 published 任务不应下发: %+v", rows)
	}
}

func TestHTTPCrowd_NonPublishedMalformedTaskIgnored(t *testing.T) {
	// 未上架任务的载荷不合约也不该拖垮货架：过滤发生在规范化之前
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[
			{"slug":"broken","title":"缺 detail 的已下线任务","status":"pending"},
			` + canonicalCrowdTaskJSON("live-task", "已上架任务") + `
		]`))
	}))
	defer srv.Close()

	rows, err := NewHTTPCrowd(srv.URL).PublishedTasks(context.Background())
	if err != nil {
		t.Fatalf("未上架任务不应导致报错: %v", err)
	}
	if len(rows) != 1 || rows[0].Slug != "live-task" {
		t.Fatalf("rows = %+v", rows)
	}
}

func TestHTTPCrowd_RejectsLegacyShape(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"id":"t3","title":"渠道推广任务","content":"旧字段","acceptance_criteria":"达标","status":"published"}]`))
	}))
	defer srv.Close()

	if _, err := NewHTTPCrowd(srv.URL).PublishedTasks(context.Background()); err == nil {
		t.Fatal("旧合同（id/content/acceptance_criteria）应报错")
	}
}

func TestHTTPCrowd_StaleFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[` + canonicalCrowdTaskJSON("t1", "任务一") + `]`))
	}))
	crowd := NewHTTPCrowd(srv.URL)
	if rows, err := crowd.PublishedTasks(context.Background()); err != nil || len(rows) != 1 {
		t.Fatalf("首次拉取 = (%d, %v)", len(rows), err)
	}
	srv.Close()
	crowd.cache.fetchedAt = time.Now().Add(-2 * cloudCacheTTL)
	if rows, err := crowd.PublishedTasks(context.Background()); err != nil || len(rows) != 1 {
		t.Fatalf("陈旧降级 = (%d, %v)", len(rows), err)
	}
	dead := NewHTTPCrowd("http://127.0.0.1:1")
	if _, err := dead.PublishedTasks(context.Background()); err == nil {
		t.Fatal("无缓存时上游不可用应报错")
	}
}

type fakeCrowd struct {
	rows []rawTask
	err  error
}

func (f fakeCrowd) PublishedTasks(context.Context) ([]rawTask, error) {
	return f.rows, f.err
}

func crowdRawTasks() []rawTask {
	return []rawTask{{
		Slug: "crowd-task", Title: "众包任务", Description: "众包摘要",
		Detail: []byte(`{"business":"量潮课堂","status":"待认领","background":"bg","content":["c"],"inputs":["i"],"deliverable":"d","acceptance":["a"],"notes":["n"]}`),
	}}
}

func TestHTTPCrowd_CachesFailure(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		http.Error(w, "down", http.StatusBadGateway)
	}))
	defer srv.Close()

	crowd := NewHTTPCrowd(srv.URL)
	if _, err := crowd.PublishedTasks(context.Background()); err == nil {
		t.Fatal("上游 502 应报错")
	}
	if _, err := crowd.PublishedTasks(context.Background()); err == nil {
		t.Fatal("冷却期内应继续报错")
	}
	if hits != 1 {
		t.Fatalf("冷却期内不应重复打上游，hits=%d", hits)
	}
}

func TestHTTPCrowd_RetriesOnceOnTransportError(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		if hits == 1 {
			// 第一次直接断连：客户端读到传输错误，模拟冷启动时 DNS/TLS 未热起来
			if hj, ok := w.(http.Hijacker); ok {
				conn, _, err := hj.Hijack()
				if err == nil {
					_ = conn.Close()
				}
				return
			}
		}
		_, _ = w.Write([]byte(`[` + canonicalCrowdTaskJSON("t1", "任务一") + `]`))
	}))
	defer srv.Close()

	crowd := NewHTTPCrowd(srv.URL)
	rows, err := crowd.PublishedTasks(context.Background())
	if err != nil || len(rows) != 1 {
		t.Fatalf("传输错误重试一次后应成功 = (%d, %v)", len(rows), err)
	}
	if hits != 2 {
		t.Fatalf("应重试一次，hits=%d", hits)
	}
}

func TestHTTPCrowd_RetriesAfterShortCooldown(t *testing.T) {
	hits := 0
	status := http.StatusBadGateway
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		if status != http.StatusOK {
			http.Error(w, "down", status)
			return
		}
		_, _ = w.Write([]byte(`[` + canonicalCrowdTaskJSON("t1", "任务一") + `]`))
	}))
	defer srv.Close()

	crowd := NewHTTPCrowd(srv.URL)
	if _, err := crowd.PublishedTasks(context.Background()); err == nil {
		t.Fatal("上游 502 应报错")
	}
	// 冷却过后应重新打上游：冷却远短于缓存 TTL，否则一次抖动会让内容整整一分钟不可用
	crowd.failedAt = time.Now().Add(-2 * upstreamFailureCooldown)
	status = http.StatusOK
	rows, err := crowd.PublishedTasks(context.Background())
	if err != nil || len(rows) != 1 {
		t.Fatalf("冷却过后应重试成功 = (%d, %v)", len(rows), err)
	}
	if hits != 2 {
		t.Fatalf("冷却过后应再打一次上游，hits=%d", hits)
	}
}

func TestAggregate_CrowdTasksPreferred(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir)
	src := NewAggregate(NewDirCloud(dir+"/cloud"), fakeCrowd{rows: crowdRawTasks()}, &fakeLearning{})

	body, err := src.Content()
	if err != nil {
		t.Fatalf("Content: %v", err)
	}
	if !strings.Contains(string(body), `"slug":"crowd-task"`) {
		t.Fatalf("应从众包源取任务: %.300s", body)
	}
	if strings.Contains(string(body), `"slug":"t1"`) {
		t.Fatalf("任务应只来自众包源: %.300s", body)
	}
	if !strings.Contains(string(body), `"taskProgress":[{"taskSlug":"crowd-task","status":"todo"}]`) {
		t.Fatalf("任务进度应默认 todo: %.300s", body)
	}

	tasks, err := src.Tasks()
	if err != nil {
		t.Fatalf("Tasks: %v", err)
	}
	if !strings.Contains(string(tasks), `"slug":"crowd-task"`) {
		t.Fatalf("Tasks 应从众包源取任务: %.300s", tasks)
	}
}

func TestAggregate_CrowdFailureReturnsError(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir)
	src := NewAggregate(
		NewDirCloud(dir+"/cloud"),
		fakeCrowd{err: context.DeadlineExceeded},
		&fakeLearning{},
	)
	if _, err := src.Content(); err == nil {
		t.Fatal("众包失败应报错")
	}
	if _, err := src.Tasks(); err == nil {
		t.Fatal("Tasks 在众包失败时应报错")
	}
}

func TestAggregate_MissingCrowdReturnsError(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir)
	src := NewAggregate(NewDirCloud(dir+"/cloud"), nil, &fakeLearning{})
	if _, err := src.Tasks(); err == nil {
		t.Fatal("未配置众包源应报错")
	}
}
