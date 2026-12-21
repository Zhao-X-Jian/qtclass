// Package content 是内容数据的聚合与装配层。
//
// 课程实体与展示投影（课程 / 课时 / 示例）从课程云读，任务定义从 qtcloud-crowd 读，
// 班级与报名从学习云读；qtclass 只做聚合与装配，不自持内容、不设侧车存储。
package content

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"

	"github.com/quanttide/qtclass-provider/internal/learn"
	course "github.com/quanttide/quanttide-course-toolkit/packages/go/pkg"
)

// ContentVersion 内容载荷契约版本。
// Lite 按它判断自己能否渲染：版本不认识时页面给提示，不猜字段。
const ContentVersion = 3

// lessonStatusPublished 是课程云课时上架状态；只有该状态才进课堂。
const lessonStatusPublished = "published"

// Source 是对外下发的契约入口（Studio 目录 / 班级 / 任务 / Lite 载荷）
// 与班级写回面（管理员经学习云更新班级）。
type Source interface {
	Courses() ([]byte, error) // GET /courses 的课程目录（Studio 契约）
	Cohorts() ([]byte, error) // GET /cohorts 的班级载荷
	Tasks() ([]byte, error)   // GET /tasks 的众包任务定义（不含学员进度）
	Content() ([]byte, error) // GET /content 的五类装配载荷

	// UpdateCohort 按 id 局部更新一个班级，落学习云 Class。
	UpdateCohort(ctx context.Context, id string, patch CohortPatch, authorization string) (learn.Class, error)
}

// ── 下发契约模型 ──

type studioLesson struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Duration string `json:"duration,omitempty"`
	Type     string `json:"type,omitempty"`
}

type studioStage struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Lessons []studioLesson `json:"lessons"`
}

type studioCourse struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	Online     bool           `json:"online"`
	Icon       string         `json:"icon,omitempty"`
	Badge      string         `json:"badge,omitempty"`
	BadgeClass string         `json:"badgeClass,omitempty"`
	Desc       string         `json:"desc,omitempty"`
	Meta       map[string]any `json:"meta,omitempty"`
	Stages     []studioStage  `json:"stages"`
}

type studioPayload struct {
	Courses []studioCourse `json:"courses"`
}

type liteCoursePayload struct {
	ID             string   `json:"id"`
	SourceCourseID string   `json:"sourceCourseId,omitempty"`
	Name           string   `json:"name"`
	Slug           string   `json:"slug"`
	Track          string   `json:"track"`
	Level          string   `json:"level"`
	Audience       string   `json:"audience"`
	Description    string   `json:"description"`
	Summary        string   `json:"summary"` // 兼容旧 Lite 的别名，值与 Description 相同
	Modules        []string `json:"modules"`
	Online         bool     `json:"online"`
}

type liteLessonPayload struct {
	ID             string             `json:"id"`
	SourceLessonID string             `json:"sourceLessonId,omitempty"`
	Name           string             `json:"name"`
	Course         string             `json:"course"`
	Status         string             `json:"status"`
	Kicker         string             `json:"kicker,omitempty"`
	Phase          string             `json:"phase,omitempty"`
	Lede           string             `json:"lede,omitempty"`
	Tip            string             `json:"tip,omitempty"`
	Foot           string             `json:"foot,omitempty"`
	Content        liteLessonContent  `json:"content"`
	Scenes         []course.Scene     `json:"scenes"`
	Criteria       []course.Criterion `json:"criteria"`
	Steps          json.RawMessage    `json:"steps,omitempty"`
	// SortOrder 是课堂课时顺序：取课程云课程阶段（stages）里课时出现的先后；
	// 不在任何阶段的课时沿用课程云返回顺序，排在后面。
	SortOrder int `json:"sortOrder"`
}

type liteLessonContent struct {
	ID          string   `json:"id"`
	CourseID    string   `json:"courseId"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Status      string   `json:"status,omitempty"`
	Criteria    []string `json:"criteria,omitempty"`
}

type liteTask struct {
	Slug        string          `json:"slug"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Detail      json.RawMessage `json:"detail"`
}

