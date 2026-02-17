package store

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestStore(t *testing.T) *SQLiteStore {
	t.Helper()
	s, err := NewSQLiteStore(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { s.Close() })
	return s
}

func makeRun(runID int64, workflow, repo, status string, startedAt time.Time) Run {
	return Run{
		RunID:        runID,
		WorkflowName: workflow,
		Repository:   repo,
		Status:       status,
		StartedAt:    startedAt,
		FinishedAt:   startedAt.Add(3 * time.Minute),
		Ref:          "main",
		Actor:        "testuser",
		DurationS:    180,
	}
}

func TestInsertAndGetRuns(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := makeRun(1, "build", "acme/app", "success", now)
	require.NoError(t, s.InsertRun(r))

	runs, err := s.GetRuns(RunFilters{})
	require.NoError(t, err)
	assert.Len(t, runs, 1)
	assert.Equal(t, int64(1), runs[0].RunID)
	assert.Equal(t, "build", runs[0].WorkflowName)
	assert.Equal(t, "success", runs[0].Status)
}

func TestDuplicateInsertIgnored(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := makeRun(42, "deploy", "acme/app", "success", now)
	require.NoError(t, s.InsertRun(r))
	require.NoError(t, s.InsertRun(r)) // duplicate — should not error

	runs, err := s.GetRuns(RunFilters{})
	require.NoError(t, err)
	assert.Len(t, runs, 1)
}

func TestGetDashboardGrouping(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC().Truncate(time.Second)

	// Two workflows, each with 2 runs
	require.NoError(t, s.InsertRun(makeRun(1, "build", "acme/app", "success", now.Add(-4*time.Hour))))
	require.NoError(t, s.InsertRun(makeRun(2, "build", "acme/app", "failure", now.Add(-3*time.Hour))))
	require.NoError(t, s.InsertRun(makeRun(3, "test", "acme/app", "success", now.Add(-2*time.Hour))))
	require.NoError(t, s.InsertRun(makeRun(4, "test", "acme/app", "success", now.Add(-1*time.Hour))))

	workflows, err := s.GetDashboard(12, "")
	require.NoError(t, err)
	assert.Len(t, workflows, 2)

	// Runs should be ordered oldest→newest (ASC)
	assert.Equal(t, "build", workflows[0].Name)
	assert.Len(t, workflows[0].Runs, 2)
	assert.Equal(t, int64(1), workflows[0].Runs[0].RunID)
	assert.Equal(t, int64(2), workflows[0].Runs[1].RunID)

	assert.Equal(t, "test", workflows[1].Name)
	assert.Len(t, workflows[1].Runs, 2)
}

func TestGetDashboardLimit(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC().Truncate(time.Second)

	for i := 0; i < 5; i++ {
		require.NoError(t, s.InsertRun(makeRun(int64(i+1), "build", "acme/app", "success", now.Add(time.Duration(-5+i)*time.Hour))))
	}

	workflows, err := s.GetDashboard(3, "")
	require.NoError(t, err)
	require.Len(t, workflows, 1)
	assert.Len(t, workflows[0].Runs, 3)
	// Should be the 3 most recent, ordered oldest first
	assert.Equal(t, int64(3), workflows[0].Runs[0].RunID)
	assert.Equal(t, int64(5), workflows[0].Runs[2].RunID)
}

func TestGetDashboardRepoFilter(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC().Truncate(time.Second)

	require.NoError(t, s.InsertRun(makeRun(1, "build", "acme/app", "success", now)))
	require.NoError(t, s.InsertRun(makeRun(2, "build", "other/repo", "success", now)))

	workflows, err := s.GetDashboard(12, "acme/app")
	require.NoError(t, err)
	assert.Len(t, workflows, 1)
	assert.Equal(t, "acme/app", workflows[0].Repository)
}

func TestGetRunsFilters(t *testing.T) {
	s := newTestStore(t)
	now := time.Now().UTC().Truncate(time.Second)

	require.NoError(t, s.InsertRun(makeRun(1, "build", "acme/app", "success", now.Add(-2*time.Hour))))
	require.NoError(t, s.InsertRun(makeRun(2, "build", "acme/app", "failure", now.Add(-1*time.Hour))))
	require.NoError(t, s.InsertRun(makeRun(3, "test", "acme/app", "success", now)))

	// Filter by status
	runs, err := s.GetRuns(RunFilters{Status: "failure"})
	require.NoError(t, err)
	assert.Len(t, runs, 1)
	assert.Equal(t, int64(2), runs[0].RunID)

	// Filter by workflow
	runs, err = s.GetRuns(RunFilters{Workflow: "test"})
	require.NoError(t, err)
	assert.Len(t, runs, 1)

	// Limit and offset
	runs, err = s.GetRuns(RunFilters{Limit: 1, Offset: 1})
	require.NoError(t, err)
	assert.Len(t, runs, 1)
	assert.Equal(t, int64(2), runs[0].RunID) // second most recent
}
