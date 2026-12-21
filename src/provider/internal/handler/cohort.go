package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/quanttide/qtclass-provider/internal/content"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

// CohortHandler 班级写回：更新与状态迁移落学习云 Class，响应即学习云班级实体。
// 写操作需身份云 role=admin；状态三态只进不退、逐级迁移由学习云守卫。
type CohortHandler struct {
	Auth    *identity.Client
	Content content.Source
}

func NewCohortHandler(auth *identity.Client, src content.Source) *CohortHandler {
	return &CohortHandler{Auth: auth, Content: src}
}

// Update PUT /admin/cohorts/{id}：局部更新一个班级。
// body 里出现的字段才改，其余字段由学习云原样保留。
func (h *CohortHandler) Update(w http.ResponseWriter, r *http.Request) {
	user, err := h.Auth.UserInfo(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		writeAuthError(w, err)
		return
	}
	if !isAdmin(user) {
		httpx.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "admin required"})
		return
	}

	id := r.PathValue("id")
	if strings.TrimSpace(id) == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "cohort id required"})
		return
	}

	var patch content.CohortPatch
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&patch); err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}

	updated, err := h.Content.UpdateCohort(r.Context(), id, patch, r.Header.Get("Authorization"))
	if err != nil {
		var transitionErr *content.CohortTransitionError
		switch {
		case errors.Is(err, content.ErrCohortNotFound):
			httpx.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "cohort not found"})
		case errors.Is(err, content.ErrInvalidStatus):
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid status"})
		case errors.Is(err, content.ErrInvalidPatch):
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		case errors.As(err, &transitionErr):
			httpx.WriteJSON(w, http.StatusConflict, map[string]string{
				"error":  "invalid status transition",
				"status": transitionErr.From,
			})
		case errors.Is(err, content.ErrCohortSave):
			log.Printf("handler: %v", err)
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "cohort not saved"})
		default:
			log.Printf("handler: %v", err)
			httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "content unavailable"})
		}
		return
	}
	httpx.WriteJSON(w, http.StatusOK, updated)
}
