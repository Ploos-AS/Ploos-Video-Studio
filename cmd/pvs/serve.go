package main

import (
	"context"
	"fmt"
	"io"
	"strconv"

	"github.com/Ploos-AS/Ploos-Video-Studio/internal/library"
	"github.com/Ploos-AS/Ploos-Video-Studio/internal/webui"
)

func runServe(ctx context.Context, args []string, out io.Writer) error {
	if len(args) < 1 || len(args) > 2 {
		return fmt.Errorf("usage: pvs serve <workspace> [port]")
	}
	port := 8787
	if len(args) == 2 {
		var err error
		port, err = strconv.Atoi(args[1])
		if err != nil || port < 1 || port > 65535 {
			return fmt.Errorf("port must be 1–65535")
		}
	}
	s, err := library.Open(ctx, args[0])
	if err != nil {
		return err
	}
	defer s.Close()
	return webui.Serve(ctx, s, port, out)
}
