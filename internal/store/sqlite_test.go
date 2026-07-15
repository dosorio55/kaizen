package store

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kaizen/internal/improvement"
)

func tempStore(t *testing.T) (string, *Store) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "kaizen.db")
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	return path, s
}

func TestOpenCreatesSchema(t *testing.T) {
	path, s := tempStore(t)
	defer s.Close()

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("database file not created: %v", err)
	}

	var count int
	err := s.db.QueryRowContext(context.Background(), `
		SELECT count(*) FROM sqlite_master
		WHERE type = 'table' AND name = 'improvements'
	`).Scan(&count)
	if err != nil {
		t.Fatalf("query schema: %v", err)
	}
	if count != 1 {
		t.Errorf("improvements table not found")
	}
}

func TestOpenIdempotent(t *testing.T) {
	path, s := tempStore(t)
	if err := s.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	s2, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("reopen existing database: %v", err)
	}
	if err := s2.Close(); err != nil {
		t.Fatalf("close reopened store: %v", err)
	}
}

func TestCaptureDefaults(t *testing.T) {
	_, s := tempStore(t)
	defer s.Close()
	ctx := context.Background()

	item, err := s.Capture(ctx, improvement.Improvement{
		Observation: "observation",
		Desired:     "desired",
	})
	if err != nil {
		t.Fatalf("capture: %v", err)
	}
	if item.ID == 0 {
		t.Errorf("Capture did not set ID")
	}
	if item.Status != improvement.StatusPending {
		t.Errorf("status = %q, want %q", item.Status, improvement.StatusPending)
	}
	if item.CreatedAt.IsZero() {
		t.Errorf("Capture did not set CreatedAt")
	}
	if time.Since(item.CreatedAt) > time.Minute {
		t.Errorf("CreatedAt is too old: %v", item.CreatedAt)
	}
}

func TestCaptureAndRetrieveMetadata(t *testing.T) {
	_, s := tempStore(t)
	defer s.Close()
	ctx := context.Background()

	in := improvement.Improvement{
		Observation: "agent did X",
		Desired:     "should ask first",
		Context:     "during planning",
		Project:     "proj",
		Agent:       "planner",
		Session:     "sess-1",
		Tags:        []string{"b", "a"},
	}
	captured, err := s.Capture(ctx, in)
	if err != nil {
		t.Fatalf("capture: %v", err)
	}

	items, err := s.List(ctx, Filter{Limit: 10})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	got := items[0]
	if got.ID != captured.ID {
		t.Errorf("ID = %d, want %d", got.ID, captured.ID)
	}
	if got.Observation != in.Observation {
		t.Errorf("Observation = %q, want %q", got.Observation, in.Observation)
	}
	if got.Desired != in.Desired {
		t.Errorf("Desired = %q, want %q", got.Desired, in.Desired)
	}
	if got.Context != in.Context {
		t.Errorf("Context = %q, want %q", got.Context, in.Context)
	}
	if got.Project != in.Project {
		t.Errorf("Project = %q, want %q", got.Project, in.Project)
	}
	if got.Agent != in.Agent {
		t.Errorf("Agent = %q, want %q", got.Agent, in.Agent)
	}
	if got.Session != in.Session {
		t.Errorf("Session = %q, want %q", got.Session, in.Session)
	}
	if len(got.Tags) != 2 || got.Tags[0] != "b" || got.Tags[1] != "a" {
		t.Errorf("Tags = %v, want [b a]", got.Tags)
	}
}

func TestListFilters(t *testing.T) {
	_, s := tempStore(t)
	defer s.Close()
	ctx := context.Background()

	must := func(_ improvement.Improvement, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("capture: %v", err)
		}
	}

	must(s.Capture(ctx, improvement.Improvement{Observation: "a", Desired: "b", Project: "p1", Status: improvement.StatusPending}))
	must(s.Capture(ctx, improvement.Improvement{Observation: "c", Desired: "d", Project: "p2", Status: improvement.StatusPending}))
	must(s.Capture(ctx, improvement.Improvement{Observation: "e", Desired: "f", Project: "p1", Status: improvement.StatusApplied}))

	pending, err := s.List(ctx, Filter{Status: improvement.StatusPending, Limit: 10})
	if err != nil {
		t.Fatalf("list pending: %v", err)
	}
	if len(pending) != 2 {
		t.Errorf("pending count = %d, want 2", len(pending))
	}

	p1, err := s.List(ctx, Filter{Project: "p1", Limit: 10})
	if err != nil {
		t.Fatalf("list p1: %v", err)
	}
	if len(p1) != 2 {
		t.Errorf("p1 count = %d, want 2", len(p1))
	}

	appliedP1, err := s.List(ctx, Filter{Status: improvement.StatusApplied, Project: "p1", Limit: 10})
	if err != nil {
		t.Fatalf("list applied p1: %v", err)
	}
	if len(appliedP1) != 1 {
		t.Errorf("applied p1 count = %d, want 1", len(appliedP1))
	}

	limited, err := s.List(ctx, Filter{Limit: 2})
	if err != nil {
		t.Fatalf("list limited: %v", err)
	}
	if len(limited) != 2 {
		t.Errorf("limited count = %d, want 2", len(limited))
	}
}

