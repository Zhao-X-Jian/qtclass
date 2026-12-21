package content

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	course "github.com/quanttide/quanttide-course-toolkit/packages/go/pkg"
)

// cloudCourse / cloudLesson 是课程云实体的解码形态：在 toolkit 模型之上补课程云的
// 发布字段（Course.online 课程上架、Lesson.status 课时上架）与展示/编排字段；
// 课程内容、上架开关与展示投影的事实源都在课程云。
type cloudCourse struct {
	course.Course
	Online     bool           `json:"online"`
	Icon       string         `json:"icon,omitempty"`
	Badge      string         `json:"badge,omitempty"`
	BadgeClass string         `json:"badgeClass,omitempty"`
	Difficulty string         `json:"difficulty,omitempty"`
	Audience   string         `json:"audience,omitempty"`
	Modules    []string       `json:"modules,omitempty"`
	Stages     []cloudStage   `json:"stages,omitempty"`
	Examples   []cloudExample `json:"examples,omitempty"`
}

// cloudExample 是课程详情页的示例条目（展示投影，随课程云 Course 实体维护）。
// 下发时由装配层补上 course 键。
type cloudExample struct {
	Title  string `json:"title"`
	Action string `json:"action"`
	URL    string `json:"url"`
	Note   string `json:"note"`
}

type cloudStage struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	LessonIDs []string `json:"lessonIds"`
}

type cloudLesson struct {
	course.Lesson
	Status      string          `json:"status"`
	LiteID      string          `json:"liteId,omitempty"`
	Description string          `json:"description,omitempty"`
	Kicker      string          `json:"kicker,omitempty"`
	Phase       string          `json:"phase,omitempty"`
	Lede        string          `json:"lede,omitempty"`
	Steps       json.RawMessage `json:"steps,omitempty"`
	Tip         string          `json:"tip,omitempty"`
	Foot        string          `json:"foot,omitempty"`
	Type        string          `json:"type,omitempty"`
	Duration    string          `json:"duration,omitempty"`
}

// Cloud 是课程云内容实体（Course / Lesson / Scene / Criterion）的读取面。
// 内容实体归课程云，qtclass 只做聚合与展示投影。
type Cloud interface {
	Load(ctx context.Context) ([]cloudCourse, []cloudLesson, error)
	LessonContent(ctx context.Context, lessonID string) ([]course.Scene, []course.Criterion, error)
}

// ── 本地目录（开发 / e2e）：读 courses.json、lessons.json、scenes.json、criteria.json ──

type dirCloud struct{ dir string }

// NewDirCloud 目录直读课程云导出文件，每次读盘。
func NewDirCloud(dir string) Cloud { return &dirCloud{dir: dir} }

func (c *dirCloud) read(name string, out any) error {
	raw, err := os.ReadFile(filepath.Join(c.dir, name))
	if err != nil {
		return fmt.Errorf("content: 读课程云 %s: %w", name, err)
	}
	if len(raw) == 0 {
		return fmt.Errorf("content: 课程云 %s 是空的", name)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("content: 解析课程云 %s: %w", name, err)
	}
	return nil
}

func (c *dirCloud) Load(_ context.Context) ([]cloudCourse, []cloudLesson, error) {
	var courses []cloudCourse
	if err := c.read("courses.json", &courses); err != nil {
		return nil, nil, err
	}
	var lessons []cloudLesson
	if err := c.read("lessons.json", &lessons); err != nil {
		return nil, nil, err
	}
	return courses, lessons, nil
}

func (c *dirCloud) LessonContent(_ context.Context, lessonID string) ([]course.Scene, []course.Criterion, error) {
	var allScenes []course.Scene
	if err := c.read("scenes.json", &allScenes); err != nil {
		return nil, nil, err
	}
	var allCriteria []course.Criterion
	if err := c.read("criteria.json", &allCriteria); err != nil {
		return nil, nil, err
	}
	scenes := []course.Scene{}
	for _, scene := range allScenes {
		if scene.LessonID == lessonID {
			scenes = append(scenes, scene)
		}
	}
	criteria := []course.Criterion{}
	for _, criterion := range allCriteria {
		if criterion.LessonID == lessonID {
			criteria = append(criteria, criterion)
		}
	}
	return scenes, criteria, nil
}

