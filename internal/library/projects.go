package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"sort"

	"github.com/Ploos-AS/Ploos-Video-Studio/internal/studio"
)

var projectID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,79}$`)

type SavedProject struct {
	ID        string         `json:"id"`
	Manifest  studio.Project `json:"manifest"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
}

type ProjectSummary struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// SaveProject validates that every media reference is a registered workspace
// asset of the appropriate type, then atomically creates or updates the plan.
// Reusing an ID intentionally replaces the plan; source media is never changed.
func (s *Store) SaveProject(ctx context.Context, id string, p studio.Project) error {
	if !projectID.MatchString(id) {
		return errors.New("project ID must be 1–80 letters, digits, underscores or hyphens and start with a letter or digit")
	}
	if err := p.Validate(); err != nil {
		return err
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	refs := make(map[string]bool)
	assetIDs := make(map[string]bool)
	for _, c := range p.Clips {
		refs[c.Path] = true
	}
	paths := make([]string, 0, len(refs))
	for path := range refs {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		aid, err := requireAsset(ctx, tx, path, true)
		if err != nil {
			return err
		}
		assetIDs[aid] = true
	}
	if p.Soundtrack != "" {
		aid, err := requireAsset(ctx, tx, p.Soundtrack, false)
		if err != nil {
			return err
		}
		assetIDs[aid] = true
	}
	stamp := now()
	if _, err := tx.ExecContext(ctx, `INSERT INTO projects (id, name, manifest_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET
		name=excluded.name, manifest_json=excluded.manifest_json, updated_at=excluded.updated_at`,
		id, p.Name, string(raw), stamp, stamp); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM project_assets WHERE project_id = ?", id); err != nil {
		return err
	}
	for aid := range assetIDs {
		if _, err := tx.ExecContext(ctx, "INSERT INTO project_assets(project_id, asset_id) VALUES (?, ?)", id, aid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func requireAsset(ctx context.Context, tx *sql.Tx, path string, video bool) (string, error) {
	var id string
	var hasVideo, hasAudio bool
	err := tx.QueryRowContext(ctx, "SELECT id, has_video, has_audio FROM assets WHERE path = ?", path).Scan(&id, &hasVideo, &hasAudio)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("unregistered workspace asset: %q; use workspace import first", path)
	}
	if err != nil {
		return "", err
	}
	if video && !hasVideo {
		return "", fmt.Errorf("asset %q has no video stream", path)
	}
	if !video && !hasAudio {
		return "", fmt.Errorf("asset %q has no audio stream", path)
	}
	return id, nil
}

func (s *Store) Project(ctx context.Context, id string) (SavedProject, error) {
	var p SavedProject
	var raw string
	err := s.db.QueryRowContext(ctx, "SELECT id, manifest_json, created_at, updated_at FROM projects WHERE id = ?", id).Scan(&p.ID, &raw, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrNotFound
	}
	if err != nil {
		return p, err
	}
	err = json.Unmarshal([]byte(raw), &p.Manifest)
	if err == nil {
		err = p.Manifest.Validate()
	}
	return p, err
}

func (s *Store) Projects(ctx context.Context) ([]ProjectSummary, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, name, created_at, updated_at FROM projects ORDER BY updated_at DESC, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ProjectSummary, 0)
	for rows.Next() {
		var p ProjectSummary
		if err := rows.Scan(&p.ID, &p.Name, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// RenderProject snapshots the saved manifest, verifies managed assets still
// match their content IDs and delegates non-destructive rendering to studio.
func (s *Store) RenderProject(ctx context.Context, id, output string, log io.Writer) error {
	p, err := s.Project(ctx, id)
	if err != nil {
		return err
	}
	paths := make(map[string]bool)
	for _, c := range p.Manifest.Clips {
		paths[c.Path] = true
	}
	if p.Manifest.Soundtrack != "" {
		paths[p.Manifest.Soundtrack] = true
	}
	for path := range paths {
		var aid string
		if err := s.db.QueryRowContext(ctx, "SELECT id FROM assets WHERE path = ?", path).Scan(&aid); err != nil {
			return fmt.Errorf("resolve managed asset %q: %w", path, err)
		}
		if err := verifyFile(ctx, filepath.Join(s.root, filepath.FromSlash(path)), aid); err != nil {
			return err
		}
	}
	return studio.Render(ctx, p.Manifest, s.root, output, log)
}
