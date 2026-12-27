package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/Ploos-AS/Ploos-Video-Studio/internal/library"
	"github.com/Ploos-AS/Ploos-Video-Studio/internal/studio"
)

func runWorkspace(ctx context.Context, args []string, out, log io.Writer) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: pvs workspace <directory> <command>; see pvs --help")
	}
	command := args[1]
	expected, ok := map[string]int{
		"init": 2, "import": 3, "assets": 2, "save": 4, "projects": 2, "show": 3, "render": 4,
	}[command]
	if !ok || len(args) != expected {
		return fmt.Errorf("invalid workspace command or arguments: %q; see pvs --help", command)
	}
	store, err := library.Open(ctx, args[0])
	if err != nil {
		return err
	}
	defer store.Close()
	encode := func(value any) error {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(value)
	}
	switch command {
	case "init":
		fmt.Fprintf(out, "Workspace ready: %s\n", store.Root())
	case "import":
		a, err := store.Import(ctx, args[2])
		if err != nil {
			return err
		}
		return encode(a)
	case "assets":
		a, err := store.Assets(ctx)
		if err != nil {
			return err
		}
		return encode(a)
	case "save":
		p, err := studio.Load(args[3])
		if err != nil {
			return err
		}
		if err := store.SaveProject(ctx, args[2], p); err != nil {
			return err
		}
		fmt.Fprintf(out, "Saved project %s\n", args[2])
	case "projects":
		p, err := store.Projects(ctx)
		if err != nil {
			return err
		}
		return encode(p)
	case "show":
		p, err := store.Project(ctx, args[2])
		if err != nil {
			return err
		}
		// Emit only the manifest so the command doubles as JSON export.
		return encode(p.Manifest)
	case "render":
		if err := store.RenderProject(ctx, args[2], args[3], log); err != nil {
			return err
		}
		fmt.Fprintf(out, "Rendered %s\n", args[3])
	}
	return nil
}
