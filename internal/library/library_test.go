package library

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/Ploos-AS/Ploos-Video-Studio/internal/studio"
)

func TestWorkspaceSchema(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "project space #1")
	s, err := Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	assets, err := s.Assets(ctx)
	if err != nil || len(assets) != 0 {
		t.Fatalf("empty library: %v %v", assets, err)
	}
	projects, err := s.Projects(ctx)
	if err != nil || len(projects) != 0 {
		t.Fatalf("empty projects: %v %v", projects, err)
	}
	var fk int
	if err := s.db.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&fk); err != nil || fk != 1 {
		t.Fatalf("foreign keys not active: %d, %v", fk, err)
	}
	if _, err := s.db.ExecContext(ctx, "PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if newer, err := Open(ctx, root); err == nil {
		newer.Close()
		t.Fatal("accepted newer schema")
	}
}

func TestManagedWorkflow(t *testing.T) {
	for _, bin := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin + " unavailable")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	dir := t.TempDir()
	root := filepath.Join(dir, "workspace")
	video := filepath.Join(dir, "red clip.mp4")
	audio := filepath.Join(dir, "silent.wav")
	fixture := func(args ...string) {
		t.Helper()
		out, err := exec.CommandContext(ctx, "ffmpeg", append([]string{"-nostdin", "-v", "error", "-y"}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("fixture: %v: %s", err, out)
		}
	}
	fixture("-f", "lavfi", "-i", "color=c=red:s=160x120:r=24:d=2", "-c:v", "libx264", video)
	fixture("-f", "lavfi", "-i", "anullsrc=r=44100:cl=mono", "-t", "0.5", audio)
	s, err := Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close() }()
	v, err := s.Import(ctx, video)
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.Import(ctx, audio)
	if err != nil {
		t.Fatal(err)
	}
	if !v.HasVideo || v.HasAudio || a.HasVideo || !a.HasAudio || v.OriginalName != "red clip.mp4" {
		t.Fatalf("unexpected stream info: %+v %+v", v, a)
	}
	raw, err := os.ReadFile(video)
	if err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "same bytes.mp4")
	if err := os.WriteFile(alias, raw, 0600); err != nil {
		t.Fatal(err)
	}
	dup, err := s.Import(ctx, alias)
	if err != nil || dup.ID != v.ID || dup.Path != v.Path || dup.OriginalName != v.OriginalName {
		t.Fatalf("dedup failed: %+v %v", dup, err)
	}
	assets, err := s.Assets(ctx)
	if err != nil || len(assets) != 2 {
		t.Fatalf("unexpected assets: %d %v", len(assets), err)
	}
	p := studio.Project{
		Version: 1, Name: "Test", Width: 320, Height: 240, FPS: 24,
		Clips: []studio.Clip{{Path: v.Path, StartFrame: 4, Frames: 13}, {Path: v.Path, Frames: 11}},
		Soundtrack: a.Path,
	}
	if err := s.SaveProject(ctx, "test", p); err != nil {
		t.Fatal(err)
	}
	var refs int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM project_assets WHERE project_id = 'test'").Scan(&refs); err != nil || refs != 2 {
		t.Fatalf("unexpected references: %d %v", refs, err)
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM assets WHERE id = ?", v.ID); err == nil {
		t.Fatal("referenced asset deletion succeeded")
	}
	bad := p
	bad.Name = "Invalid update"
	bad.Clips = []studio.Clip{{Path: a.Path, Frames: 12}}
	if err := s.SaveProject(ctx, "test", bad); err == nil {
		t.Fatal("accepted audio as video")
	}
	bad.Clips = []studio.Clip{{Path: "../external.mp4", Frames: 12}}
	if err := s.SaveProject(ctx, "test", bad); err == nil {
		t.Fatal("accepted unregistered external media")
	}
	if err := s.SaveProject(ctx, "../x", p); err == nil {
		t.Fatal("accepted unsafe project ID")
	}
	stored, err := s.Project(ctx, "test")
	if err != nil || stored.Manifest.Name != "Test" {
		t.Fatalf("invalid save altered previous plan: %+v %v", stored, err)
	}
	p.Name = "Updated"
	if err := s.SaveProject(ctx, "test", p); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	stored, err = s.Project(ctx, "test")
	if err != nil || stored.Manifest.Name != "Updated" || stored.Manifest.TotalFrames() != 24 {
		t.Fatalf("persistence failed: %+v %v", stored, err)
	}
	projects, err := s.Projects(ctx)
	if err != nil || len(projects) != 1 || projects[0].Name != "Updated" {
		t.Fatalf("project list: %+v %v", projects, err)
	}
	if _, err := s.Project(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
	output := filepath.Join(dir, "render.mp4")
	if err := s.RenderProject(ctx, "test", output, io.Discard); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(video)
	if err != nil || string(after) != string(raw) {
		t.Fatal("source modified")
	}
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(v.Path)), []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.RenderProject(ctx, "test", filepath.Join(dir, "corrupt.mp4"), io.Discard); err == nil {
		t.Fatal("render accepted a tampered asset")
	}
	if _, err := s.Import(ctx, video); err == nil {
		t.Fatal("re-import accepted corrupt managed file")
	}
}

func TestRejectInvalidMedia(t *testing.T) {
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe unavailable")
	}
	ctx := context.Background()
	dir := t.TempDir()
	root := filepath.Join(dir, "workspace")
	s, err := Open(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	path := filepath.Join(dir, "invalid.txt")
	if err := os.WriteFile(path, []byte("not media"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Import(ctx, path); err == nil {
		t.Fatal("accepted non-media")
	}
	files, err := os.ReadDir(filepath.Join(root, "assets"))
	if err != nil || len(files) != 0 {
		t.Fatalf("failed import left files: %v %v", files, err)
	}
}
