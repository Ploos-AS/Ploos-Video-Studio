package studio

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
)

// Media is the selected ffprobe metadata, suitable for diagnostics or an inventory.
type Media struct {
	Format struct {
		Duration string `json:"duration"`
		FormatName string `json:"format_name"`
	} `json:"format"`
	Streams []Stream `json:"streams"`
}

type Stream struct {
	Index int `json:"index"`
	CodecType string `json:"codec_type"`
	CodecName string `json:"codec_name"`
	Width int `json:"width,omitempty"`
	Height int `json:"height,omitempty"`
	AvgFrameRate string `json:"avg_frame_rate,omitempty"`
	NBFrames string `json:"nb_frames,omitempty"`
	Disposition struct { AttachedPic int `json:"attached_pic"` } `json:"disposition"`
}

func (m Media) Video() (Stream, bool) {
	for _, s := range m.Streams { if s.CodecType == "video" && s.Disposition.AttachedPic == 0 { return s, true } }
	return Stream{}, false
}
func (m Media) HasAudio() bool {
	for _, s := range m.Streams { if s.CodecType == "audio" { return true } }
	return false
}

func Probe(ctx context.Context, path string) (Media, error) {
	var m Media
	cmd := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-protocol_whitelist", "file,pipe", "-show_format", "-show_streams", "-of", "json", "-i", path)
	out, err := cmd.Output()
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok { return m, fmt.Errorf("ffprobe %s: %w: %s", path, err, e.Stderr) }
		return m, fmt.Errorf("ffprobe: %w", err)
	}
	if err := json.Unmarshal(out, &m); err != nil { return m, fmt.Errorf("parse ffprobe output: %w", err) }
	return m, nil
}

func (s Stream) FrameCount() (int, error) { return strconv.Atoi(s.NBFrames) }
