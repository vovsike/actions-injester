package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"actions-injester/internal/store"
)

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	Store store.Store
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, ErrorResponse{Error: msg})
}

// PostWorkflowStatus handles POST /api/v1/workflow-status.
func (h *Handler) PostWorkflowStatus(w http.ResponseWriter, r *http.Request) {
	var req WorkflowStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.RunID == 0 {
		writeError(w, http.StatusBadRequest, "run_id is required")
		return
	}
	if req.WorkflowName == "" {
		writeError(w, http.StatusBadRequest, "workflow_name is required")
		return
	}
	if req.Repository == "" {
		writeError(w, http.StatusBadRequest, "repository is required")
		return
	}
	if req.Status != "success" && req.Status != "failure" {
		writeError(w, http.StatusBadRequest, "status must be 'success' or 'failure'")
		return
	}

	startedAt, err := time.Parse(time.RFC3339, req.StartedAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "started_at must be RFC3339 format")
		return
	}
	finishedAt, err := time.Parse(time.RFC3339, req.FinishedAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, "finished_at must be RFC3339 format")
		return
	}

	run := store.Run{
		RunID:        req.RunID,
		WorkflowName: req.WorkflowName,
		Repository:   req.Repository,
		Status:       req.Status,
		StartedAt:    startedAt,
		FinishedAt:   finishedAt,
		Ref:          req.Ref,
		Actor:        req.Actor,
		DurationS:    req.DurationS,
	}

	if err := h.Store.InsertRun(run); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to store run")
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// GetDashboard handles GET /api/v1/dashboard.
func (h *Handler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	limit := 12
	if limitStr != "" {
		if v, err := strconv.Atoi(limitStr); err == nil && v > 0 {
			limit = v
		}
	}

	repo := r.URL.Query().Get("repo")

	workflows, err := h.Store.GetDashboard(limit, repo)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch dashboard")
		return
	}

	resp := DashboardResponse{
		Workflows: make([]DashboardWorkflowResponse, 0, len(workflows)),
	}
	for _, wf := range workflows {
		runs := make([]DashboardRunResponse, 0, len(wf.Runs))
		for _, r := range wf.Runs {
			runs = append(runs, DashboardRunResponse{
				RunID:      r.RunID,
				Status:     r.Status,
				StartedAt:  r.StartedAt.UTC().Format(time.RFC3339),
				FinishedAt: r.FinishedAt.UTC().Format(time.RFC3339),
				Ref:        r.Ref,
				Actor:      r.Actor,
				DurationS:  r.DurationS,
				HTMLURL:    fmt.Sprintf("https://github.com/%s/actions/runs/%d", wf.Repository, r.RunID),
			})
		}
		resp.Workflows = append(resp.Workflows, DashboardWorkflowResponse{
			Name:       wf.Name,
			Repository: wf.Repository,
			Runs:       runs,
		})
	}

	writeJSON(w, http.StatusOK, resp)
}

// GetRuns handles GET /api/v1/runs.
func (h *Handler) GetRuns(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit := 100
	if v, err := strconv.Atoi(q.Get("limit")); err == nil && v > 0 {
		limit = v
	}
	offset := 0
	if v, err := strconv.Atoi(q.Get("offset")); err == nil && v >= 0 {
		offset = v
	}

	filters := store.RunFilters{
		Status:   q.Get("status"),
		Workflow: q.Get("workflow"),
		Repo:     q.Get("repo"),
		Limit:    limit,
		Offset:   offset,
	}

	runs, err := h.Store.GetRuns(filters)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to fetch runs")
		return
	}

	result := make([]RunResponse, 0, len(runs))
	for _, r := range runs {
		result = append(result, RunResponse{
			ID:           r.ID,
			RunID:        r.RunID,
			WorkflowName: r.WorkflowName,
			Repository:   r.Repository,
			Status:       r.Status,
			StartedAt:    r.StartedAt.UTC().Format(time.RFC3339),
			FinishedAt:   r.FinishedAt.UTC().Format(time.RFC3339),
			Ref:          r.Ref,
			Actor:        r.Actor,
			DurationS:    r.DurationS,
			HTMLURL:      fmt.Sprintf("https://github.com/%s/actions/runs/%d", r.Repository, r.RunID),
		})
	}

	writeJSON(w, http.StatusOK, result)
}

func (h *Handler) GetHealthz(w http.ResponseWriter, r *http.Request) {

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
