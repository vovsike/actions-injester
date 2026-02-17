package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"time"

	"actions-injester/internal/store"
)

var workflows = []struct {
	name string
	repo string
}{
	{"build", "acme/platform"},
	{"test", "acme/platform"},
	{"deploy-prod", "acme/platform"},
	{"lint", "acme/platform"},
	{"build", "acme/frontend"},
	{"test", "acme/frontend"},
	{"deploy-staging", "acme/frontend"},
	{"security-scan", "acme/infra"},
}

var actors = []string{"vladimirk", "alice", "bob", "ci-bot"}
var branches = []string{"main", "develop", "feature/auth", "fix/login-bug", "release/v2"}

func main() {
	dbPath := flag.String("db", "./workflows.db", "path to SQLite database")
	clear := flag.Bool("clear", false, "truncate existing data before seeding")
	flag.Parse()

	s, err := store.NewSQLiteStore(*dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer s.Close()

	if *clear {
		if err := s.Truncate(); err != nil {
			log.Fatalf("Failed to clear data: %v", err)
		}
		fmt.Println("Cleared existing data")
	}

	now := time.Now().UTC()
	runID := int64(1000)
	count := 0

	for _, wf := range workflows {
		numRuns := 15 + rand.Intn(10) // 15-24 runs each
		for i := 0; i < numRuns; i++ {
			runID++
			startOffset := time.Duration(rand.Intn(30*24*60)) * time.Minute // within last 30 days
			startedAt := now.Add(-startOffset)

			durationS := 30 + rand.Intn(570) // 30s to 600s
			finishedAt := startedAt.Add(time.Duration(durationS) * time.Second)

			status := "success"
			if rand.Float64() < 0.15 { // ~15% failure rate
				status = "failure"
			}

			run := store.Run{
				RunID:        runID,
				WorkflowName: wf.name,
				Repository:   wf.repo,
				Status:       status,
				StartedAt:    startedAt,
				FinishedAt:   finishedAt,
				Ref:          branches[rand.Intn(len(branches))],
				Actor:        actors[rand.Intn(len(actors))],
				DurationS:    durationS,
			}

			if err := s.InsertRun(run); err != nil {
				log.Printf("Warning: failed to insert run %d: %v", runID, err)
				continue
			}
			count++
		}
	}

	fmt.Printf("Seeded %d runs across %d workflows\n", count, len(workflows))
}
