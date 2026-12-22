package content

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/quanttide/qtclass-provider/internal/learn"
)

// 夹具目录：合成测试数据（不含线上内容；字段形状照契约）。
func fixtureDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join("..", "..", "..", "..", "tests", "fixtures", "sample-content")
	if _, err := os.Stat(filepath.Join(dir, "cloud", "courses.json")); err != nil {
		t.Fatalf("合成夹具缺失 %s: %v", dir, err)
	}
	return dir
}

// fixtureLearning 用合成夹具里的学习云导出（learn/classes.json）作为班级读取面。
func fixtureLearning(t *testing.T) *fakeLearning {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixtureDir(t), "learn", "classes.json"))
	if err != nil {
		t.Fatalf("read learn/classes.json: %v", err)
	}
	var classes []learn.Class
	if err := json.Unmarshal(raw, &classes); err != nil {
		t.Fatalf("parse learn/classes.json: %v", err)
	}
	return &fakeLearning{classes: classes}
}

func TestDirSourceServesEndpoints(t *testing.T) {
	src := NewDirSource(fixtureDir(t), fixtureLearning(t))

	courses, err := src.Courses()
	if err != nil {
		t.Fatalf("Courses: %v", err)
	}
	if !strings.Contains(string(courses), `"sample-studio-course"`) {
		t.Fatalf("courses 缺课程 id: %.200s", courses)
	}

	cohorts, err := src.Cohorts()
	if err != nil {
		t.Fatalf("Cohorts: %v", err)
	}
	if !strings.Contains(string(cohorts), "demo-programming-1") {
		t.Fatalf("cohorts 缺班级: %.200s", cohorts)
	}
	if !strings.Contains(string(cohorts), `"note"`) || !strings.Contains(string(cohorts), `"sections"`) {
		t.Fatalf("cohorts 应带学习云下发的展示投影（note / sections）: %.200s", cohorts)
	}
	// 外部报名链接已下线：报名入口统一走学习云 enrollments
	if strings.Contains(string(cohorts), `"signup"`) {
		t.Fatalf("cohorts 不应再带 signup: %.200s", cohorts)
	}

	body, err := src.Content()
	if err != nil {
		t.Fatalf("Content: %v", err)
	}
	for _, want := range []string{
		`"version":3`, `"courses":`, `"cohorts":`, `"examples":`, `"lessons":`,
		`"sourceCourseId":"demo-create"`, `"sourceLessonId":"create-01-one"`,
		`"content":{"id":"create-01-one","courseId":"demo-create","title":"示例创意第一课","description":"示例创意第一课描述","status":"published","criteria":["create-01-one-c1"]}`,
		`"scenes":[{`, `"criteria":[{`,
		`"examples":[{"course":"demo-code","title":"示例游戏","action":"试玩游戏","url":"https://demo.example.com/game","note":"示例说明一，仅用于测试。"}`,
	} {
		if !strings.Contains(string(body), want) {
			t.Fatalf("content 载荷缺 %s", want)
		}
	}
	// 众包任务面已下线：载荷里不应再有 tasks / taskProgress
	for _, gone := range []string{`"tasks":`, `"taskProgress":`} {
		if strings.Contains(string(body), gone) {
			t.Fatalf("content 载荷不应再含 %s: %.400s", gone, body)
		}
	}
}

// writeFixture 写一组最小可用的课程云导出夹具。
func writeFixture(t *testing.T, dir string) {
	t.Helper()
	files := map[string]string{
		"cloud/courses.json":  `[{"id":"c1","title":"课程一","name":"c1","level":"通识","description":"简介","online":true,"icon":"📁","difficulty":"入门","modules":["示例模块一"]}]`,
		"cloud/lessons.json":  `[{"title":"课时一","id":"l1","courseId":"c1","content":"","status":"published","liteId":"l1","description":"课时描述","kicker":"第 1 课","steps":[{"num":1,"title":"第一步","do":"","blocks":[]}]}]`,
		"cloud/scenes.json":   `[{"id":"s1","lessonId":"l1","title":"场景一","slug":"s1","body":"场景正文","choices":[],"sortOrder":1}]`,
		"cloud/criteria.json": `[{"id":"c1","lessonId":"l1","title":"完成","description":"完成课时"}]`,
	}
	for rel, body := range files {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// 目录直读：改文件立刻生效——这是「内容不进二进制」的可测面。
func TestDirSourceReadsFresh(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir)
	src := NewDirSource(dir, &fakeLearning{})
	body, err := src.Content()
	if err != nil {
		t.Fatalf("Content: %v", err)
	}
	if !strings.Contains(string(body), `"l1"`) {
		t.Fatalf("内容缺课时: %.200s", body)
	}
	// 改课程云课时展示投影后不重启再读，就是新值
	path := filepath.Join(dir, "cloud", "lessons.json")
	fresh := `[{"title":"课时一","id":"l1","courseId":"c1","content":"","status":"published","liteId":"l1-new","description":"课时描述"}]`
	if err := os.WriteFile(path, []byte(fresh), 0o644); err != nil {
		t.Fatal(err)
	}
	body, err = src.Content()
	if err != nil {
		t.Fatalf("Content: %v", err)
	}
	if !strings.Contains(string(body), `"l1-new"`) {
		t.Fatalf("内容没有跟着文件走: %.200s", body)
	}
}

// 课程云文件缺失时整体报错，不给半份载荷。
func TestDirSourceMissingFileFails(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir)
	src := NewDirSource(dir, &fakeLearning{})
	if _, err := src.Courses(); err != nil {
		t.Fatalf("Courses: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "cloud", "lessons.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := src.Content(); err == nil {
		t.Fatal("Content 应该报错（缺课程云课时）")
	}
}

// 内容实体取自课程云：改课程云标题，输出跟着走（qtclass 不存副本）。
func TestAggregate_EntitiesFromCloud(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir)
	path := filepath.Join(dir, "cloud", "courses.json")
	newCloud := `[{"id":"c1","title":"云上标题","name":"c1","level":"通识","description":"简介","online":true}]`
	if err := os.WriteFile(path, []byte(newCloud), 0o644); err != nil {
		t.Fatal(err)
	}
	src := NewDirSource(dir, &fakeLearning{})
	studio, err := src.Courses()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(studio), `"云上标题"`) {
		t.Fatalf("Studio 目录未取课程云标题: %.200s", studio)
	}
	lite, err := src.Content()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(lite), `"云上标题"`) {
		t.Fatalf("Lite 载荷未取课程云标题: %.200s", lite)
	}
}

