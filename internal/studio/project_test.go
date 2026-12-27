package studio

import (
	"strings"
	"testing"
)

func sample() Project {
	return Project{Version: 1, Name: "Test", Width: 320, Height: 240, FPS: 24, Clips: []Clip{{Path: "test.mp4", Frames: 24}}}
}

func TestValidate(t *testing.T) {
	if err := sample().Validate(); err != nil { t.Fatal(err) }
	cases := map[string]func(*Project){
		"version": func(p *Project) { p.Version = 2 },
		"name": func(p *Project) { p.Name = " " },
		"dimensions": func(p *Project) { p.Width = 319 },
		"fps": func(p *Project) { p.FPS = 0 },
		"empty": func(p *Project) { p.Clips = nil },
		"negative start": func(p *Project) { p.Clips[0].StartFrame = -1 },
		"zero frames": func(p *Project) { p.Clips[0].Frames = 0 },
		"too long": func(p *Project) { p.Clips[0].Frames = p.FPS*3601 },
		"path": func(p *Project) { p.Clips[0].Path = "" },
	}
	for name, mutate := range cases { t.Run(name, func(t *testing.T) { p := sample(); mutate(&p); if p.Validate() == nil { t.Fatal("expected validation error") } }) }
	if sample().TotalFrames() != 24 { t.Fatal("wrong duration") }
}

func TestDecodeStrict(t *testing.T) {
	ok := `{"version":1,"name":"Test","width":320,"height":240,"fps":24,"clips":[{"path":"test.mp4","start_frame":0,"frames":24}]}`
	if _, err := Decode(strings.NewReader(ok)); err != nil { t.Fatal(err) }
	for _, s := range []string{ok+` {}`, strings.Replace(ok, `"version":1`, `"version":1,"typo":2`, 1), `{`} { if _, err := Decode(strings.NewReader(s)); err == nil { t.Fatal("accepted malformed manifest", s) } }
}
