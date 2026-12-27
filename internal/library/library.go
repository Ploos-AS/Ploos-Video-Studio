// Package library provides the local managed asset and project store.
package library

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

const schemaVersion = 1

type Store struct {
	root string
	db   *sql.DB
}

// Open initializes a local, single-user workspace. The database stores only
// metadata and edit plans; managed media bytes remain on disk.
func Open(ctx context.Context, root string) (*Store, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(root, "assets"), 0700); err != nil {
		return nil, err
	}
	// Create a private database file before SQLite opens it. Existing files
	// are never truncated.
	path := filepath.Join(root, "pvs.sqlite")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	// Apply connection-local pragmas to each SQLite connection, including
	// any replacement connection after cancellation.
	dsn := url.URL{Scheme: "file", Path: path}
	q := dsn.Query()
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "foreign_keys(1)")
	dsn.RawQuery = q.Encode()
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{root: root, db: db}
	if err := s.init(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }
func (s *Store) Root() string { return s.root }

func (s *Store) init(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	switch version {
	case schemaVersion:
		return tx.Commit()
	case 0:
		// Migrations are atomic; never downgrade a newer workspace.
	default:
		return fmt.Errorf("unsupported workspace schema %d (expected %d)", version, schemaVersion)
	}
	for _, stmt := range []string{
		`CREATE TABLE assets (
			id TEXT PRIMARY KEY CHECK(length(id) = 64),
			path TEXT NOT NULL UNIQUE,
			original_name TEXT NOT NULL,
			size_bytes INTEGER NOT NULL CHECK(size_bytes >= 0),
			has_video INTEGER NOT NULL CHECK(has_video IN (0,1)),
			has_audio INTEGER NOT NULL CHECK(has_audio IN (0,1)),
			media_json TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE projects (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			manifest_json TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE TABLE project_assets (
			project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
			asset_id TEXT NOT NULL REFERENCES assets(id) ON DELETE RESTRICT,
			PRIMARY KEY (project_id, asset_id)
		)`,
		"PRAGMA user_version = 1",
	} {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("initialize workspace: %w", err)
		}
	}
	return tx.Commit()
}

var ErrNotFound = errors.New("not found")
