package library

import (
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

var assetID = regexp.MustCompile(`^[0-9a-f]{64}$`)

var ErrNoThumbnail = errors.New("asset has no video thumbnail")

// MediaFile opens only a registered, regular managed file. The asset ID,
// rather than a user-provided filename, determines the filesystem path.
func (s *Store) MediaFile(ctx context.Context, id string) (Asset, *os.File, error) {
	if !assetID.MatchString(id) {
		return Asset{}, nil, ErrNotFound
	}
	a, err := s.Asset(ctx, id)
	if err != nil {
		return Asset{}, nil, err
	}
	path := filepath.Join(s.root, "assets", id)
	st, err := os.Lstat(path)
	if err != nil {
		return Asset{}, nil, err
	}
	if !st.Mode().IsRegular() {
		return Asset{}, nil, fmt.Errorf("managed asset is not a regular file")
	}
	f, err := os.Open(path)
	return a, f, err
}

// Thumbnail returns the path to a cached JPEG, generating one on demand.
// Cache data is disposable and never modifies the original media.
func (s *Store) Thumbnail(ctx context.Context, id string) (string, error) {
	if !assetID.MatchString(id) {
		return "", ErrNotFound
	}
	a, err := s.Asset(ctx, id)
	if err != nil {
		return "", err
	}
	stream, ok := a.Media.Video()
	if !ok {
		return "", ErrNoThumbnail
	}
	dir := filepath.Join(s.root, "thumbnails", "v1")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, id+".jpg")
	if validJPEG(dst) {
		return dst, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	src := filepath.Join(s.root, "assets", id)
	if err := verifyFile(ctx, src, id); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, ".thumbnail-*.jpg")
	if err != nil {
		return "", err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := f.Close(); err != nil {
		return "", err
	}
	dur, _ := strconv.ParseFloat(a.Media.Format.Duration, 64)
	seek := math.Max(0, math.Min(dur*0.2, 3))
	if math.IsNaN(seek) || math.IsInf(seek, 0) {
		seek = 0
	}
	for _, t := range []float64{seek, 0} {
		cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-hide_banner", "-loglevel", "error", "-y",
			"-ss", fmt.Sprintf("%.3f", t), "-protocol_whitelist", "file,pipe", "-i", src,
			"-map", fmt.Sprintf("0:%d", stream.Index), "-an", "-sn", "-dn", "-frames:v", "1",
			"-vf", "scale=480:270:force_original_aspect_ratio=decrease:force_divisible_by=2,setsar=1",
			"-c:v", "mjpeg", "-threads", "1", "-q:v", "3", "-f", "image2", "-update", "1", tmp)
		if err := cmd.Run(); err == nil && validJPEG(tmp) {
			// Atomic replacement of derived data, safe for concurrent readers.
			if err := os.Rename(tmp, dst); err != nil {
				return "", err
			}
			return dst, nil
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
	}
	return "", fmt.Errorf("unable to generate thumbnail for asset %s", id)
}

func validJPEG(path string) bool {
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() > 2<<20 {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	cfg, kind, err := image.DecodeConfig(f)
	return err == nil && kind == "jpeg" && cfg.Width > 0 && cfg.Width <= 480 && cfg.Height > 0 && cfg.Height <= 270
}
