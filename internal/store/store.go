package store

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// Run represents a single workflow run record.
type Run struct {
	ID           int64     `json:"id"`
	RunID        int64     `json:"run_id"`
	WorkflowName string   `json:"workflow_name"`
	Repository   string   `json:"repository"`
	Status       string   `json:"status"`
	StartedAt    time.Time `json:"started_at"`
	FinishedAt   time.Time `json:"finished_at"`
	Ref          string   `json:"ref"`
	Actor        string   `json:"actor"`
	DurationS    int      `json:"duration_s"`
	CreatedAt    time.Time `json:"created_at"`
}

// Workflow groups a workflow's metadata with its recent runs.
type Workflow struct {
	Name       string `json:"name"`
	Repository string `json:"repository"`
	Runs       []Run  `json:"runs"`
}

// RunFilters holds query parameters for filtering runs.
type RunFilters struct {
	Status   string
	Workflow string
	Repo     string
	Limit    int
	Offset   int
}

// Store defines the data access interface.
type Store interface {
	InsertRun(r Run) error
	GetDashboard(limit int, repo string) ([]Workflow, error)
	GetRuns(filters RunFilters) ([]Run, error)
	Close() error
}

const schema = `
CREATE TABLE IF NOT EXISTS workflow_runs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	run_id INTEGER NOT NULL,
	workflow_name TEXT NOT NULL,
	repository TEXT NOT NULL,
	status TEXT NOT NULL CHECK(status IN ('success', 'failure')),
	started_at DATETIME NOT NULL,
	finished_at DATETIME NOT NULL,
	ref TEXT NOT NULL,
	actor TEXT NOT NULL,
	duration_s INTEGER NOT NULL,
	html_url TEXT NOT NULL DEFAULT '',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE(run_id, repository)
);

CREATE INDEX IF NOT EXISTS idx_workflow_runs_dashboard
	ON workflow_runs(workflow_name, repository, started_at DESC);

CREATE INDEX IF NOT EXISTS idx_workflow_runs_repo
	ON workflow_runs(repository);
`

// SQLiteStore implements Store using SQLite.
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore opens (or creates) a SQLite database and applies the schema.
func NewSQLiteStore(dsn string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	return &SQLiteStore{db: db}, nil
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

// Truncate deletes all rows from the workflow_runs table.
func (s *SQLiteStore) Truncate() error {
	_, err := s.db.Exec("DELETE FROM workflow_runs")
	return err
}

// scanRun scans a single row into a Run, parsing time strings.
func scanRun(scanner interface{ Scan(...any) error }) (Run, error) {
	var r Run
	var startedAt, finishedAt, createdAt string
	err := scanner.Scan(
		&r.ID, &r.RunID, &r.WorkflowName, &r.Repository, &r.Status,
		&startedAt, &finishedAt, &r.Ref, &r.Actor, &r.DurationS, &createdAt,
	)
	if err != nil {
		return Run{}, err
	}
	r.StartedAt, _ = time.Parse(time.RFC3339, startedAt)
	r.FinishedAt, _ = time.Parse(time.RFC3339, finishedAt)
	r.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return r, nil
}

// InsertRun inserts a run record. Duplicate (run_id, repository) pairs are silently ignored.
func (s *SQLiteStore) InsertRun(r Run) error {
	_, err := s.db.Exec(`
		INSERT OR IGNORE INTO workflow_runs
			(run_id, workflow_name, repository, status, started_at, finished_at, ref, actor, duration_s, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.RunID, r.WorkflowName, r.Repository, r.Status,
		r.StartedAt.UTC().Format(time.RFC3339),
		r.FinishedAt.UTC().Format(time.RFC3339),
		r.Ref, r.Actor, r.DurationS,
		time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

// GetDashboard returns workflows with their last N runs, optionally filtered by repo.
func (s *SQLiteStore) GetDashboard(limit int, repo string) ([]Workflow, error) {
	if limit <= 0 {
		limit = 12
	}

	query := `
		WITH ranked AS (
			SELECT *,
				ROW_NUMBER() OVER (
					PARTITION BY workflow_name, repository
					ORDER BY started_at DESC
				) AS rn
			FROM workflow_runs
			WHERE (? = '' OR repository = ?)
		)
		SELECT id, run_id, workflow_name, repository, status,
			started_at, finished_at, ref, actor, duration_s, created_at
		FROM ranked
		WHERE rn <= ?
		ORDER BY workflow_name, repository, started_at ASC
	`

	rows, err := s.db.Query(query, repo, repo, limit)
	if err != nil {
		return nil, fmt.Errorf("query dashboard: %w", err)
	}
	defer rows.Close()

	workflowMap := map[string]*Workflow{}
	var order []string

	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}

		key := r.WorkflowName + "|" + r.Repository
		if _, ok := workflowMap[key]; !ok {
			workflowMap[key] = &Workflow{
				Name:       r.WorkflowName,
				Repository: r.Repository,
				Runs:       []Run{},
			}
			order = append(order, key)
		}
		workflowMap[key].Runs = append(workflowMap[key].Runs, r)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rows: %w", err)
	}

	workflows := make([]Workflow, 0, len(order))
	for _, key := range order {
		workflows = append(workflows, *workflowMap[key])
	}
	return workflows, nil
}

// GetRuns returns runs matching the given filters.
func (s *SQLiteStore) GetRuns(filters RunFilters) ([]Run, error) {
	if filters.Limit <= 0 {
		filters.Limit = 100
	}

	query := `
		SELECT id, run_id, workflow_name, repository, status,
			started_at, finished_at, ref, actor, duration_s, created_at
		FROM workflow_runs
		WHERE (? = '' OR status = ?)
		  AND (? = '' OR workflow_name = ?)
		  AND (? = '' OR repository = ?)
		ORDER BY started_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := s.db.Query(query,
		filters.Status, filters.Status,
		filters.Workflow, filters.Workflow,
		filters.Repo, filters.Repo,
		filters.Limit, filters.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf("query runs: %w", err)
	}
	defer rows.Close()

	var runs []Run
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, fmt.Errorf("scan row: %w", err)
		}
		runs = append(runs, r)
	}
	return runs, rows.Err()
}
