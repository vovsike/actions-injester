package store

import "sync"

// MockStore implements Store for testing. It records calls and returns preconfigured results.
type MockStore struct {
	mu sync.Mutex

	InsertRunCalls []Run
	InsertRunErr   error

	GetDashboardResult []Workflow
	GetDashboardErr    error
	GetDashboardCalls  []struct {
		Limit int
		Repo  string
	}

	GetRunsResult []Run
	GetRunsErr    error
	GetRunsCalls  []RunFilters
}

func (m *MockStore) InsertRun(r Run) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.InsertRunCalls = append(m.InsertRunCalls, r)
	return m.InsertRunErr
}

func (m *MockStore) GetDashboard(limit int, repo string) ([]Workflow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.GetDashboardCalls = append(m.GetDashboardCalls, struct {
		Limit int
		Repo  string
	}{limit, repo})
	return m.GetDashboardResult, m.GetDashboardErr
}

func (m *MockStore) GetRuns(filters RunFilters) ([]Run, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.GetRunsCalls = append(m.GetRunsCalls, filters)
	return m.GetRunsResult, m.GetRunsErr
}

func (m *MockStore) Close() error {
	return nil
}
