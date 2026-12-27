package studio

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Render builds an MP4 from local clips, with hard cuts and one optional
// soundtrack. It never modifies sources or overwrites an existing destination.
func Render(ctx context.Context, p Project, base, output string, log io.Writer) error {
	if err := p.Validate(); err != nil { return err }
	if !strings.EqualFold(filepath.Ext(output), ".mp4") { return fmt.Errorf("output must have an .mp4 extension") }
	output, err := filepath.Abs(output)
	if err != nil { return err }
	if _, err := os.Lstat(output); err == nil { return fmt.Errorf("output already exists: %s", output) } else if !os.IsNotExist(err) { return err }
	if log == nil { log = io.Discard }
	// Validate all inputs before starting an expensive render.
	paths := make([]string, len(p.Clips))
	streams := make([]Stream, len(p.Clips))
	for i, c := range p.Clips {
		path, err := LocalMedia(base, c.Path)
		if err != nil { return fmt.Errorf("clip %d: %w", i+1, err) }
		m, err := Probe(ctx, path)
		if err != nil { return err }
		v, ok := m.Video()
		if !ok { return fmt.Errorf("clip %d has no video stream", i+1) }
		paths[i], streams[i] = path, v
	}
	var audio string
	if p.Soundtrack != "" {
		audio, err = LocalMedia(base, p.Soundtrack)
		if err != nil { return fmt.Errorf("soundtrack: %w", err) }
		m, err := Probe(ctx, audio)
		if err != nil { return err }
		if !m.HasAudio() { return fmt.Errorf("soundtrack has no audio stream") }
	}
	work, err := os.MkdirTemp(filepath.Dir(output), ".pvs-render-")
	if err != nil { return err }
	defer os.RemoveAll(work)
	var list strings.Builder
	for i, c := range p.Clips {
		if err := ctx.Err(); err != nil { return err }
		name := fmt.Sprintf("clip-%04d.mp4", i)
		segment := filepath.Join(work, name)
		fmt.Fprintf(log, "Rendering clip %d/%d: %s\n", i+1, len(p.Clips), c.Path)
		// Decode at the project rate, then trim by exact project-frame indices.
		// Contain-fit preserves the source aspect ratio; pad unused space black.
		filter := fmt.Sprintf("fps=%d,trim=start_frame=%d:end_frame=%d,setpts=PTS-STARTPTS,scale=%d:%d:force_original_aspect_ratio=decrease:force_divisible_by=2,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:color=black,setsar=1,format=yuv420p", p.FPS, c.StartFrame, c.StartFrame+c.Frames, p.Width, p.Height, p.Width, p.Height)
		if err := ffmpeg(ctx, log, "-protocol_whitelist", "file,pipe", "-i", paths[i], "-map", fmt.Sprintf("0:%d", streams[i].Index), "-an", "-sn", "-dn", "-vf", filter, "-c:v", "libx264", "-preset", "fast", "-crf", "20", "-bf", "0", "-frames:v", strconv.Itoa(c.Frames), "-video_track_timescale", strconv.Itoa(p.FPS), segment); err != nil { return fmt.Errorf("clip %d: %w", i+1, err) }
		m, err := Probe(ctx, segment)
		if err != nil { return err }
		v, ok := m.Video()
		if !ok { return fmt.Errorf("clip %d produced no video", i+1) }
		n, err := v.FrameCount()
		if err != nil || n != c.Frames { return fmt.Errorf("clip %d: requested %d frames but rendered %d; check source length", i+1, c.Frames, n) }
		fmt.Fprintf(&list, "file '%s'\nduration %.9f\n", name, float64(c.Frames)/float64(p.FPS))
	}
	manifest := filepath.Join(work, "concat.txt")
	if err := os.WriteFile(manifest, []byte(list.String()), 0600); err != nil { return err }
	result := filepath.Join(work, "result.mp4")
	args := []string{"-f", "concat", "-safe", "1", "-protocol_whitelist", "file,pipe", "-i", manifest}
	if audio != "" {
		args = append(args, "-protocol_whitelist", "file,pipe", "-i", audio, "-map", "0:v:0", "-map", "1:a:0", "-c:v", "copy", "-c:a", "aac", "-b:a", "192k", "-af", fmt.Sprintf("apad,atrim=duration=%.9f,asetpts=PTS-STARTPTS", float64(p.TotalFrames())/float64(p.FPS)))
	} else { args = append(args, "-map", "0:v:0", "-c:v", "copy", "-an") }
	args = append(args, "-map_metadata", "-1", "-movflags", "+faststart", result)
	if err := ffmpeg(ctx, log, args...); err != nil { return err }
	m, err := Probe(ctx, result)
	if err != nil { return err }
	v, ok := m.Video()
	n, countErr := v.FrameCount()
	if !ok || countErr != nil || n != p.TotalFrames() || v.Width != p.Width || v.Height != p.Height || v.AvgFrameRate != fmt.Sprintf("%d/1", p.FPS) || m.HasAudio() != (audio != "") { return fmt.Errorf("render failed verification: unexpected final streams, dimensions or frame count") }
	if err := ctx.Err(); err != nil { return err }
	// Hard-link publication is atomic and fails if another process created output.
	if err := os.Link(result, output); err != nil { return fmt.Errorf("publish output: %w", err) }
	return nil
}

func ffmpeg(ctx context.Context, log io.Writer, args ...string) error {
	cmd := exec.CommandContext(ctx, "ffmpeg", append([]string{"-nostdin", "-hide_banner", "-loglevel", "error", "-n"}, args...)...)
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Run(); err != nil { return fmt.Errorf("ffmpeg: %w", err) }
	return nil
}