// 课程云不可用：有上一份好的则陈旧降级；从没拉到过则报错（上层 503）。
func TestHTTPCloud_StaleFallback(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /courses", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"id":"c1","title":"课","name":"c1","level":"通识"}]`))
	})
	mux.HandleFunc("GET /lessons", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"title":"课1","id":"l1","courseId":"c1","content":""}]`))
	})
	srv := httptest.NewServer(mux)
	cloud := NewHTTPCloud(srv.URL)

	courses, lessons, err := cloud.Load(context.Background())
	if err != nil || len(courses) != 1 || len(lessons) != 1 {
		t.Fatalf("Load = (%d, %d, %v)", len(courses), len(lessons), err)
	}

	// 过期 + 上游挂了 → 用上一份好的
	srv.Close()
	cloud.fetchedAt = time.Now().Add(-2 * cloudCacheTTL)
	courses, lessons, err = cloud.Load(context.Background())
	if err != nil || len(courses) != 1 || len(lessons) != 1 {
		t.Fatalf("stale Load = (%d, %d, %v)", len(courses), len(lessons), err)
	}

	// 从没成功过 + 上游挂了 → 报错
	dead := NewHTTPCloud("http://127.0.0.1:1")
	if _, _, err := dead.Load(context.Background()); err == nil {
		t.Fatal("无缓存时上游不可用应报错")
	}
}

// 课堂白名单：云上课时有展示投影但 status=draft → 不下发（课程云开关）。
func TestAggregate_DraftLessonHidden(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir)
	path := filepath.Join(dir, "cloud", "lessons.json")
	fresh := `[{"title":"课时一","id":"l1","courseId":"c1","content":"","status":"draft"}]`
	if err := os.WriteFile(path, []byte(fresh), 0o644); err != nil {
		t.Fatal(err)
	}
	body, err := NewDirSource(dir, &fakeLearning{}).Content()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), `"l1"`) {
		t.Fatalf("draft 课时不应下发: %.200s", body)
	}
}

// 课程云未上架（online=false）的课程不进课堂，也不进 Studio 目录。
func TestAggregate_OfflineCourseHiddenFromBoth(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir)
	path := filepath.Join(dir, "cloud", "courses.json")
	fresh := `[{"id":"c1","title":"课程一","name":"c1","level":"通识","description":"简介","online":false}]`
	if err := os.WriteFile(path, []byte(fresh), 0o644); err != nil {
		t.Fatal(err)
	}
	src := NewDirSource(dir, &fakeLearning{})
	lite, err := src.Content()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(lite), `"slug":"c1"`) || strings.Contains(string(lite), `"name":"课程一"`) {
		t.Fatalf("online=false 课程不应下发到课堂: %.200s", lite)
	}
	studio, err := src.Courses()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(studio), `"id":"c1"`) || strings.Contains(string(studio), `"name":"课程一"`) {
		t.Fatalf("online=false 课程不应下发到 Studio 目录: %.200s", studio)
	}
}

// Studio 目录只按上架状态筛选：已上架课程即使没有展示元数据也进目录，未上架课程不进。
func TestAggregate_StudioOnlyOnlineCourses(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir)
	cloud := filepath.Join(dir, "cloud", "courses.json")
	all := `[{"id":"c1","title":"课程一","name":"c1","level":"通识","description":"简介","online":true},` +
		`{"id":"c2","title":"课程二","name":"c2","level":"通识","description":"未上架","online":false},` +
		`{"id":"c3","title":"课程三","name":"c3","level":"通识","description":"无展示元数据","online":true}]`
	if err := os.WriteFile(cloud, []byte(all), 0o644); err != nil {
		t.Fatal(err)
	}
	studio, err := NewDirSource(dir, &fakeLearning{}).Courses()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"id":"c1"`, `"id":"c3"`, `"online":true`, `"stages":[]`} {
		if !strings.Contains(string(studio), want) {
			t.Fatalf("Studio 目录应包含已上架课程并带 %s: %.300s", want, studio)
		}
	}
	if strings.Contains(string(studio), `"id":"c2"`) {
		t.Fatalf("Studio 目录不应包含未上架课程: %.300s", studio)
	}
}

