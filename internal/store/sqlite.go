package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"kaizen/internal/improvement"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type Filter struct {
	Status  string
	Project string
	Limit   int
}

func Open(ctx context.Context, path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)

	store := &Store{db: db}
	if err := store.initialize(ctx); err != nil {
		db.Close()
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		db.Close()
		return nil, fmt.Errorf("secure database file: %w", err)
	}

	return store, nil
}

func (s *Store) initialize(ctx context.Context) error {
	for _, statement := range []string{
		"PRAGMA busy_timeout = 5000",
		"PRAGMA journal_mode = WAL",
		"PRAGMA foreign_keys = ON",
	} {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("configure database: %w", err)
		}
	}

	return s.migrate(ctx)
}

func (s *Store) migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS improvements (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			created_at TEXT NOT NULL,
			observation TEXT NOT NULL,
			desired TEXT NOT NULL,
			context TEXT,
			project TEXT,
			agent TEXT,
			session TEXT,
			tags TEXT,
			status TEXT NOT NULL CHECK (status IN (
				'pendiente', 'triaged', 'evaluada', 'needs_revision',
				'aprobada', 'aplicada', 'rechazada', 'superseded'
			)),
			proposed_lever TEXT,
			proposed_diff TEXT,
			affected_agents TEXT,
			rationale TEXT,
			evaluation TEXT,
			evaluation_score REAL,
			resolution_at TEXT,
			superseded_by INTEGER REFERENCES improvements(id)
		);
		CREATE INDEX IF NOT EXISTS idx_improvements_status_created
			ON improvements(status, created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_improvements_project
			ON improvements(project);
	`)
	if err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	return nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Capture(ctx context.Context, item improvement.Improvement) (improvement.Improvement, error) {
	item.Observation = strings.TrimSpace(item.Observation)
	item.Desired = strings.TrimSpace(item.Desired)
	if item.Observation == "" {
		return improvement.Improvement{}, fmt.Errorf("observation is required")
	}
	if item.Desired == "" {
		return improvement.Improvement{}, fmt.Errorf("desired behavior is required")
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now().UTC()
	}
	if item.Status == "" {
		item.Status = improvement.StatusPending
	}

	tags, err := json.Marshal(item.Tags)
	if err != nil {
		return improvement.Improvement{}, fmt.Errorf("encode tags: %w", err)
	}

	result, err := s.db.ExecContext(ctx, `
		INSERT INTO improvements (
			created_at, observation, desired, context, project,
			agent, session, tags, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		item.CreatedAt.UTC().Format(time.RFC3339Nano),
		item.Observation,
		item.Desired,
		nullIfEmpty(item.Context),
		nullIfEmpty(item.Project),
		nullIfEmpty(item.Agent),
		nullIfEmpty(item.Session),
		string(tags),
		item.Status,
	)
	if err != nil {
		return improvement.Improvement{}, fmt.Errorf("capture improvement: %w", err)
	}

	item.ID, err = result.LastInsertId()
	if err != nil {
		return improvement.Improvement{}, fmt.Errorf("read captured improvement ID: %w", err)
	}
	return item, nil
}

func (s *Store) List(ctx context.Context, filter Filter) ([]improvement.Improvement, error) {
	query, args := filteredQuery("", filter)
	return s.query(ctx, query, args)
}

func (s *Store) Search(ctx context.Context, text string, filter Filter) ([]improvement.Improvement, error) {
	terms := strings.Fields(strings.TrimSpace(text))
	if len(terms) == 0 {
		return nil, fmt.Errorf("search query cannot be empty")
	}

	query, args := filteredQuery(strings.Repeat(" AND instr(lower(observation || ' ' || desired || ' ' || coalesce(context, '') || ' ' || coalesce(project, '') || ' ' || coalesce(agent, '') || ' ' || coalesce(tags, '')), lower(?)) > 0", len(terms)), filter)
	termArgs := make([]any, 0, len(terms)+len(args))
	for _, term := range terms {
		termArgs = append(termArgs, term)
	}
	termArgs = append(termArgs, args...)

	return s.query(ctx, query, termArgs)
}

func filteredQuery(searchClause string, filter Filter) (string, []any) {
	query := `
		SELECT id, created_at, observation, desired,
			coalesce(context, ''), coalesce(project, ''), coalesce(agent, ''),
			coalesce(session, ''), coalesce(tags, '[]'), status
		FROM improvements
		WHERE 1 = 1` + searchClause
	args := make([]any, 0, 3)

	if filter.Status != "" {
		query += " AND status = ?"
		args = append(args, filter.Status)
	}
	if filter.Project != "" {
		query += " AND project = ?"
		args = append(args, filter.Project)
	}
	query += " ORDER BY created_at DESC, id DESC LIMIT ?"
	args = append(args, filter.Limit)

	return query, args
}

func (s *Store) query(ctx context.Context, query string, args []any) ([]improvement.Improvement, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query improvements: %w", err)
	}
	defer rows.Close()

	items := make([]improvement.Improvement, 0)
	for rows.Next() {
		var item improvement.Improvement
		var createdAt, tags string
		if err := rows.Scan(
			&item.ID, &createdAt, &item.Observation, &item.Desired,
			&item.Context, &item.Project, &item.Agent, &item.Session,
			&tags, &item.Status,
		); err != nil {
			return nil, fmt.Errorf("scan improvement: %w", err)
		}
		item.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt)
		if err != nil {
			return nil, fmt.Errorf("parse improvement timestamp: %w", err)
		}
		if err := json.Unmarshal([]byte(tags), &item.Tags); err != nil {
			return nil, fmt.Errorf("decode improvement tags: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate improvements: %w", err)
	}

	return items, nil
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}
