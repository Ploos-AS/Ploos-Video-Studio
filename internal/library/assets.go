package library

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Ploos-AS/Ploos-Video-Studio/internal/studio"
)

type Asset struct {
	ID           string       `json:"id"`
	Path         string       `json:"path"`
	OriginalName string       `json:"original_name"`
	SizeBytes    int64        `json:"size_bytes"`
	HasVideo     bool         `json:"has_video"`
	HasAudio     bool         `json:"has_audio"`
	Media        studio.Media `json:"media"`
	CreatedAt    string       `json:"created_at"`
}

const assetColumns = "id, path, original_name, size_bytes, has_video, has_audio, media_json, created_at"

type scanner interface {
	Scan(...any) error
}

func scanAsset(row scanner) (Asset, error) {
	var a Asset
	var metadata string
	err := row.Scan(&a.ID, &a.Path, &a.OriginalName, &a.SizeBytes, &a.HasVideo, &a.HasAudio, &metadata, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNotFound
	}
	if err != nil {
		return a, err
	}
	err = json.Unmarshal([]byte(metadata), &a.Media)
	return a, err
}

func (s *Store) Asset(ctx context.Context, id string) (Asset, error) {
	return scanAsset(s.db.QueryRowContext(ctx, "SELECT "+assetColumns+" FROM assets WHERE id = ?", id))
}

func (s *Store) Assets(ctx context.Context) ([]Asset, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+assetColumns+" FROM assets ORDER BY created_at, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Asset, 0)
	for rows.Next() {
		a, err := scanAsset(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// Import copies trusted local media into a content-addressed workspace.
// Source files are left untouched. Re-imports deduplicate by SHA-256;
// the name of the first import is retained. An identical orphaned file from
// a prior interrupted import can be adopted safely.
func (s *Store) Import(ctx context.Context, source string) (Asset, error) {
	src, err := studio.LocalMedia(".", source)
	if err != nil {
		return Asset{}, err
	}
	in, err := os.Open(src)
	if err != nil {
		return Asset{}, err
	}
	defer in.Close()
	return s.ImportReader(ctx, filepath.Base(src), in)
}

// ImportReader stages a media stream (for example a browser upload) without
// needing to copy it through an additional temporary source file.
func (s *Store) ImportReader(ctx context.Context, name string, in io.Reader) (Asset, error) {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	if name == "." || name == "/" || strings.TrimSpace(name) == "" || len(name) > 255 || strings.ContainsRune(name, 0) {
		return Asset{}, fmt.Errorf("invalid media filename")
	}
	// Stage within the asset directory so final publication is atomic.
	tmp, err := os.CreateTemp(filepath.Join(s.root, "assets"), ".import-*")
	if err != nil {
		return Asset{}, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, hash), contextReader{ctx: ctx, r: in})
	if err != nil {
		return Asset{}, err
	}
	if err := tmp.Sync(); err != nil {
		return Asset{}, err
	}
	if err := tmp.Close(); err != nil {
		return Asset{}, err
	}
	id := hex.EncodeToString(hash.Sum(nil))
	relative := "assets/" + id
	final := filepath.Join(s.root, filepath.FromSlash(relative))

	// FFprobe reads by container signatures, not the managed filename.
	m, err := studio.Probe(ctx, tmp.Name())
	if err != nil {
		return Asset{}, err
	}
	_, video := m.Video()
	audio := m.HasAudio()
	duration, err := strconv.ParseFloat(m.Format.Duration, 64)
	if (!video && !audio) || err != nil || math.IsNaN(duration) || math.IsInf(duration, 0) || duration <= 0 {
		return Asset{}, fmt.Errorf("asset must be a video or audio file with a positive finite duration")
	}
	metadata, err := json.Marshal(m)
	if err != nil {
		return Asset{}, err
	}
	if err := ctx.Err(); err != nil {
		return Asset{}, err
	}
	if err := os.Link(tmp.Name(), final); err != nil {
		if !errors.Is(err, os.ErrExist) {
			return Asset{}, err
		}
		// A matching filename alone is not proof of identical bytes.
		if err := verifyFile(ctx, final, id); err != nil {
			return Asset{}, err
		}
	}
	// The file is published before the DB record so the database never
	// references a partially copied file. A crash between these steps may
	// leave a safe, unreferenced file, which a future import can adopt.
	_, err = s.db.ExecContext(ctx, `INSERT INTO assets
		(id, path, original_name, size_bytes, has_video, has_audio, media_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(id) DO NOTHING`,
		id, relative, name, n, video, audio, string(metadata), now())
	if err != nil {
		return Asset{}, err
	}
	return s.Asset(ctx, id)
}

func verifyFile(ctx context.Context, path, want string) error {
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("managed asset is not a regular file: %s", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, contextReader{ctx: ctx, r: f}); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != want {
		return fmt.Errorf("managed asset is corrupt: %s (expected SHA-256 %s)", path, want)
	}
	return nil
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

func now() string { return time.Now().UTC().Format("2006-01-02T15:04:05.000000000Z") }
