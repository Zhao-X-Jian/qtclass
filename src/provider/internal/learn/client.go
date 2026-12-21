// Package learn 是 qtclass 对学习云 provider（<API_BASE>/qtcloud-learn）的最小客户端。
//
// 只覆盖 qtclass 需要的学习云接口：Class 读取与管理员写回、报名、报名列表与学习者列表。
// 传输骨架用 core 的 upstream.Client；本包只保留 DTO、错误映射与 60 秒读缓存
// （失败时给上一份好的，陈旧降级，与课程云读取策略一致）。
package learn

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/upstream"
)

const cacheTTL = 60 * time.Second

// Signup 是班级的报名入口展示投影。
type Signup struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

// Section 是班级的分区块展示投影（安排 / 组织 / 证明等）。
type Section struct {
	Label string   `json:"label"`
	Items []string `json:"items"`
}

// Class 是学习云班级实体：核心字段与展示投影（signup / note / sections）都在学习云，
// qtclass 原样下发，不另存副本。
type Class struct {
	ID        string    `json:"id"`
	Course    string    `json:"course"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	Start     string    `json:"start,omitempty"`
	Quota     string    `json:"quota,omitempty"`
	Window    string    `json:"window,omitempty"`
	Apply     string    `json:"apply,omitempty"`
	Signup    *Signup   `json:"signup,omitempty"`
	Note      string    `json:"note,omitempty"`
	Sections  []Section `json:"sections,omitempty"`
	CreatedAt string    `json:"created_at,omitempty"`
	UpdatedAt string    `json:"updated_at,omitempty"`
}

// ClassPatch 是班级局部更新载荷：nil 表示不改，空串表示清空可选字段。
type ClassPatch struct {
	Course *string `json:"course,omitempty"`
	Name   *string `json:"name,omitempty"`
	Status *string `json:"status,omitempty"`
	Start  *string `json:"start,omitempty"`
	Quota  *string `json:"quota,omitempty"`
	Window *string `json:"window,omitempty"`
	Apply  *string `json:"apply,omitempty"`
}

// Enrollment 是学习云的班级报名记录。
type Enrollment struct {
	ClassID   string `json:"class_id"`
	LearnerID string `json:"learner_id"`
	Username  string `json:"username"`
	CreatedAt string `json:"created_at,omitempty"`
}

// Learner 是学习云学习者（user_id 为身份云 sub）。
type Learner struct {
	ID     string `json:"id"`
	UserID string `json:"user_id,omitempty"`
}

// APIError 是学习云返回的非 2xx 响应。
type APIError struct {
	StatusCode  int
	Code        string // 响应体 error 字段
	ClassStatus string // 409 报名/迁移冲突时的当前班级状态
	Message     string
}

func (e *APIError) Error() string {
	if e.ClassStatus != "" {
		return fmt.Sprintf("learn api: HTTP %d: %s (status=%s)", e.StatusCode, e.Code, e.ClassStatus)
	}
	return fmt.Sprintf("learn api: HTTP %d: %s", e.StatusCode, e.Code)
}

// Client 是学习云 HTTP 客户端。
type Client struct {
	BaseURL string
	HTTP    *http.Client
	ttl     time.Duration
	up      *upstream.Client

	mu         sync.Mutex
	classes    []Class
	classesAt  time.Time
	classesOK  bool
	learners   []Learner
	learnersAt time.Time
	learnersOK bool
}

// New 创建学习云客户端。baseURL 为 <API_BASE>/qtcloud-learn。
func New(baseURL string) *Client {
	base := strings.TrimRight(baseURL, "/")
	httpClient := &http.Client{Timeout: 5 * time.Second}
	return &Client{
		BaseURL: base,
		HTTP:    httpClient,
		up:      upstream.New(upstream.Config{BaseURL: base, HTTP: httpClient}),
		ttl:     cacheTTL,
	}
}

// ListClasses 读取全部班级：成功缓存 60 秒，失败时给上一份好的，从未成功才报错。
func (c *Client) ListClasses(ctx context.Context) ([]Class, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.classesOK && time.Since(c.classesAt) < c.ttl {
		return c.classes, nil
	}
	var rows []Class
	if err := c.do(ctx, upstream.Request{Method: http.MethodGet, Path: "/classes"}, &rows); err != nil {
		if c.classesOK {
			return c.classes, nil
		}
		return nil, err
	}
	if rows == nil {
		rows = []Class{}
	}
	c.classes, c.classesAt, c.classesOK = rows, time.Now(), true
	return rows, nil
}

// UpdateClass 管理员局部更新班级；成功后同步本地缓存。
func (c *Client) UpdateClass(ctx context.Context, id string, patch ClassPatch, authorization string) (Class, error) {
	var out Class
	if err := c.do(ctx, upstream.Request{
		Method: http.MethodPut,
		Path:   "/classes/" + url.PathEscape(id),
		Body:   patch,
		Header: authHeader(authorization),
	}, &out); err != nil {
		return Class{}, err
	}
	c.mu.Lock()
	if c.classesOK {
		for i := range c.classes {
			if c.classes[i].ID == id {
				c.classes[i] = out
				break
			}
		}
	}
	c.mu.Unlock()
	return out, nil
}

// ListLearners 读取学习者列表（公开只读，带缓存与陈旧降级）。
func (c *Client) ListLearners(ctx context.Context) ([]Learner, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.learnersOK && time.Since(c.learnersAt) < c.ttl {
		return c.learners, nil
	}
	var rows []Learner
	if err := c.do(ctx, upstream.Request{Method: http.MethodGet, Path: "/learners"}, &rows); err != nil {
		if c.learnersOK {
			return c.learners, nil
		}
		return nil, err
	}
	if rows == nil {
		rows = []Learner{}
	}
	c.learners, c.learnersAt, c.learnersOK = rows, time.Now(), true
	return rows, nil
}

type enrollEnvelope struct {
	Enrollment Enrollment `json:"enrollment"`
	Created    bool       `json:"created"`
}

// Enroll 代理当前登录学员报名；authorization 为调用方 Bearer。
func (c *Client) Enroll(ctx context.Context, classID, authorization string) (Enrollment, bool, error) {
	var env enrollEnvelope
	if err := c.do(ctx, upstream.Request{
		Method: http.MethodPost,
		Path:   "/classes/" + url.PathEscape(classID) + "/enrollments",
		Header: authHeader(authorization),
	}, &env); err != nil {
		return Enrollment{}, false, err
	}
	return env.Enrollment, env.Created, nil
}

type enrollmentList struct {
	Enrollments []Enrollment   `json:"enrollments"`
	Counts      map[string]int `json:"counts"`
}

// ListMyEnrollments 读取当前登录学员自己的报名。
func (c *Client) ListMyEnrollments(ctx context.Context, authorization string) ([]Enrollment, error) {
	var resp enrollmentList
	if err := c.do(ctx, upstream.Request{
		Method: http.MethodGet,
		Path:   "/enrollments",
		Header: authHeader(authorization),
	}, &resp); err != nil {
		return nil, err
	}
	if resp.Enrollments == nil {
		resp.Enrollments = []Enrollment{}
	}
	return resp.Enrollments, nil
}

// AdminListEnrollments 管理员按班级（classID 可为空）读取名单与各班计数。
func (c *Client) AdminListEnrollments(ctx context.Context, classID, authorization string) ([]Enrollment, map[string]int, error) {
	var query url.Values
	if classID != "" {
		query = url.Values{"class_id": {classID}}
	}
	var resp enrollmentList
	if err := c.do(ctx, upstream.Request{
		Method: http.MethodGet,
		Path:   "/enrollments",
		Query:  query,
		Header: authHeader(authorization),
	}, &resp); err != nil {
		return nil, nil, err
	}
	if resp.Enrollments == nil {
		resp.Enrollments = []Enrollment{}
	}
	if resp.Counts == nil {
		resp.Counts = map[string]int{}
	}
	return resp.Enrollments, resp.Counts, nil
}

func authHeader(authorization string) http.Header {
	if authorization == "" {
		return nil
	}
	return http.Header{"Authorization": {authorization}}
}

func (c *Client) do(ctx context.Context, req upstream.Request, out any) error {
	if err := c.up.DoJSON(ctx, req, out); err != nil {
		return mapAPIError(err)
	}
	return nil
}

// mapAPIError 把 core upstream.APIError 转成学习云口径：
// 保留 error 字段作 Code，并取响应体里的 status 作 ClassStatus。
func mapAPIError(err error) error {
	var upErr *upstream.APIError
	if !errors.As(err, &upErr) {
		return err
	}
	e := &APIError{StatusCode: upErr.StatusCode, Code: upErr.Code}
	var payload struct {
		Error  string `json:"error"`
		Status string `json:"status"`
	}
	if json.Unmarshal(upErr.Body, &payload) == nil {
		if payload.Error != "" {
			e.Code = payload.Error
		}
		e.ClassStatus = payload.Status
	}
	if e.Code == "" {
		e.Code = strings.TrimSpace(string(upErr.Body))
	}
	e.Message = e.Code
	return e
}
