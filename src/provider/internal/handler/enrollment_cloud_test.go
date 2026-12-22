package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/quanttide/qtclass-provider/internal/learn"
	"github.com/quanttide/quanttide-auth-toolkit/packages/go/pkg/identity"
)

func assertHTTPStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("status = %d, want %d; body = %s", w.Code, want, w.Body.String())
	}
}

func newCloudEnrollMux(t *testing.T) http.Handler {
	t.Helper()
	// 身份云 mock
	authMux := http.NewServeMux()
	authMux.HandleFunc("GET /userinfo", func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		switch token {
		case testAdminToken:
			_, _ = w.Write([]byte(`{"sub":"sub-admin","username":"admin","role":"admin"}`))
		case testUserToken:
			_, _ = w.Write([]byte(`{"sub":"sub-user","username":"alice"}`))
		default:
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_token"}`))
		}
	})
	authUp := httptest.NewServer(authMux)
	t.Cleanup(authUp.Close)

	// 学习云 mock
	learnMux := http.NewServeMux()
	learnMux.HandleFunc("POST /classes/{id}/enrollments", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		token := r.Header.Get("Authorization")
		if token == "" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"authorization_required"}`))
			return
		}
		if id == "no-such" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"class not found"}`))
			return
		}
		if id == "running-1" {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"error":"class not open for enrollment","status":"running"}`))
			return
		}
		if id == "second-1" {
			_, _ = w.Write([]byte(`{"enrollment":{"class_id":"second-1","learner_id":"lea-1","username":"alice","created_at":"2026-01-02T00:00:00Z"},"created":false}`))
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"enrollment":{"class_id":"recruiting-1","learner_id":"lea-1","username":"alice","created_at":"2026-01-01T00:00:00Z"},"created":true}`))
	})
	learnMux.HandleFunc("GET /enrollments", func(w http.ResponseWriter, r *http.Request) {
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if token == testAdminToken {
			if r.URL.Query().Get("class_id") == "second-1" {
				_, _ = w.Write([]byte(`{"enrollments":[],"counts":{"recruiting-1":2}}`))
				return
			}
			_, _ = w.Write([]byte(`{"enrollments":[{"class_id":"recruiting-1","learner_id":"lea-1","username":"alice","created_at":"2026-01-01T00:00:00Z"},{"class_id":"recruiting-1","learner_id":"lea-2","username":"bob","created_at":"2026-01-02T00:00:00Z"}],"counts":{"recruiting-1":2}}`))
			return
		}
		_, _ = w.Write([]byte(`{"enrollments":[{"class_id":"recruiting-1","learner_id":"lea-1","username":"alice","created_at":"2026-01-01T00:00:00Z"}]}`))
	})
	learnMux.HandleFunc("GET /learners", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"id":"lea-1","user_id":"sub-user"},{"id":"lea-2","user_id":"sub-2"}]`))
	})
	learnUp := httptest.NewServer(learnMux)
	t.Cleanup(learnUp.Close)

	h := NewCloudEnrollmentHandler(identity.New(authUp.URL), learn.New(learnUp.URL))
	mux := http.NewServeMux()
	mux.Handle("POST /enroll", testMiddleware(http.HandlerFunc(h.Enroll)))
	mux.Handle("GET /enrollments", testMiddleware(http.HandlerFunc(h.List)))
	mux.Handle("GET /admin/enrollments", testMiddleware(http.HandlerFunc(h.AdminList)))
	return mux
}

func TestCloudEnrollAndList(t *testing.T) {
	mux := newCloudEnrollMux(t)

	w := doEnroll(t, mux, "recruiting-1", "Bearer user-token")
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	var resp enrollResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.Created || resp.Enrollment.Subject != "sub-user" || resp.Enrollment.CohortID != "recruiting-1" || resp.Enrollment.Username != "alice" {
		t.Fatalf("resp = %+v", resp)
	}
	if resp.Enrollment.CreatedAt.IsZero() {
		t.Fatalf("createdAt not mapped: %+v", resp.Enrollment)
	}

	w = doEnroll(t, mux, "second-1", "Bearer user-token")
	if w.Code != http.StatusOK {
		t.Fatalf("repeat status = %d, body = %s", w.Code, w.Body.String())
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || resp.Created {
		t.Fatalf("repeat resp = %+v, err=%v", resp, err)
	}

	assertHTTPStatus(t, doEnroll(t, mux, "recruiting-1", ""), 401)
	assertHTTPStatus(t, doEnroll(t, mux, "no-such", "Bearer user-token"), 404)
	w = doEnroll(t, mux, "running-1", "Bearer user-token")
	assertHTTPStatus(t, w, 409)
	if !strings.Contains(w.Body.String(), `"status":"running"`) {
		t.Fatalf("conflict body = %s", w.Body.String())
	}

	req := httptest.NewRequest(http.MethodGet, "/enrollments", nil)
	req.Header.Set("Authorization", testAuthorization("Bearer user-token"))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	assertHTTPStatus(t, rec, 200)
	var list listResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Enrollments) != 1 || list.Enrollments[0].CohortID != "recruiting-1" || list.Enrollments[0].Subject != "sub-user" {
		t.Fatalf("list = %+v", list)
	}
}

func TestCloudAdminList(t *testing.T) {
	mux := newCloudEnrollMux(t)

	assertHTTPStatus(t, doAdminCall(t, mux, "/admin/enrollments", ""), 401)
	assertHTTPStatus(t, doAdminCall(t, mux, "/admin/enrollments", "Bearer user-token"), 403)

	rec := doAdminCall(t, mux, "/admin/enrollments", "Bearer admin-token")
	assertHTTPStatus(t, rec, 200)
	var resp adminListResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Enrollments) != 2 || resp.Counts["recruiting-1"] != 2 {
		t.Fatalf("resp = %+v", resp)
	}
	if resp.Enrollments[0].Subject != "sub-user" || resp.Enrollments[1].Subject != "sub-2" {
		t.Fatalf("subjects = %+v", resp.Enrollments)
	}

	rec = doAdminCall(t, mux, "/admin/enrollments?cohortId=second-1", "Bearer admin-token")
	assertHTTPStatus(t, rec, 200)
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Enrollments) != 0 || resp.Counts["recruiting-1"] != 2 {
		t.Fatalf("filtered = %+v", resp)
	}
}

func doEnroll(t *testing.T, h http.Handler, cohortID, authorization string) *httptest.ResponseRecorder {
	t.Helper()
	body := `{"cohortId":"` + cohortID + `"}`
	req := httptest.NewRequest(http.MethodPost, "/enroll", strings.NewReader(body))
	if authorization != "" {
		req.Header.Set("Authorization", testAuthorization(authorization))
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func doAdminCall(t *testing.T, h http.Handler, path, authorization string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if authorization != "" {
		req.Header.Set("Authorization", testAuthorization(authorization))
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}
