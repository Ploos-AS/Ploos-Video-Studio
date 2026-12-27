package main

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkspaceCLI(t *testing.T) {
	ctx := context.Background()
	dir := filepath.Join(t.TempDir(), "library")
	var out bytes.Buffer
	for _, args := range [][]string{
		{"workspace", dir, "init"},
		{"workspace", dir, "assets"},
		{"workspace", dir, "projects"},
	} {
		out.Reset()
		if err := run(ctx, args, &out, io.Discard); err != nil {
			t.Fatal(err)
		}
		if args[2] != "init" && strings.TrimSpace(out.String()) != "[]" {
			t.Fatalf("expected empty JSON list, got %s", out.String())
		}
	}
	invalid := filepath.Join(t.TempDir(), "not-created")
	if err := run(ctx, []string{"workspace", invalid, "unknown"}, &out, io.Discard); err == nil {
		t.Fatal("accepted unknown workspace command")
	}
	if _, err := os.Stat(invalid); !os.IsNotExist(err) {
		t.Fatal("invalid command created workspace")
	}
}
