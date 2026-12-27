package webui

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Ploos-AS/Ploos-Video-Studio/internal/library"
	"github.com/Ploos-AS/Ploos-Video-Studio/internal/studio"
)

const origin = "http://127.0.0.1:8787"

func newTestUI(t *testing.T) (*library.Store, http.Handler) {
	t.Helper()
	s, err := library.Open(context.Background(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	h, err := New(s, 8787)
	if err != nil {
		t.Fatal(err)
	}
	return s, h
}

func request(h http.Handler, method, path string, body io.Reader) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, origin+path, body)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestLocalGuards(t *testing.T) {
	_, h := newTestUI(t)
	w := request(h, "GET", "/", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "No media found") || !strings.Contains(w.Body.String(), "Import media") {
		t.Fatalf("home failed: %d %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Security-Policy") == "" || w.Header().Get("Cross-Origin-Resource-Policy") != "same-origin" {
		t.Fatal("missing security headers")
	}
	r := httptest.NewRequest("GET", "http://untrusted.example:8787/", nil)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatalf("DNS rebinding guard accepted host: %d", w.Code)
	}
	r = httptest.NewRequest("POST", origin+"/import", nil)
	r.Header.Set("Origin", "https://untrusted.example")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatalf("accepted cross-origin upload: %d", w.Code)
	}
	if w := request(h, "GET", "/assets/invalid/media", nil); w.Code != 404 {
		t.Fatalf("accepted invalid asset ID: %d", w.Code)
	}
	if w := request(h, "GET", "/style.css", nil); w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("stylesheet unavailable: %d", w.Code)
	}
}

func TestBrowserImportPreviewAndProject(t *testing.T) {
	for _, bin := range []string{"ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin+" unavailable")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	s, h := newTestUI(t)
	home := request(h, "GET", "/", nil)
	match := regexp.MustCompile(`name="csrf" value="([a-f0-9]{64})"`).FindStringSubmatch(home.Body.String())
	if len(match) != 2 {
		t.Fatal("no CSRF token in home")
	}
	path := filepath.Join(t.TempDir(), "source.mp4")
	cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-y", "-f", "lavfi", "-i", "color=c=blue:s=160x120:r=24:d=2", "-c:v", "libx264", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("fixture: %v: %s", err, out)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	upload := func(token string) *httptest.ResponseRecorder {
		var b bytes.Buffer
		m := multipart.NewWriter(&b)
		if err := m.WriteField("csrf", token); err != nil { t.Fatal(err) }
		f, err := m.CreateFormFile("file", "<PawSec>.mp4")
		if err != nil { t.Fatal(err) }
		if _, err := f.Write(raw); err != nil { t.Fatal(err) }
		if err := m.Close(); err != nil { t.Fatal(err) }
		r := httptest.NewRequest("POST", origin+"/import", &b)
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", m.FormDataContentType())
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := upload("invalid"); w.Code != 403 {
		t.Fatalf("accepted invalid token: %d", w.Code)
	}
	if w := upload(match[1]); w.Code != 303 {
		t.Fatalf("upload: %d %s", w.Code, w.Body.String())
	}
	a, err := s.Assets(ctx)
	if err != nil || len(a) != 1 || a[0].OriginalName != "<PawSec>.mp4" {
		t.Fatalf("asset import failed: %+v %v", a, err)
	}
	id := a[0].ID
	w := request(h, "GET", "/?q=pawsec&kind=video", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "&lt;PawSec&gt;.mp4") || strings.Contains(w.Body.String(), "<PawSec>") {
		t.Fatalf("asset listing escaping/filter failed: %d %s", w.Code, w.Body.String())
	}
	w = request(h, "GET", "/?kind=audio", nil)
	if !strings.Contains(w.Body.String(), "No media found") {
		t.Fatal("audio filter included video")
	}
	w = request(h, "GET", "/assets/"+id+"/thumbnail", nil)
	if w.Code != 200 || w.Header().Get("Content-Type") != "image/jpeg" || !bytes.HasPrefix(w.Body.Bytes(), []byte{0xff, 0xd8}) {
		t.Fatalf("thumbnail unavailable: %d", w.Code)
	}
	cached := filepath.Join(s.Root(), "thumbnails", "v1", id+".jpg")
	st, err := os.Stat(cached)
	if err != nil { t.Fatal(err) }
	w = request(h, "GET", "/assets/"+id+"/thumbnail", nil)
	after, err := os.Stat(cached)
	if err != nil || w.Code != 200 || !after.ModTime().Equal(st.ModTime()) {
		t.Fatal("thumbnail cache not reused")
	}
	req := httptest.NewRequest("GET", origin+"/assets/"+id+"/media", nil)
	req.Header.Set("Range", "bytes=0-15")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 206 || w.Header().Get("Content-Type") != "video/mp4" || !bytes.Equal(w.Body.Bytes(), raw[:16]) {
		t.Fatalf("media range failed: %d", w.Code)
	}
	if w := request(h, "GET", "/assets/"+id, nil); w.Code != 200 || !strings.Contains(w.Body.String(), "<video") {
		t.Fatalf("asset preview failed: %d", w.Code)
	}
	p := studio.Project{Version: 1, Name: "PawSec test", Width: 320, Height: 240, FPS: 24, Clips: []studio.Clip{{Path: a[0].Path, Frames: 24}}}
	if err := s.SaveProject(ctx, "demo", p); err != nil {
		t.Fatal(err)
	}
	w = request(h, "GET", "/projects/demo", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "PawSec test") || !strings.Contains(w.Body.String(), "Length 1.00 s") {
		t.Fatalf("project overview failed: %d %s", w.Code, w.Body.String())
	}
}

func TestUploadLimit(t *testing.T) {
	r := &limitedReader{r: strings.NewReader("abcd"), remaining: 3}
	b, err := io.ReadAll(r)
	if !bytes.Equal(b, []byte("abc")) || err != errTooLarge {
		t.Fatalf("limit result: %q, %v", b, err)
	}
	r = &limitedReader{r: strings.NewReader("abc"), remaining: 3}
	b, err = io.ReadAll(r)
	if string(b) != "abc" || err != nil {
		t.Fatalf("exact limit should succeed: %q, %v", b, err)
	}
}
