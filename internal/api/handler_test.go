package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"actions-injester/internal/store"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostWorkflowStatus_Success(t *testing.T) {
	mock := &store.MockStore{}
	h := &Handler{Store: mock}

	body := WorkflowStatusRequest{
		RunID:        101,
		WorkflowName: "build",
		Repository:   "acme/app",
		Status:       "success",
		StartedAt:    "2026-02-14T09:00:00Z",
		FinishedAt:   "2026-02-14T09:04:12Z",
		Ref:          "main",
		Actor:        "testuser",
		DurationS:    252,
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/workflow-status", bytes.NewReader(b))
	w := httptest.NewRecorder()

	h.PostWorkflowStatus(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Len(t, mock.InsertRunCalls, 1)
	assert.Equal(t, int64(101), mock.InsertRunCalls[0].RunID)
}

func TestPostWorkflowStatus_ValidationErrors(t *testing.T) {
	mock := &store.MockStore{}
	h := &Handler{Store: mock}

	tests := []struct {
		name string
		body WorkflowStatusRequest
		want string
	}{
		{"missing run_id", WorkflowStatusRequest{WorkflowName: "x", Repository: "x", Status: "success", StartedAt: "2026-02-14T09:00:00Z", FinishedAt: "2026-02-14T09:00:00Z"}, "run_id is required"},
		{"missing workflow_name", WorkflowStatusRequest{RunID: 1, Repository: "x", Status: "success", StartedAt: "2026-02-14T09:00:00Z", FinishedAt: "2026-02-14T09:00:00Z"}, "workflow_name is required"},
		{"missing repository", WorkflowStatusRequest{RunID: 1, WorkflowName: "x", Status: "success", StartedAt: "2026-02-14T09:00:00Z", FinishedAt: "2026-02-14T09:00:00Z"}, "repository is required"},
		{"invalid status", WorkflowStatusRequest{RunID: 1, WorkflowName: "x", Repository: "x", Status: "bad", StartedAt: "2026-02-14T09:00:00Z", FinishedAt: "2026-02-14T09:00:00Z"}, "status must be"},
		{"bad started_at", WorkflowStatusRequest{RunID: 1, WorkflowName: "x", Repository: "x", Status: "success", StartedAt: "bad", FinishedAt: "2026-02-14T09:00:00Z"}, "started_at must be"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			b, _ := json.Marshal(tc.body)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/workflow-status", bytes.NewReader(b))
			w := httptest.NewRecorder()

			h.PostWorkflowStatus(w, req)

			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Contains(t, w.Body.String(), tc.want)
		})
	}
}

func TestPostWorkflowStatus_InvalidJSON(t *testing.T) {
	h := &Handler{Store: &store.MockStore{}}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/workflow-status", bytes.NewReader([]byte("not json")))
	w := httptest.NewRecorder()

	h.PostWorkflowStatus(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetDashboard_Success(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	mock := &store.MockStore{
		GetDashboardResult: []store.Workflow{
			{
				Name:       "build",
				Repository: "acme/app",
				Runs: []store.Run{
					{RunID: 1, Status: "success", StartedAt: now, FinishedAt: now.Add(3 * time.Minute), Ref: "main", Actor: "user", DurationS: 180},
				},
			},
		},
	}
	h := &Handler{Store: mock}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard?limit=5&repo=acme/app", nil)
	w := httptest.NewRecorder()

	h.GetDashboard(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Len(t, mock.GetDashboardCalls, 1)
	assert.Equal(t, 5, mock.GetDashboardCalls[0].Limit)
	assert.Equal(t, "acme/app", mock.GetDashboardCalls[0].Repo)

	var resp DashboardResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Len(t, resp.Workflows, 1)
	assert.Equal(t, "build", resp.Workflows[0].Name)
	assert.Len(t, resp.Workflows[0].Runs, 1)
}

func TestGetDashboard_DefaultLimit(t *testing.T) {
	mock := &store.MockStore{GetDashboardResult: []store.Workflow{}}
	h := &Handler{Store: mock}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil)
	w := httptest.NewRecorder()

	h.GetDashboard(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 12, mock.GetDashboardCalls[0].Limit)
}

func TestGetRuns_Success(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	mock := &store.MockStore{
		GetRunsResult: []store.Run{
			{ID: 1, RunID: 10, WorkflowName: "build", Repository: "acme/app", Status: "success", StartedAt: now, FinishedAt: now.Add(time.Minute), Ref: "main", Actor: "user", DurationS: 60},
		},
	}
	h := &Handler{Store: mock}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/runs?status=success&workflow=build&repo=acme/app&limit=50&offset=10", nil)
	w := httptest.NewRecorder()

	h.GetRuns(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	require.Len(t, mock.GetRunsCalls, 1)
	f := mock.GetRunsCalls[0]
	assert.Equal(t, "success", f.Status)
	assert.Equal(t, "build", f.Workflow)
	assert.Equal(t, "acme/app", f.Repo)
	assert.Equal(t, 50, f.Limit)
	assert.Equal(t, 10, f.Offset)

	var runs []RunResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&runs))
	assert.Len(t, runs, 1)
}

// Integration tests — use real SQLite

func TestIntegration_PostAndGetDashboard(t *testing.T) {
	s, err := store.NewSQLiteStore(":memory:")
	require.NoError(t, err)
	defer s.Close()

	router := NewRouter(s, "test-token")

	// POST a workflow run
	body := WorkflowStatusRequest{
		RunID:        201,
		WorkflowName: "deploy",
		Repository:   "acme/platform",
		Status:       "success",
		StartedAt:    "2026-02-14T09:00:00Z",
		FinishedAt:   "2026-02-14T09:04:12Z",
		Ref:          "main",
		Actor:        "vladimirk",
		DurationS:    252,
	}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/workflow-status", bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer test-token")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	// GET dashboard
	req = httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var resp DashboardResponse
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	require.Len(t, resp.Workflows, 1)
	assert.Equal(t, "deploy", resp.Workflows[0].Name)
	assert.Equal(t, int64(201), resp.Workflows[0].Runs[0].RunID)
}

func TestIntegration_PostRequiresAuth(t *testing.T) {
	s, err := store.NewSQLiteStore(":memory:")
	require.NoError(t, err)
	defer s.Close()

	router := NewRouter(s, "secret")

	body := `{"run_id":1,"workflow_name":"x","repository":"x","status":"success","started_at":"2026-02-14T09:00:00Z","finished_at":"2026-02-14T09:00:00Z"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/workflow-status", bytes.NewReader([]byte(body)))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
