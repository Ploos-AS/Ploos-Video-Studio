package studio

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestRenderIntegration(t *testing.T) {
	for _, bin := range []string{"ffmpeg", "ffprobe"} { if _, err := exec.LookPath(bin); err != nil { t.Skip(bin+" unavailable") } }
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	base := t.TempDir()
	fixture := func(args ...string) { t.Helper(); out, err := exec.CommandContext(ctx, "ffmpeg", append([]string{"-nostdin", "-v", "error", "-y"}, args...)...).CombinedOutput(); if err != nil { t.Fatalf("fixture: %v: %s", err, out) } }
	fixture("-f", "lavfi", "-i", "color=c=red:s=160x120:r=24:d=2", "-c:v", "libx264", filepath.Join(base, "red clip.mp4"))
	fixture("-f", "lavfi", "-i", "color=c=blue:s=120x160:r=30:d=2", "-c:v", "libx264", filepath.Join(base, "blue.mp4"))
	fixture("-f", "lavfi", "-i", "anullsrc=r=44100:cl=mono", "-t", "0.5", filepath.Join(base, "silent.wav"))
	p := sample()
	p.Clips = []Clip{{Path: "red clip.mp4", StartFrame: 6, Frames: 13}, {Path: "blue.mp4", StartFrame: 12, Frames: 25}}
	p.Soundtrack = "silent.wav"
	output := filepath.Join(base, "output.mp4")
	if err := Render(ctx, p, base, output, io.Discard); err != nil { t.Fatal(err) }
	m, err := Probe(ctx, output); if err != nil { t.Fatal(err) }
	v, ok := m.Video(); if !ok { t.Fatal("no video") }
	n, err := v.FrameCount(); if err != nil || n != 38 || v.AvgFrameRate != "24/1" || v.Width != 320 || v.Height != 240 || !m.HasAudio() { t.Fatalf("unexpected render: %+v; frames=%d; err=%v", m, n, err) }
	before, err := os.ReadFile(output); if err != nil { t.Fatal(err) }
	if err := Render(ctx, p, base, output, io.Discard); err == nil { t.Fatal("overwrote existing output") }
	after, err := os.ReadFile(output); if err != nil || string(before) != string(after) { t.Fatal("existing output changed") }
	p.Soundtrack = ""
	if err := Render(ctx, p, base, filepath.Join(base, "mute.mp4"), io.Discard); err != nil { t.Fatal(err) }
	p.Clips[0].Frames = 100
	bad := filepath.Join(base, "invalid.mp4")
	if err := Render(ctx, p, base, bad, io.Discard); err == nil { t.Fatal("accepted out-of-range cut") }
	if _, err := os.Stat(bad); !os.IsNotExist(err) { t.Fatal("failed render published output") }
}
