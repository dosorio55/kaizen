package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kaizen/internal/improvement"
	"kaizen/internal/store"
)

func testDB(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("KAIZEN_DB", filepath.Join(dir, "kaizen.db"))
}

func TestRunNoCommand(t *testing.T) {
	var out, errOut bytes.Buffer
	err := Run(context.Background(), []string{}, &out, &errOut)
	if err == nil {
		t.Fatal("expected error for missing command")
	}
	if !strings.Contains(errOut.String(), "Usage:") {
		t.Errorf("stderr does not contain usage: %q", errOut.String())
	}
}

func TestCaptureRequiredArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"missing observation", []string{"capture", "--desired", "fix"}},
		{"missing desired", []string{"capture", "--observation", "bug"}},
		{"both missing", []string{"capture"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			testDB(t)
			var out, errOut bytes.Buffer
			err := Run(context.Background(), tc.args, &out, &errOut)
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestCaptureDefaultProjectAndStatus(t *testing.T) {
	testDB(t)

	dir := t.TempDir()
	t.Chdir(dir)

	var out bytes.Buffer
	err := Run(context.Background(), []string{
		"capture",
		"--observation", "agent did X",
		"--desired", "ask first",
		"-json",
	}, &out, io.Discard)
	if err != nil {
		t.Fatalf("capture: %v", err)
	}

	var item improvement.Improvement
	if err := json.Unmarshal(out.Bytes(), &item); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if item.ID == 0 {
		t.Errorf("ID not set")
	}
	if item.Status != improvement.StatusPending {
		t.Errorf("status = %q, want %q", item.Status, improvement.StatusPending)
	}
	if item.Project != dir {
		t.Errorf("project = %q, want %q", item.Project, dir)
	}
}

func TestCaptureExplicitProjectAndTags(t *testing.T) {
	testDB(t)

	var out bytes.Buffer
	err := Run(context.Background(), []string{
		"capture",
		"--observation", "agent did X",
		"--desired", "ask first",
		"--project", "myproject",
		"--tags", "docker, permission ,docker",
		"-json",
	}, &out, io.Discard)
	if err != nil {
		t.Fatalf("capture: %v", err)
	}

	var item improvement.Improvement
	if err := json.Unmarshal(out.Bytes(), &item); err != nil {
		t.Fatalf("unmarshal output: %v", err)
	}
	if item.Project != "myproject" {
		t.Errorf("project = %q, want %q", item.Project, "myproject")
	}
	if len(item.Tags) != 2 || item.Tags[0] != "docker" || item.Tags[1] != "permission" {
		t.Errorf("tags = %v, want [docker permission]", item.Tags)
	}
}

func TestListDefaultPendingOnly(t *testing.T) {
	testDB(t)
	ctx := context.Background()

	if err := Run(ctx, []string{"capture", "--observation", "a", "--desired", "b"}, io.Discard, io.Discard); err != nil {
		t.Fatalf("capture 1: %v", err)
	}
	if err := Run(ctx, []string{"capture", "--observation", "c", "--desired", "d"}, io.Discard, io.Discard); err != nil {
		t.Fatalf("capture 2: %v", err)
	}

	db, err := store.Open(ctx, os.Getenv("KAIZEN_DB"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	if _, err := db.Capture(ctx, improvement.Improvement{
		Observation: "e",
		Desired:     "f",
		Status:      improvement.StatusApplied,
	}); err != nil {
		t.Fatalf("capture applied: %v", err)
	}
	db.Close()

	var out bytes.Buffer
	if err := Run(ctx, []string{"list", "-json"}, &out, io.Discard); err != nil {
		t.Fatalf("list: %v", err)
	}

	var result struct {
		Improvements []improvement.Improvement `json:"improvements"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(result.Improvements) != 2 {
		t.Fatalf("got %d items, want 2", len(result.Improvements))
	}
	for _, it := range result.Improvements {
		if it.Status != improvement.StatusPending {
			t.Errorf("item %d status = %q, want pending", it.ID, it.Status)
		}
	}
}

func TestListFilters(t *testing.T) {
	testDB(t)
	ctx := context.Background()

	if err := Run(ctx, []string{"capture", "--observation", "a", "--desired", "b", "--project", "p1"}, io.Discard, io.Discard); err != nil {
		t.Fatalf("capture p1: %v", err)
	}
	if err := Run(ctx, []string{"capture", "--observation", "c", "--desired", "d", "--project", "p2"}, io.Discard, io.Discard); err != nil {
		t.Fatalf("capture p2: %v", err)
	}

	var out bytes.Buffer
	if err := Run(ctx, []string{"list", "--project", "p1", "-json", "-limit", "1"}, &out, io.Discard); err != nil {
		t.Fatalf("list: %v", err)
	}

	var result struct {
		Improvements []improvement.Improvement `json:"improvements"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(result.Improvements) != 1 {
		t.Fatalf("got %d items, want 1", len(result.Improvements))
	}
	if result.Improvements[0].Project != "p1" {
		t.Errorf("project = %q, want p1", result.Improvements[0].Project)
	}
}

func TestListEmptyResults(t *testing.T) {
	testDB(t)

	var out bytes.Buffer
	if err := Run(context.Background(), []string{"list"}, &out, io.Discard); err != nil {
		t.Fatalf("list: %v", err)
	}
	if !strings.Contains(out.String(), "No improvements found.") {
		t.Errorf("output = %q, want empty message", out.String())
	}
}

func TestListUnknownStatus(t *testing.T) {
	testDB(t)

	var out, errOut bytes.Buffer
	err := Run(context.Background(), []string{"list", "--status", "bad"}, &out, &errOut)
	if err == nil {
		t.Fatal("expected error for unknown status")
	}
}

func TestSearchRequiredQuery(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"missing query", []string{"search"}},
		{"empty query", []string{"search", "   "}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			testDB(t)
			var out, errOut bytes.Buffer
			err := Run(context.Background(), tc.args, &out, &errOut)
			if err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestSearchCaseInsensitiveMultiTerm(t *testing.T) {
	testDB(t)
	ctx := context.Background()

	if err := Run(ctx, []string{"capture", "--observation", "Docker Compose", "--desired", "Ask permission", "--tags", "docker,perm"}, io.Discard, io.Discard); err != nil {
		t.Fatalf("capture 1: %v", err)
	}
	if err := Run(ctx, []string{"capture", "--observation", "docker run", "--desired", "warn", "--tags", "docker"}, io.Discard, io.Discard); err != nil {
		t.Fatalf("capture 2: %v", err)
	}
	if err := Run(ctx, []string{"capture", "--observation", "other", "--desired", "fix"}, io.Discard, io.Discard); err != nil {
		t.Fatalf("capture 3: %v", err)
	}

	var out bytes.Buffer
	if err := Run(ctx, []string{"search", "-json", "DOCKER ask"}, &out, io.Discard); err != nil {
		t.Fatalf("search: %v", err)
	}

	var result struct {
		Improvements []improvement.Improvement `json:"improvements"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(result.Improvements) != 1 {
		t.Fatalf("got %d results, want 1", len(result.Improvements))
	}
	if result.Improvements[0].Observation != "Docker Compose" {
		t.Errorf("Observation = %q, want %q", result.Improvements[0].Observation, "Docker Compose")
	}
}

func TestSearchProjectAndStatusFilters(t *testing.T) {
	testDB(t)
	ctx := context.Background()

	if err := Run(ctx, []string{"capture", "--observation", "bug", "--desired", "fix", "--project", "p1", "--tags", "a"}, io.Discard, io.Discard); err != nil {
		t.Fatalf("capture pending: %v", err)
	}

	db, err := store.Open(ctx, os.Getenv("KAIZEN_DB"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	if _, err := db.Capture(ctx, improvement.Improvement{
		Observation: "bug",
		Desired:     "fix",
		Project:     "p1",
		Status:      improvement.StatusApplied,
	}); err != nil {
		t.Fatalf("capture applied: %v", err)
	}
	db.Close()

	var out bytes.Buffer
	if err := Run(ctx, []string{"search", "-json", "--project", "p1", "--status", "aplicada", "bug"}, &out, io.Discard); err != nil {
		t.Fatalf("search: %v", err)
	}

	var result struct {
		Improvements []improvement.Improvement `json:"improvements"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(result.Improvements) != 1 {
		t.Fatalf("got %d results, want 1", len(result.Improvements))
	}
	if result.Improvements[0].Status != improvement.StatusApplied {
		t.Errorf("status = %q, want %q", result.Improvements[0].Status, improvement.StatusApplied)
	}
}

func TestSearchEmptyResults(t *testing.T) {
	testDB(t)
	ctx := context.Background()

	if err := Run(ctx, []string{"capture", "--observation", "foo", "--desired", "bar"}, io.Discard, io.Discard); err != nil {
		t.Fatalf("capture: %v", err)
	}

	var out bytes.Buffer
	if err := Run(ctx, []string{"search", "nomatchxyz"}, &out, io.Discard); err != nil {
		t.Fatalf("search: %v", err)
	}
	if !strings.Contains(out.String(), "No improvements found.") {
		t.Errorf("output = %q, want empty message", out.String())
	}
}

func TestSearchJSONEmptyResults(t *testing.T) {
	testDB(t)

	var out bytes.Buffer
	if err := Run(context.Background(), []string{"search", "-json", "nomatch"}, &out, io.Discard); err != nil {
		t.Fatalf("search: %v", err)
	}

	var result struct {
		Improvements []improvement.Improvement `json:"improvements"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(result.Improvements) != 0 {
		t.Errorf("got %d results, want 0", len(result.Improvements))
	}
}

func TestSubcommandHelpSucceeds(t *testing.T) {
	commands := []string{"capture", "list", "search"}
	for _, cmd := range commands {
		t.Run(cmd, func(t *testing.T) {
			var out, errOut bytes.Buffer
			err := Run(context.Background(), []string{cmd, "-h"}, &out, &errOut)
			if err != nil {
				t.Fatalf("Run(%q, -h) returned error: %v", cmd, err)
			}
			if errOut.String() == "" && out.String() == "" {
				t.Errorf("no help output written")
			}
		})
	}
}

func TestListHumanOutputIncludesDesired(t *testing.T) {
	testDB(t)
	ctx := context.Background()

	if err := Run(ctx, []string{"capture", "--observation", "obs text", "--desired", "des text"}, io.Discard, io.Discard); err != nil {
		t.Fatalf("capture: %v", err)
	}

	var out bytes.Buffer
	if err := Run(ctx, []string{"list"}, &out, io.Discard); err != nil {
		t.Fatalf("list: %v", err)
	}
	output := out.String()
	if !strings.Contains(output, "DESIRED") {
		t.Errorf("header missing DESIRED column")
	}
	if !strings.Contains(output, "des text") {
		t.Errorf("output missing desired value")
	}
}

func TestNoDBArtifactsInCWD(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	testDB(t)

	ctx := context.Background()
	if err := Run(ctx, []string{"capture", "--observation", "o", "--desired", "d"}, io.Discard, io.Discard); err != nil {
		t.Fatalf("capture: %v", err)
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