// 课堂上架口径：课程云 published 课时全部下发。
func TestAggregate_PublishedLessonIncluded(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir)
	cloud := filepath.Join(dir, "cloud", "lessons.json")
	if err := os.WriteFile(cloud, []byte(`[{"title":"课时一","id":"l1","courseId":"c1","content":"","status":"published"},{"title":"云上新增课时","id":"l2","courseId":"c1","content":"","status":"published"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	body, err := NewDirSource(dir, &fakeLearning{}).Content()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"l2"`) {
		t.Fatalf("published 课时应下发: %.200s", body)
	}
}

// 课时顺序只认课程云 /lessons 的返回顺序（课程蓝图摊平）：
// qtclass 不按 Course.stages 重排，stages 里的旧 ID 或不同先后都不影响课堂顺序。
func TestAggregate_LessonSortOrderFollowsCourseCloud(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir)
	courses := `[{"id":"c1","title":"课程一","name":"c1","level":"通识","description":"简介","online":true,` +
		`"stages":[{"id":"s1","name":"阶段","lessonIds":["ghost-lesson","l1"]}]}]`
	if err := os.WriteFile(filepath.Join(dir, "cloud", "courses.json"), []byte(courses), 0o644); err != nil {
		t.Fatal(err)
	}
	// 课程云 /lessons 已按蓝图摊平：l2 在 l1 前
	lessons := `[{"title":"课时二","id":"l2","courseId":"c1","content":"","status":"published","liteId":"l2"},` +
		`{"title":"课时一","id":"l1","courseId":"c1","content":"","status":"published","liteId":"l1"}]`
	if err := os.WriteFile(filepath.Join(dir, "cloud", "lessons.json"), []byte(lessons), 0o644); err != nil {
		t.Fatal(err)
	}
	body, err := NewDirSource(dir, &fakeLearning{}).Content()
	if err != nil {
		t.Fatal(err)
	}
	var payload litePayload
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Lessons) != 2 {
		t.Fatalf("lessons = %d, want 2", len(payload.Lessons))
	}
	if payload.Lessons[0].Name != "l2" || payload.Lessons[1].Name != "l1" {
		t.Fatalf("课时顺序应按课程云返回顺序 = [l2 l1], got %v", []string{payload.Lessons[0].Name, payload.Lessons[1].Name})
	}
	if payload.Lessons[0].SortOrder != 0 || payload.Lessons[1].SortOrder != 1 {
		t.Fatalf("sortOrder = [%d %d], want [0 1]", payload.Lessons[0].SortOrder, payload.Lessons[1].SortOrder)
	}
}

// 示例随课程云实体下发：只有已上架课程的示例进 /content。
func TestAggregate_ExamplesFromCloud(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir)
	cloud := filepath.Join(dir, "cloud", "courses.json")
	courses := `[{"id":"c1","title":"课程一","name":"c1","level":"通识","description":"简介","online":true,"examples":[` +
		`{"title":"上线示例","action":"试玩","url":"https://example.com/a","note":"示例说明"}]},` +
		`{"id":"c2","title":"课程二","name":"c2","level":"通识","description":"未上架","online":false,"examples":[` +
		`{"title":"未上架示例","action":"试玩","url":"https://example.com/b","note":"不应下发"}]}]`
	if err := os.WriteFile(cloud, []byte(courses), 0o644); err != nil {
		t.Fatal(err)
	}
	body, err := NewDirSource(dir, &fakeLearning{}).Content()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"examples":[{"course":"c1","title":"上线示例","action":"试玩","url":"https://example.com/a","note":"示例说明"}]`) {
		t.Fatalf("示例应从已上架课程云实体装配: %.400s", body)
	}
	if strings.Contains(string(body), "未上架示例") {
		t.Fatalf("未上架课程的示例不应下发: %.400s", body)
	}
}

// 解析校验：课程云不是合法 JSON 时不静默吞掉。
func TestAggregate_InvalidCloudJSON(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "cloud", "courses.json"), []byte(`{`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewDirSource(dir, &fakeLearning{}).Content(); err == nil {
		t.Fatal("非法课程云 JSON 应报错")
	}
}
