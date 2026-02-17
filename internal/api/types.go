package api

// WorkflowStatusRequest is the body for POST /api/v1/workflow-status.
type WorkflowStatusRequest struct {
	RunID        int64  `json:"run_id"`
	WorkflowName string `json:"workflow_name"`
	Repository   string `json:"repository"`
	Status       string `json:"status"`
	StartedAt    string `json:"started_at"`
	FinishedAt   string `json:"finished_at"`
	Ref          string `json:"ref"`
	Actor        string `json:"actor"`
	DurationS    int    `json:"duration_s"`
}

// DashboardRunResponse is a single run in the dashboard response.
type DashboardRunResponse struct {
	RunID      int64  `json:"run_id"`
	Status     string `json:"status"`
	StartedAt  string `json:"started_at"`
	FinishedAt string `json:"finished_at"`
	Ref        string `json:"ref"`
	Actor      string `json:"actor"`
	DurationS  int    `json:"duration_s"`
	HTMLURL    string `json:"html_url"`
}

// DashboardWorkflowResponse is a workflow in the dashboard response.
type DashboardWorkflowResponse struct {
	Name       string                 `json:"name"`
	Repository string                 `json:"repository"`
	Runs       []DashboardRunResponse `json:"runs"`
}

// DashboardResponse is the top-level dashboard response.
type DashboardResponse struct {
	Workflows []DashboardWorkflowResponse `json:"workflows"`
}

// RunResponse is a single run in the runs list response.
type RunResponse struct {
	ID           int64  `json:"id"`
	RunID        int64  `json:"run_id"`
	WorkflowName string `json:"workflow_name"`
	Repository   string `json:"repository"`
	Status       string `json:"status"`
	StartedAt    string `json:"started_at"`
	FinishedAt   string `json:"finished_at"`
	Ref          string `json:"ref"`
	Actor        string `json:"actor"`
	DurationS    int    `json:"duration_s"`
	HTMLURL      string `json:"html_url"`
}

// ErrorResponse is returned on validation errors.
type ErrorResponse struct {
	Error string `json:"error"`
}