// ── HTTP（生产）：课程云 provider 的 /courses、/lessons、/lessons/{id}/scenes、criteria ──

const cloudCacheTTL = 60 * time.Second

// upstreamFailureCooldown 是上游失败后的重试间隔。它比缓存 TTL 短得多：
// 冷启动或上游抖一下之后最多等这么久就会重试，不把一次失败放大成整分钟的 503。
const upstreamFailureCooldown = 10 * time.Second

type cachedLessonContent struct {
	scenes    []course.Scene
	criteria  []course.Criterion
	fetchedAt time.Time
}

type HTTPCloud struct {
	BaseURL string
	HTTP    *http.Client
	ttl     time.Duration

	mu        sync.Mutex
	cached    bool
	fetchedAt time.Time
	courses   []cloudCourse
	lessons   []cloudLesson
	contents  map[string]cachedLessonContent
}

// NewHTTPCloud 对接课程云 provider。基址为 <API_BASE>/qtcloud-course。
// 请求超时 5 秒；成功结果缓存 60 秒，过期重拉；拉取失败时用上一份好的（陈旧降级），
// 从没拉到过才报错（由 handler 回 503），不把上游失联伪装成内容不存在。
func NewHTTPCloud(baseURL string) *HTTPCloud {
	return &HTTPCloud{
		BaseURL:  strings.TrimRight(baseURL, "/"),
		HTTP:     &http.Client{Timeout: 5 * time.Second},
		ttl:      cloudCacheTTL,
		contents: map[string]cachedLessonContent{},
	}
}

func (c *HTTPCloud) Load(ctx context.Context) ([]cloudCourse, []cloudLesson, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cached && time.Since(c.fetchedAt) < c.ttl {
		return c.courses, c.lessons, nil
	}
	var courses []cloudCourse
	if err := fetchJSON(ctx, c.HTTP, c.BaseURL+course.RouteCourses, &courses); err != nil {
		return c.staleOr(err)
	}
	var lessons []cloudLesson
	if err := fetchJSON(ctx, c.HTTP, c.BaseURL+course.RouteLessons, &lessons); err != nil {
		return c.staleOr(err)
	}
	c.courses, c.lessons, c.fetchedAt, c.cached = courses, lessons, time.Now(), true
	return courses, lessons, nil
}

func (c *HTTPCloud) staleOr(err error) ([]cloudCourse, []cloudLesson, error) {
	if c.cached {
		return c.courses, c.lessons, nil
	}
	return nil, nil, err
}

// LessonContent 读取课时的场景与验收标准；按课时缓存，失败时用上一份好的。
func (c *HTTPCloud) LessonContent(ctx context.Context, lessonID string) ([]course.Scene, []course.Criterion, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if entry, ok := c.contents[lessonID]; ok && time.Since(entry.fetchedAt) < c.ttl {
		return entry.scenes, entry.criteria, nil
	}
	var scenes []course.Scene
	if err := fetchJSON(ctx, c.HTTP, c.BaseURL+course.LessonScenesPath(url.PathEscape(lessonID)), &scenes); err != nil {
		return c.staleContentOr(lessonID, err)
	}
	var criteria []course.Criterion
	if err := fetchJSON(ctx, c.HTTP, c.BaseURL+course.LessonCriteriaPath(url.PathEscape(lessonID)), &criteria); err != nil {
		return c.staleContentOr(lessonID, err)
	}
	if scenes == nil {
		scenes = []course.Scene{}
	}
	if criteria == nil {
		criteria = []course.Criterion{}
	}
	if c.contents == nil {
		c.contents = map[string]cachedLessonContent{}
	}
	c.contents[lessonID] = cachedLessonContent{scenes: scenes, criteria: criteria, fetchedAt: time.Now()}
	return scenes, criteria, nil
}

func (c *HTTPCloud) staleContentOr(lessonID string, err error) ([]course.Scene, []course.Criterion, error) {
	if entry, ok := c.contents[lessonID]; ok {
		return entry.scenes, entry.criteria, nil
	}
	return nil, nil, err
}

func fetchJSON[T any](ctx context.Context, client *http.Client, url string, out *T) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("course cloud %s: HTTP %d", url, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
