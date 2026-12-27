package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/Ploos-AS/Ploos-Video-Studio/internal/studio"
)

const usage = `Ploos Video Studio (PVS) — local video rendering

Usage:
  pvs probe <media-file>
  pvs validate <project.json>
  pvs render <project.json> <output.mp4>
  pvs serve <workspace> [port]
  pvs workspace <directory> init
  pvs workspace <directory> import <media-file>
  pvs workspace <directory> assets
  pvs workspace <directory> save <id> <project.json>
  pvs workspace <directory> projects
  pvs workspace <directory> show <id>
  pvs workspace <directory> render <id> <output.mp4>

See README.md for the version 1 project format.`

func run(ctx context.Context, args []string, out, log io.Writer) error {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" { fmt.Fprintln(out, usage); return nil }
	switch args[0] {
	case "serve":
		return runServe(ctx, args[1:], out)
	case "workspace":
		return runWorkspace(ctx, args[1:], out, log)
	case "probe":
		if len(args) != 2 { return errors.New("usage: pvs probe <media-file>") }
		path, err := studio.LocalMedia(".", args[1]); if err != nil { return err }
		m, err := studio.Probe(ctx, path); if err != nil { return err }
		enc := json.NewEncoder(out); enc.SetIndent("", "  "); return enc.Encode(m)
	case "validate":
		if len(args) != 2 { return errors.New("usage: pvs validate <project.json>") }
		p, err := studio.Load(args[1]); if err != nil { return err }
		fmt.Fprintf(out, "%s: %d clips, %d frames (%.3f seconds), %dx%d at %d fps\n", p.Name, len(p.Clips), p.TotalFrames(), float64(p.TotalFrames())/float64(p.FPS), p.Width, p.Height, p.FPS)
		return nil
	case "render":
		if len(args) != 3 { return errors.New("usage: pvs render <project.json> <output.mp4>") }
		p, err := studio.Load(args[1]); if err != nil { return err }
		if err := studio.Render(ctx, p, filepath.Dir(args[1]), args[2], log); err != nil { return err }
		fmt.Fprintf(out, "Rendered %s\n", args[2]); return nil
	default: return fmt.Errorf("unknown command %q; run pvs --help", args[0])
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
}
