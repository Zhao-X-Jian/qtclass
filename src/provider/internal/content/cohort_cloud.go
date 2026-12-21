package content

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/quanttide/qtclass-provider/internal/learn"
)

// CohortPatch 是班级局部更新载荷：nil 表示不改该字段；
// 可选字段（start / quota / window / apply）传空串表示清空。
type CohortPatch struct {
	Course *string `json:"course"`
	Name   *string `json:"name"`
	Status *string `json:"status"`
	Start  *string `json:"start"`
	Quota  *string `json:"quota"`
	Window *string `json:"window"`
	Apply  *string `json:"apply"`
}

var (
	// ErrCohortNotFound 班不在学习云班级表里（handler 回 404）。
	ErrCohortNotFound = errors.New("cohort not found")
	// ErrInvalidStatus 状态不在 recruiting / running / closed 三值内（handler 回 400）。
	ErrInvalidStatus = errors.New("invalid status")
	// ErrInvalidPatch 必填字段传空等非法载荷（handler 回 400）。
	ErrInvalidPatch = errors.New("invalid body")
	// ErrCohortSave 学习云写回失败（handler 回 500，不把写失败伪装成成功）。
	ErrCohortSave = errors.New("cohort not saved")
)

// CohortTransitionError 状态迁移非法（回退或跳级）；From 是学习云当前状态。
type CohortTransitionError struct {
	From string
	To   string
}

func (e *CohortTransitionError) Error() string {
	return fmt.Sprintf("invalid status transition: %s -> %s", e.From, e.To)
}

// cohortsPayload 原样下发学习云班级：核心字段与展示投影（signup / note / sections）都以学习云 Class 为准。
func (a *aggregate) cohortsPayload() ([]byte, error) {
	if a.learning == nil {
		return nil, fmt.Errorf("content: 学习云未配置")
	}
	classes, err := a.learning.ListClasses(context.Background())
	if err != nil {
		return nil, err
	}
	if classes == nil {
		classes = []learn.Class{}
	}
	return json.Marshal(classes)
}

// UpdateCohort 管理员局部更新学习云班级；状态三态只进不退、逐级迁移由学习云守卫。
func (a *aggregate) UpdateCohort(ctx context.Context, id string, patch CohortPatch, authorization string) (learn.Class, error) {
	if strings.TrimSpace(id) == "" {
		return learn.Class{}, ErrCohortNotFound
	}
	if patch.Course != nil && strings.TrimSpace(*patch.Course) == "" {
		return learn.Class{}, ErrInvalidPatch
	}
	if patch.Name != nil && strings.TrimSpace(*patch.Name) == "" {
		return learn.Class{}, ErrInvalidPatch
	}
	if a.learning == nil {
		return learn.Class{}, fmt.Errorf("content: 学习云未配置")
	}
	updated, err := a.learning.UpdateClass(ctx, id, learn.ClassPatch{
		Course: patch.Course,
		Name:   patch.Name,
		Status: patch.Status,
		Start:  patch.Start,
		Quota:  patch.Quota,
		Window: patch.Window,
		Apply:  patch.Apply,
	}, authorization)
	if err != nil {
		return learn.Class{}, mapLearnError(err, patch.Status)
	}
	return updated, nil
}

func mapLearnError(err error, requestedStatus *string) error {
	var apiErr *learn.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusNotFound:
			return ErrCohortNotFound
		case http.StatusConflict:
			to := ""
			if requestedStatus != nil {
				to = *requestedStatus
			}
			return &CohortTransitionError{From: apiErr.ClassStatus, To: to}
		case http.StatusBadRequest:
			if strings.Contains(apiErr.Code, "status") {
				return ErrInvalidStatus
			}
			return ErrInvalidPatch
		default:
			return fmt.Errorf("%w: %v", ErrCohortSave, err)
		}
	}
	return err
}
