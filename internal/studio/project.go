package studio

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Project is a versioned, non-destructive description of an edit.
// Clip frame coordinates are expressed in the project's output frame rate.
type Project struct {
	Version int `json:"version"`
	Name string `json:"name"`
	Width int `json:"width"`
	Height int `json:"height"`
	FPS int `json:"fps"`
	Clips []Clip `json:"clips"`
	Soundtrack string `json:"soundtrack,omitempty"`
}

type Clip struct {
	Path string `json:"path"`
	StartFrame int `json:"start_frame"`
	Frames int `json:"frames"`
}

func Load(path string) (Project, error) {
	f, err := os.Open(path)
	if err != nil { return Project{}, err }
	defer f.Close()
	return Decode(f)
}

func Decode(r io.Reader) (Project, error) {
	var p Project
	d := json.NewDecoder(r)
	d.DisallowUnknownFields()
	if err := d.Decode(&p); err != nil { return p, fmt.Errorf("decode project: %w", err) }
	if err := d.Decode(new(any)); !errors.Is(err, io.EOF) { return p, errors.New("project must contain exactly one JSON object") }
	return p, p.Validate()
}

func (p Project) Validate() error {
	if p.Version != 1 { return errors.New("unsupported project version (expected 1)") }
	if strings.TrimSpace(p.Name) == "" { return errors.New("project name is required") }
	if p.Width < 2 || p.Height < 2 || p.Width > 4096 || p.Height > 4096 || p.Width%2 != 0 || p.Height%2 != 0 { return errors.New("width and height must be even integers between 2 and 4096") }
	switch p.FPS { case 24, 25, 30, 50, 60: default: return errors.New("fps must be 24, 25, 30, 50 or 60") }
	if len(p.Clips) == 0 || len(p.Clips) > 1000 { return errors.New("project must contain 1–1000 clips") }
	total := 0
	for i, c := range p.Clips {
		if strings.TrimSpace(c.Path) == "" || c.StartFrame < 0 || c.StartFrame > p.FPS*3600*24 || c.Frames <= 0 || c.Frames > p.FPS*3600 { return fmt.Errorf("clip %d: path, non-negative start_frame and positive frames (up to one hour) required", i+1) }
		total += c.Frames
		if total > p.FPS*3600 { return errors.New("project duration must not exceed one hour") }
	}
	return nil
}

func (p Project) TotalFrames() int {
	n := 0
	for _, c := range p.Clips { n += c.Frames }
	return n
}

// LocalMedia resolves paths against the project directory. Inputs must be
// existing regular files; URLs, devices and directories are not media inputs.
func LocalMedia(base, path string) (string, error) {
	if strings.Contains(path, "://") || strings.TrimSpace(path) == "" { return "", errors.New("expected a local media file") }
	if !filepath.IsAbs(path) { path = filepath.Join(base, path) }
	path, err := filepath.Abs(path)
	if err != nil { return "", err }
	st, err := os.Stat(path)
	if err != nil { return "", err }
	if !st.Mode().IsRegular() { return "", fmt.Errorf("not a regular file: %s", path) }
	return path, nil
}