func TestSearchCaseInsensitiveMultiTerm(t *testing.T) {
	_, s := tempStore(t)
	defer s.Close()
	ctx := context.Background()

	must := func(_ improvement.Improvement, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("capture: %v", err)
		}
	}

	must(s.Capture(ctx, improvement.Improvement{Observation: "Docker Compose DB", Desired: "Ask permission first"}))
	must(s.Capture(ctx, improvement.Improvement{Observation: "docker run", Desired: "warn first"}))
	must(s.Capture(ctx, improvement.Improvement{Observation: "other", Desired: "fix"}))

	items, err := s.Search(ctx, "DOCKER ask", Filter{Limit: 10})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d results, want 1", len(items))
	}
	if items[0].Observation != "Docker Compose DB" {
		t.Errorf("Observation = %q, want %q", items[0].Observation, "Docker Compose DB")
	}
}

func TestSearchProjectAndStatusFilters(t *testing.T) {
	_, s := tempStore(t)
	defer s.Close()
	ctx := context.Background()

	must := func(_ improvement.Improvement, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("capture: %v", err)
		}
	}

	must(s.Capture(ctx, improvement.Improvement{Observation: "bug", Desired: "fix", Project: "p1", Status: improvement.StatusPending}))
	must(s.Capture(ctx, improvement.Improvement{Observation: "bug", Desired: "fix", Project: "p2", Status: improvement.StatusPending}))
	must(s.Capture(ctx, improvement.Improvement{Observation: "bug", Desired: "fix", Project: "p1", Status: improvement.StatusApplied}))

	items, err := s.Search(ctx, "bug", Filter{Project: "p1", Status: improvement.StatusPending, Limit: 10})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d results, want 1", len(items))
	}
	if items[0].Project != "p1" || items[0].Status != improvement.StatusPending {
		t.Errorf("result = %+v, want p1 pending", items[0])
	}
}

func TestSearchEmptyResults(t *testing.T) {
	_, s := tempStore(t)
	defer s.Close()
	ctx := context.Background()

	if _, err := s.Capture(ctx, improvement.Improvement{Observation: "foo", Desired: "bar"}); err != nil {
		t.Fatalf("capture: %v", err)
	}

	items, err := s.Search(ctx, "nomatch", Filter{Limit: 10})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("got %d results, want 0", len(items))
	}
}

func TestSearchEmptyQuery(t *testing.T) {
	_, s := tempStore(t)
	defer s.Close()

	_, err := s.Search(context.Background(), "   ", Filter{Limit: 10})
	if err == nil {
		t.Errorf("expected error for empty query")
	}
}

func TestCaptureRequiresObservationAndDesired(t *testing.T) {
	_, s := tempStore(t)
	defer s.Close()
	ctx := context.Background()

	cases := []struct {
		name        string
		observation string
		desired     string
		wantErr     bool
	}{
		{"empty observation", "", "fix", true},
		{"whitespace observation", "   ", "fix", true},
		{"empty desired", "bug", "", true},
		{"whitespace desired", "bug", "  ", true},
		{"valid and trimmed", "  bug  ", "  fix  ", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			item, err := s.Capture(ctx, improvement.Improvement{
				Observation: tc.observation,
				Desired:     tc.desired,
			})
			if (err != nil) != tc.wantErr {
				t.Fatalf("Capture() error = %v, wantErr %v", err, tc.wantErr)
			}
			if err != nil {
				return
			}
			if item.Observation != "bug" || item.Desired != "fix" {
				t.Errorf("values not trimmed: observation=%q desired=%q", item.Observation, item.Desired)
			}
		})
	}
}

func TestNoDBArtifactsInCWD(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "kaizen.db")
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	entries, err := os.ReadDir(cwd)
	if err != nil {
		t.Fatalf("read cwd: %v", err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "kaizen.db") {
			t.Errorf("DB artifact created in cwd: %s", e.Name())
		}
	}
}
