package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/quanttide/qtclass-provider/internal/learn"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/httpx"
)

// Enrollment 是对外报名契约的一行（字段名保持不变，内部对应学习云 Enrollment）。
type Enrollment struct {
	Subject   string    `json:"subject"`
	Username  string    `json:"username"`
	CohortID  string    `json:"cohortId"`
	CreatedAt time.Time `json:"createdAt"`
}

type enrollRequest struct {
	CohortID string `json:"cohortId"`
}

type enrollResponse struct {
	Enrollment Enrollment `json:"enrollment"`
	Created    bool       `json:"created"`
}

type listResponse struct {
	Enrollments []Enrollment `json:"enrollments"`
}

type adminListResponse struct {
	Enrollments []Enrollment   `json:"enrollments"`
	Counts      map[string]int `json:"counts"`
}

// CloudEnrollmentHandler 把报名、我的报名与后台名单代理到学习云，外部契约保持不变。
type CloudEnrollmentHandler struct {
	Auth  *identity.Client
	Learn *learn.Client
}

func NewCloudEnrollmentHandler(authClient *identity.Client, learnClient *learn.Client) *CloudEnrollmentHandler {
	return &CloudEnrollmentHandler{Auth: authClient, Learn: learnClient}
}

// Enroll POST /enroll：学员报名一个班（学习云按 Bearer sub 记录，重复报名幂等）。
func (h *CloudEnrollmentHandler) Enroll(w http.ResponseWriter, r *http.Request) {
	p, ok := principal(w, r)
	if !ok {
		return
	}
	var req enrollRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	if req.CohortID == "" {
		httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "cohortId required"})
		return
	}
	row, created, err := h.Learn.Enroll(r.Context(), req.CohortID, r.Header.Get("Authorization"))
	if err != nil {
		writeLearnEnrollError(w, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httpx.WriteJSON(w, status, enrollResponse{
		Enrollment: Enrollment{
			Subject:   p.Subject,
			Username:  row.Username,
			CohortID:  req.CohortID,
			CreatedAt: parseLearnTime(row.CreatedAt),
		},
		Created: created,
	})
}

// List GET /enrollments：当前登录人的报名列表。
func (h *CloudEnrollmentHandler) List(w http.ResponseWriter, r *http.Request) {
	p, ok := principal(w, r)
	if !ok {
		return
	}
	rows, err := h.Learn.ListMyEnrollments(r.Context(), r.Header.Get("Authorization"))
	if err != nil {
		writeLearnReadError(w, err, "enrollment list failed")
		return
	}
	out := make([]Enrollment, 0, len(rows))
	for _, row := range rows {
		out = append(out, Enrollment{
			Subject:   p.Subject,
			Username:  row.Username,
			CohortID:  row.ClassID,
			CreatedAt: parseLearnTime(row.CreatedAt),
		})
	}
	httpx.WriteJSON(w, http.StatusOK, listResponse{Enrollments: out})
}

// AdminList GET /admin/enrollments：后台看报名。需身份云 role=admin。
func (h *CloudEnrollmentHandler) AdminList(w http.ResponseWriter, r *http.Request) {
	if !requireAdmin(w, r, h.Auth) {
		return
	}
	classID := r.URL.Query().Get("cohortId")
	rows, counts, err := h.Learn.AdminListEnrollments(r.Context(), classID, r.Header.Get("Authorization"))
	if err != nil {
		writeLearnReadError(w, err, "enrollment list failed")
		return
	}
	learners, err := h.Learn.ListLearners(r.Context())
	if err != nil {
		writeLearnReadError(w, err, "enrollment list failed")
		return
	}
	subByLearner := make(map[string]string, len(learners))
	for _, learner := range learners {
		subByLearner[learner.ID] = learner.UserID
	}
	out := make([]Enrollment, 0, len(rows))
	for _, row := range rows {
		subject := subByLearner[row.LearnerID]
		if subject == "" {
			subject = row.LearnerID
		}
		out = append(out, Enrollment{
			Subject:   subject,
			Username:  row.Username,
			CohortID:  row.ClassID,
			CreatedAt: parseLearnTime(row.CreatedAt),
		})
	}
	if counts == nil {
		counts = map[string]int{}
	}
	httpx.WriteJSON(w, http.StatusOK, adminListResponse{Enrollments: out, Counts: counts})
}

func parseLearnTime(value string) time.Time {
	if value == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}
	}
	return t
}

func writeLearnEnrollError(w http.ResponseWriter, err error) {
	var apiErr *learn.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusNotFound:
			httpx.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "cohort not found"})
		case http.StatusConflict:
			httpx.WriteJSON(w, http.StatusConflict, map[string]string{
				"error":  "cohort not open for enrollment",
				"status": apiErr.ClassStatus,
			})
		case http.StatusBadRequest:
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		case http.StatusUnauthorized:
			httpx.WriteJSON(w, http.StatusUnauthorized, map[string]string{"error": "authorization_required"})
		case http.StatusForbidden:
			httpx.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "forbidden"})
		default:
			httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "content unavailable"})
		}
		return
	}
	httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "content unavailable"})
}

func writeLearnReadError(w http.ResponseWriter, err error, message string) {
	var apiErr *learn.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusForbidden {
		httpx.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "admin required"})
		return
	}
	httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"error": message})
}
