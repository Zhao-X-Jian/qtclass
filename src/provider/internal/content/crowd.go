package content

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Crowd 是众包任务定义的读取面（qtcloud-crowd provider 的 published 任务）。
// 任务契约以 qtclass 任务书为准：slug / title / description / detail。
type Crowd interface {
	PublishedTasks(ctx context.Context) ([]rawTask, error)
}

// crowdDetail 是 qtclass 任务书的 detail 形状；众包侧扩展字段（category / tags）
// 不进入课堂载荷，这里按结构体白名单截取。
type crowdDetail struct {
	Business    string   `json:"business"`
	Status      string   `json:"status"`
	Background  string   `json:"background"`
	Content     []string `json:"content"`
	Inputs      []string `json:"inputs"`
	Deliverable string   `json:"deliverable"`
	Acceptance  []string `json:"acceptance"`
	Notes       []string `json:"notes"`
}

type crowdTask struct {
	Slug        string          `json:"slug"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Status      string          `json:"status"`
	Detail      json.RawMessage `json:"detail"`
}

// publishedOnly 只留众包生命周期为 published 的任务。
//
// 不能只靠 `?status=published` 查询参数：qtcloud-crowd 实测会忽略它（published / pending / draft
// 都回全量），于是置回 pending 的任务照样被下发，众包侧就没有「下线」这一说。
// 所以在这里按载荷里的 status 字段自过滤，上游哪天真的支持了参数也不冲突。
func publishedOnly(rows []crowdTask) []crowdTask {
	out := make([]crowdTask, 0, len(rows))
	for _, row := range rows {
		if strings.EqualFold(strings.TrimSpace(row.Status), "published") {
			out = append(out, row)
		}
	}
	return out
}

type cachedCrowdTasks struct {
	tasks     []rawTask
	fetchedAt time.Time
}

// HTTPCrowd 对接 qtcloud-crowd provider（<API_BASE>/qtcloud-crowd）。
// 只拉 published 任务；请求超时 5 秒，成功结果缓存 60 秒，过期重拉，
// 失败时回退上一份好的；从没拉到过才报错。
type HTTPCrowd struct {
	BaseURL string
	HTTP    *http.Client
	ttl     time.Duration

	mu    sync.Mutex
	cache *cachedCrowdTasks

	// 失败冷却：上游不可用时避免每个请求都等满超时（有缓存给陈旧数据，无缓存上层 503）。
	failedAt time.Time
	lastErr  error
}

// NewHTTPCrowd 创建众包任务客户端。基址为 <API_BASE>/qtcloud-crowd。
func NewHTTPCrowd(baseURL string) *HTTPCrowd {
	return &HTTPCrowd{
		BaseURL: baseURL,
		HTTP:    &http.Client{Timeout: 5 * time.Second},
		ttl:     cloudCacheTTL,
	}
}

// DirCrowd 是本地目录众包任务源，仅用于本地开发与 e2e 合成夹具：
// 读取 <dir>/tasks.json（qtclass 任务书数组），每次请求读盘；生产不启用。
type DirCrowd struct{ dir string }

// NewDirCrowd 本地目录众包任务源。
func NewDirCrowd(dir string) Crowd { return &DirCrowd{dir: dir} }

func (d *DirCrowd) PublishedTasks(_ context.Context) ([]rawTask, error) {
	path := filepath.Join(d.dir, "tasks.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("content: 读本地众包任务 %s: %w", path, err)
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("content: 本地众包任务 %s 是空的", path)
	}
	var rows []crowdTask
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, fmt.Errorf("content: 解析本地众包任务 %s: %w", path, err)
	}
	return normalizeCrowdTasks(rows)
}

// PublishedTasks 拉取 published 任务并规范化为 qtclass 任务定义。
// 上游的 `?status` 参数不可信（qtcloud-crowd 忽略它），所以按载荷 status 自过滤；
// 未上架的任务在规范化之前就被滤掉——它们的载荷缺字段不该把整个货架拖成 503。
// 众包的任务生命周期 status 不进入任务定义（学员进度归学习云，当前默认 todo）。
func (c *HTTPCrowd) PublishedTasks(ctx context.Context) ([]rawTask, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.cache != nil && time.Since(c.cache.fetchedAt) < c.ttl {
		return c.cache.tasks, nil
	}
	if !c.failedAt.IsZero() && time.Since(c.failedAt) < upstreamFailureCooldown {
		return c.staleOr(c.lastErr)
	}
	url := c.BaseURL + "/tasks?status=published"
	resp, err := c.get(ctx, url)
	if err != nil {
		// 冷启动第一次出网常因 DNS/TLS 尚未热起来而超时：重试一次再判失败，
		// 不让一次冷启动抖动变成一段不可用。
		resp, err = c.get(ctx, url)
	}
	if err != nil {
		return c.failed(err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusOK {
		return c.failed(fmt.Errorf("crowd %s: HTTP %d", url, resp.StatusCode))
	}
	var rows []crowdTask
	if err := json.NewDecoder(resp.Body).Decode(&rows); err != nil {
		return c.failed(fmt.Errorf("crowd %s: 解析任务: %w", url, err))
	}
	tasks, err := normalizeCrowdTasks(publishedOnly(rows))
	if err != nil {
		return c.failed(err)
	}
	c.cache = &cachedCrowdTasks{tasks: tasks, fetchedAt: time.Now()}
	c.failedAt = time.Time{}
	c.lastErr = nil
	return tasks, nil
}

func (c *HTTPCrowd) get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	return c.HTTP.Do(req)
}

func (c *HTTPCrowd) failed(err error) ([]rawTask, error) {
	c.failedAt = time.Now()
	c.lastErr = err
	return c.staleOr(err)
}

func (c *HTTPCrowd) staleOr(err error) ([]rawTask, error) {
	if c.cache != nil {
		return c.cache.tasks, nil
	}
	return nil, err
}

// normalizeCrowdTasks 校验并截取 qtclass 任务定义。
// 众包旧数据（只有 id/content/acceptance_criteria、缺 slug/detail）视为无效，
// 直接报错（上层 503），避免把畸形任务下发给 Lite。
func normalizeCrowdTasks(rows []crowdTask) ([]rawTask, error) {
	out := make([]rawTask, 0, len(rows))
	for i, row := range rows {
		if row.Slug == "" || row.Title == "" {
			return nil, fmt.Errorf("content: 众包任务[%d] 缺 slug/title", i)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(row.Detail, &fields); err != nil || fields == nil {
			return nil, fmt.Errorf("content: 众包任务 %s 缺 detail", row.Slug)
		}
		for _, key := range []string{
			"business", "status", "background", "content", "inputs",
			"deliverable", "acceptance", "notes",
		} {
			if _, ok := fields[key]; !ok {
				return nil, fmt.Errorf("content: 众包任务 %s detail 缺 %s", row.Slug, key)
			}
		}
		var detail crowdDetail
		if err := json.Unmarshal(row.Detail, &detail); err != nil {
			return nil, fmt.Errorf("content: 众包任务 %s detail 解析失败: %w", row.Slug, err)
		}
		if detail.Content == nil {
			detail.Content = []string{}
		}
		if detail.Inputs == nil {
			detail.Inputs = []string{}
		}
		if detail.Acceptance == nil {
			detail.Acceptance = []string{}
		}
		if detail.Notes == nil {
			detail.Notes = []string{}
		}
		raw, err := json.Marshal(detail)
		if err != nil {
			return nil, fmt.Errorf("content: 众包任务 %s detail 序列化失败: %w", row.Slug, err)
		}
		// Status 留空：众包生命周期不是学员进度，splitTasks 统一给默认 todo。
		out = append(out, rawTask{
			Slug:        row.Slug,
			Title:       row.Title,
			Description: row.Description,
			Detail:      raw,
		})
	}
	return out, nil
}