type liteTaskProgress struct {
	TaskSlug string `json:"taskSlug"`
	Status   string `json:"status"`
}

type rawTask struct {
	Slug        string          `json:"slug"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Status      string          `json:"status"`
	Detail      json.RawMessage `json:"detail"`
}

type liteExample struct {
	Course string `json:"course"`
	Title  string `json:"title"`
	Action string `json:"action"`
	URL    string `json:"url"`
	Note   string `json:"note"`
}

type litePayload struct {
	Version      int                 `json:"version"`
	Courses      []liteCoursePayload `json:"courses"`
	Cohorts      json.RawMessage     `json:"cohorts"`
	Examples     []liteExample       `json:"examples"`
	Lessons      []liteLessonPayload `json:"lessons"`
	Tasks        []liteTask          `json:"tasks"`
	TaskProgress []liteTaskProgress  `json:"taskProgress"`
}

// ── 聚合实现 ──

// Learning 是学习云班级读写面（生产由 internal/learn 客户端实现）。
type Learning interface {
	ListClasses(ctx context.Context) ([]learn.Class, error)
	UpdateClass(ctx context.Context, id string, patch learn.ClassPatch, authorization string) (learn.Class, error)
}

type aggregate struct {
	cloud    Cloud
	crowd    Crowd
	learning Learning
}

// NewAggregate 组合三个上游：课程云（课程 / 课时 / 示例）、众包云（任务定义）、学习云（班级）。
// qtclass 只聚合，不自持内容、不设侧车存储。
func NewAggregate(cloud Cloud, crowd Crowd, learning Learning) Source {
	return &aggregate{cloud: cloud, crowd: crowd, learning: learning}
}

// NewDirSource 本地目录聚合源：课程云导出读 dir/cloud，本地众包夹具读 dir/crowd，学习云走传入的客户端。
func NewDirSource(dir string, learning Learning) Source {
	return NewDirSourceWithCourse(dir, filepath.Join(dir, "cloud"), learning)
}

// NewDirSourceWithCourse 本地目录聚合源：课程云导出目录可单独指定；
// 众包夹具固定读 contentDir/crowd/tasks.json，学习云走传入的客户端。
func NewDirSourceWithCourse(contentDir, courseDir string, learning Learning) Source {
	return NewAggregate(NewDirCloud(courseDir), NewDirCrowd(filepath.Join(contentDir, "crowd")), learning)
}

func courseKey(c cloudCourse) string {
	if c.Name != "" {
		return c.Name
	}
	return c.ID
}

func lessonsOfCourse(lessons []cloudLesson, c cloudCourse) []cloudLesson {
	key := courseKey(c)
	var out []cloudLesson
	for _, l := range lessons {
		if l.CourseID == c.ID || (key != "" && l.CourseID == key) {
			out = append(out, l)
		}
	}
	return out
}

func (a *aggregate) Cohorts() ([]byte, error) {
	return a.cohortsPayload()
}

// taskRows 读取任务定义：唯一事实源是 qtcloud-crowd published 列表，
// 众包不可用时直接报错（上层回 503），不保留任何副本或回退兜底。
func (a *aggregate) taskRows() ([]rawTask, error) {
	if a.crowd == nil {
		return nil, fmt.Errorf("content: 众包任务源未配置")
	}
	rows, err := a.crowd.PublishedTasks(context.Background())
	if err != nil {
		return nil, fmt.Errorf("content: 读取众包任务: %w", err)
	}
	return rows, nil
}

// Tasks 下发众包任务定义：与 /content 的 tasks 同形（不含学员进度）。
func (a *aggregate) Tasks() ([]byte, error) {
	rows, err := a.taskRows()
	if err != nil {
		return nil, err
	}
	tasks, _, err := splitTasks(rows)
	if err != nil {
		return nil, err
	}
	return json.Marshal(struct {
		Tasks []liteTask `json:"tasks"`
	}{Tasks: tasks})
}

// Courses 组装 Studio 课程目录契约：只下发课程云已上架（online=true）的课程。
func (a *aggregate) Courses() ([]byte, error) {
	courses, lessons, err := a.cloud.Load(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]studioCourse, 0, len(courses))
	for _, c := range courses {
		if !c.Online {
			continue // 未上架课程不进 Studio 目录（与 Lite 学员面同一上架口径）
		}
		key := courseKey(c)
		name := c.Title
		if name == "" {
			name = key
		}
		meta := map[string]any{}
		if len(c.Modules) > 0 {
			meta["modules"] = len(c.Modules)
		}
		out = append(out, studioCourse{
			ID:         key,
			Name:       name,
			Online:     c.Online,
			Icon:       c.Icon,
			Badge:      c.Badge,
			BadgeClass: c.BadgeClass,
			Desc:       c.Description,
			Meta:       meta,
			Stages:     buildStages(c, lessonsOfCourse(lessons, c)),
		})
	}
	return json.Marshal(studioPayload{Courses: out})
}

func studioLessonOf(l cloudLesson) studioLesson {
	return studioLesson{ID: l.ID, Title: l.Title, Duration: l.Duration, Type: l.Type}
}

func buildStages(c cloudCourse, lessons []cloudLesson) []studioStage {
	stages := []studioStage{}
	if len(c.Stages) == 0 {
		if len(lessons) == 0 {
			return stages
		}
		st := studioStage{ID: "all", Name: "课时", Lessons: []studioLesson{}}
		for _, l := range lessons {
			st.Lessons = append(st.Lessons, studioLessonOf(l))
		}
		return append(stages, st)
	}
	byID := make(map[string]cloudLesson, len(lessons))
	for _, l := range lessons {
		byID[l.ID] = l
	}
	seen := map[string]bool{}
	for _, sm := range c.Stages {
		st := studioStage{ID: sm.ID, Name: sm.Name, Lessons: []studioLesson{}}
		for _, id := range sm.LessonIDs {
			if l, ok := byID[id]; ok {
				st.Lessons = append(st.Lessons, studioLessonOf(l))
				seen[id] = true
			}
		}
		stages = append(stages, st)
	}
	rest := []studioLesson{}
	for _, l := range lessons {
		if !seen[l.ID] {
			rest = append(rest, studioLessonOf(l))
		}
	}
	if len(rest) > 0 {
		stages = append(stages, studioStage{ID: "other", Name: "其他", Lessons: rest})
	}
	return stages
}

// examplesOfCourses 汇总已上架课程的示例（示例条目挂在课程云 Course 实体上）。
func examplesOfCourses(courses []cloudCourse) []liteExample {
	out := []liteExample{}
	for _, c := range courses {
		if !c.Online {
			continue
		}
		key := courseKey(c)
		for _, ex := range c.Examples {
			out = append(out, liteExample{
				Course: key, Title: ex.Title, Action: ex.Action, URL: ex.URL, Note: ex.Note,
			})
		}
	}
	return out
}

// Content 组装 Lite 内容载荷：五类集合一次下发，version 固定 3。
func (a *aggregate) Content() ([]byte, error) {
	rawCohorts, err := a.cohortsPayload()
	if err != nil {
		return nil, err
	}
	taskRows, err := a.taskRows()
	if err != nil {
		return nil, err
	}
	tasks, taskProgress, err := splitTasks(taskRows)
	if err != nil {
		return nil, err
	}
	courses, lessons, err := a.cloud.Load(context.Background())
	if err != nil {
		return nil, err
	}
	examples := examplesOfCourses(courses)

	liteCourses := []liteCoursePayload{}
	keyOfCourseID := map[string]string{}
	for _, c := range courses {
		if !c.Online {
			continue // 课程云未上架（online=false）的课程不进课堂
		}
		key := courseKey(c)
		keyOfCourseID[c.ID] = key
		name := c.Title
		if name == "" {
			name = key
		}
		mods := c.Modules
		if mods == nil {
			mods = []string{}
		}
		liteCourses = append(liteCourses, liteCoursePayload{
			ID: key, SourceCourseID: c.ID, Name: name, Slug: key, Track: c.Level, Level: c.Difficulty,
			Audience: c.Audience, Description: c.Description, Summary: c.Description, Modules: mods, Online: c.Online,
		})
	}

	// 课时顺序以课程云课程实体里的阶段编排为准：stages 里 lessonIds 的先后就是课堂的课时顺序。
	// 未进任何阶段的课时沿用课程云返回顺序（课程云按 id 数值升序），排在已知顺序之后。
	orderOf := map[string]int{}
	seq := 0
	for _, c := range courses {
		if !c.Online {
			continue
		}
		for _, st := range c.Stages {
			for _, lessonID := range st.LessonIDs {
				if _, ok := orderOf[lessonID]; !ok {
					orderOf[lessonID] = seq
					seq++
				}
			}
		}
	}
	for _, l := range lessons {
		if _, ok := orderOf[l.ID]; !ok {
			orderOf[l.ID] = seq
			seq++
		}
	}
	sort.SliceStable(lessons, func(i, j int) bool { return orderOf[lessons[i].ID] < orderOf[lessons[j].ID] })

	liteLessons := []liteLessonPayload{}
	for _, l := range lessons {
		key, ok := keyOfCourseID[l.CourseID]
		if !ok {
			continue // 不属于已展示课程的课时不出现
		}
		if l.Status != lessonStatusPublished {
			continue // 课程云未上架（draft 等）不下发（不仅是列表隐藏，深链也取不到）
		}
		title := l.Title
		if title == "" {
			title = l.LiteID
		}
		name := l.LiteID
		if name == "" {
			name = l.ID
		}
		steps := l.Steps
		if len(steps) == 0 {
			steps = fallbackSteps(l)
		}
		scenes, criteria, err := a.cloud.LessonContent(context.Background(), l.ID)
		if err != nil {
			return nil, err
		}
		lessonCriteria := []string{}
		for _, criterion := range criteria {
			if criterion.SceneID == "" {
				lessonCriteria = append(lessonCriteria, criterion.ID)
			}
		}
		liteLessons = append(liteLessons, liteLessonPayload{
			ID: name, SourceLessonID: l.ID, Name: name, Course: key,
			Status: l.Status, Kicker: l.Kicker, Phase: l.Phase, Lede: l.Lede,
			Tip: l.Tip, Foot: l.Foot, SortOrder: orderOf[l.ID],
			Content: liteLessonContent{
				ID: l.ID, CourseID: l.CourseID, Title: title, Description: l.Description,
				Status: l.Status, Criteria: lessonCriteria,
			},
			Scenes: scenes, Criteria: criteria, Steps: steps,
		})
	}

	return json.Marshal(litePayload{
		Version:      ContentVersion,
		Courses:      liteCourses,
		Cohorts:      json.RawMessage(rawCohorts),
		Examples:     examples,
		Lessons:      liteLessons,
		Tasks:        tasks,
		TaskProgress: taskProgress,
	})
}

// splitTasks 把任务定义与学员进度分开：任务定义不含 status，进度单独成 taskProgress。
// 当前进度随静态内容快照下发，后续由学习云按学员提供。
func splitTasks(rows []rawTask) ([]liteTask, []liteTaskProgress, error) {
	tasks := make([]liteTask, 0, len(rows))
	progress := make([]liteTaskProgress, 0, len(rows))
	for _, row := range rows {
		tasks = append(tasks, liteTask{
			Slug: row.Slug, Title: row.Title, Description: row.Description, Detail: row.Detail,
		})
		status := row.Status
		if status == "" {
			status = "todo"
		}
		progress = append(progress, liteTaskProgress{TaskSlug: row.Slug, Status: status})
	}
	return tasks, progress, nil
}

func fallbackSteps(l cloudLesson) json.RawMessage {
	line := l.Content
	if line == "" {
		line = l.Title
	}
	steps := []map[string]any{{
		"num": 1, "title": l.Title, "do": "",
		"blocks": []map[string]any{{"kind": "note", "label": "课件", "lines": []string{line}}},
	}}
	raw, _ := json.Marshal(steps)
	return raw
}
