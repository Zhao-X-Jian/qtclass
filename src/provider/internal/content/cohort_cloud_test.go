package content

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/quanttide/qtclass-provider/internal/learn"
)

type fakeLearning struct {
	classes  []learn.Class
	updated  learn.Class
	err      error
	gotID    string
	gotAuth  string
	gotPatch learn.ClassPatch
}

func (f *fakeLearning) ListClasses(context.Context) ([]learn.Class, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.classes, nil
}

func (f *fakeLearning) UpdateClass(_ context.Context, id string, patch learn.ClassPatch, auth string) (learn.Class, error) {
	f.gotID, f.gotPatch, f.gotAuth = id, patch, auth
	if f.err != nil {
		return learn.Class{}, f.err
	}
	return f.updated, nil
}

// 班级原样来自学习云：核心字段与展示投影（signup / note / sections）都由学习云下发，qtclass 不合并、不另存。
func TestCohortsForwardsLearningClasses(t *testing.T) {
	fake := &fakeLearning{classes: []learn.Class{
		{
			ID: "demo-a", Course: "c1", Name: "首期", Status: "running", Quota: "免费 5 名",
			CreatedAt: "2026-01-01T00:00:00Z", UpdatedAt: "2026-01-02T00:00:00Z",
			Signup:   &learn.Signup{Label: "发邮件", Href: "mailto:class@example.com"},
			Note:     "保留备注",
			Sections: []learn.Section{{Label: "安排", Items: []string{"第 1 周"}}},
		},
		{ID: "demo-b", Course: "c2", Name: "二期", Status: "recruiting"},
	}}
	src := NewAggregate(nil, nil, fake)

	raw, err := src.Cohorts()
	if err != nil {
		t.Fatalf("Cohorts: %v", err)
	}
	var rows []map[string]any
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %+v, want 2", rows)
	}
	a := rows[0]
	if a["id"] != "demo-a" || a["name"] != "首期" || a["status"] != "running" || a["quota"] != "免费 5 名" {
		t.Fatalf("demo-a core = %+v", a)
	}
	if a["note"] != "保留备注" || a["sections"] == nil || a["signup"] == nil {
		t.Fatalf("展示投影应随学习云 Class 下发: %+v", a)
	}
	if a["created_at"] != "2026-01-01T00:00:00Z" || a["updated_at"] != "2026-01-02T00:00:00Z" {
		t.Fatalf("学习云班级时间戳应透传: %+v", a)
	}
	b := rows[1]
	if b["id"] != "demo-b" || b["status"] != "recruiting" {
		t.Fatalf("demo-b = %+v", b)
	}
	if _, ok := b["signup"]; ok {
		t.Fatalf("学习云无 signup 时不应凭空造字段: %+v", b)
	}
}

func TestCohortsEmptyAndRequiresLearning(t *testing.T) {
	raw, err := NewAggregate(nil, nil, &fakeLearning{}).Cohorts()
	if err != nil || string(raw) != "[]" {
		t.Fatalf("空班级表应下发 []: raw=%s err=%v", raw, err)
	}
	if _, err := NewAggregate(nil, nil, nil).Cohorts(); err == nil {
		t.Fatal("未配置学习云应报错")
	}
}

func TestUpdateCohortDelegatesToLearning(t *testing.T) {
	fake := &fakeLearning{updated: learn.Class{
		ID: "demo-a", Course: "c1", Name: "首期", Status: "running", Quota: "免费 5 名",
		Signup: &learn.Signup{Label: "发邮件", Href: "mailto:class@example.com"},
	}}
	src := NewAggregate(nil, nil, fake)

	status := "running"
	quota := "免费 5 名"
	updated, err := src.UpdateCohort(context.Background(), "demo-a", CohortPatch{Status: &status, Quota: &quota}, "Bearer admin")
	if err != nil {
		t.Fatalf("UpdateCohort: %v", err)
	}
	if fake.gotID != "demo-a" || fake.gotAuth != "Bearer admin" || fake.gotPatch.Status == nil || *fake.gotPatch.Status != "running" {
		t.Fatalf("fake got = %+v", fake)
	}
	if updated.Status != "running" || updated.Quota != "免费 5 名" {
		t.Fatalf("updated = %+v", updated)
	}
	if updated.Signup == nil {
		t.Fatalf("学习云返回的展示投影应随响应返回: %+v", updated)
	}
}

func TestUpdateCohortValidation(t *testing.T) {
	src := NewAggregate(nil, nil, &fakeLearning{})
	empty := ""
	blank := "  "
	if _, err := src.UpdateCohort(context.Background(), "  ", CohortPatch{}, "Bearer admin"); !errors.Is(err, ErrCohortNotFound) {
		t.Fatalf("空 id err = %v, want ErrCohortNotFound", err)
	}
	if _, err := src.UpdateCohort(context.Background(), "demo-a", CohortPatch{Course: &empty}, "Bearer admin"); !errors.Is(err, ErrInvalidPatch) {
		t.Fatalf("空课程键 err = %v, want ErrInvalidPatch", err)
	}
	if _, err := src.UpdateCohort(context.Background(), "demo-a", CohortPatch{Name: &blank}, "Bearer admin"); !errors.Is(err, ErrInvalidPatch) {
		t.Fatalf("空班名 err = %v, want ErrInvalidPatch", err)
	}
	if _, err := NewAggregate(nil, nil, nil).UpdateCohort(context.Background(), "demo-a", CohortPatch{}, "Bearer admin"); err == nil {
		t.Fatal("未配置学习云应报错")
	}
}

func TestUpdateCohortErrorMapping(t *testing.T) {
	status := "closed"
	cases := []struct {
		name string
		err  error
		want error
	}{
		{"not found", &learn.APIError{StatusCode: 404, Code: "class not found"}, ErrCohortNotFound},
		{"invalid status", &learn.APIError{StatusCode: 400, Code: "invalid status"}, ErrInvalidStatus},
		{"invalid body", &learn.APIError{StatusCode: 400, Code: "invalid body"}, ErrInvalidPatch},
		{"save failure", &learn.APIError{StatusCode: 500, Code: "boom"}, ErrCohortSave},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := NewAggregate(nil, nil, &fakeLearning{err: tc.err})
			_, err := src.UpdateCohort(context.Background(), "demo-a", CohortPatch{Status: &status}, "Bearer admin")
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}

	src := NewAggregate(nil, nil, &fakeLearning{
		err: &learn.APIError{StatusCode: 409, Code: "invalid status transition", ClassStatus: "recruiting"},
	})
	_, err := src.UpdateCohort(context.Background(), "demo-a", CohortPatch{Status: &status}, "Bearer admin")
	var te *CohortTransitionError
	if !errors.As(err, &te) || te.From != "recruiting" || te.To != "closed" {
		t.Fatalf("transition err = %v", err)
	}
}
