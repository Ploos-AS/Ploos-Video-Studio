// Package webui serves the local-only media workspace.
package webui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Ploos-AS/Ploos-Video-Studio/internal/library"
	"github.com/Ploos-AS/Ploos-Video-Studio/internal/studio"
)

//go:embed pages.html style.css
var files embed.FS

const maxUpload = int64(2 << 30)

type UI struct {
	store    *library.Store
	port     int
	token    string
	tpl      *template.Template
	css      []byte
	// Bound expensive thumbnail generation to keep the local CPU responsive.
	thumbs   chan struct{}
}

type page struct {
	Title      string
	Token      string
	Search     string
	Kind       string
	Imported   string
	Assets     []library.Asset
	Projects   []library.ProjectSummary
	Asset      *library.Asset
	Preview    string
	Project    *library.SavedProject
	Clips      []clipView
	Soundtrack string
	Error      string
}

type clipView struct {
	Asset library.Asset
	Start string
	Length string
}

func New(store *library.Store, port int) (http.Handler, error) {
	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("invalid port")
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	tpl, err := template.New("pages.html").Funcs(template.FuncMap{
		"duration": duration,
		"size": size,
		"dimensions": dimensions,
		"projectDuration": func(p studio.Project) string { return duration(strconv.FormatFloat(float64(p.TotalFrames())/float64(p.FPS), 'f', 2, 64)) },
	}).ParseFS(files, "pages.html")
	if err != nil {
		return nil, err
	}
	css, err := files.ReadFile("style.css")
	if err != nil {
		return nil, err
	}
	u := &UI{store: store, port: port, token: hex.EncodeToString(secret), tpl: tpl, css: css, thumbs: make(chan struct{}, 2)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", u.home)
	mux.HandleFunc("GET /style.css", u.styles)
	mux.HandleFunc("GET /assets/{id}", u.asset)
	mux.HandleFunc("GET /assets/{id}/thumbnail", u.thumbnail)
	mux.HandleFunc("GET /assets/{id}/media", u.media)
	mux.HandleFunc("GET /projects/{id}", u.project)
	mux.HandleFunc("POST /import", u.upload)
	return u.guard(mux), nil
}

// Serve binds exclusively to IPv4 loopback. No remote access, authentication,
// or reverse proxy mode is offered by this initial local interface.
func Serve(ctx context.Context, store *library.Store, port int, out io.Writer) error {
	handler, err := New(store, port)
	if err != nil {
		return err
	}
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler: handler, ReadHeaderTimeout: 5*time.Second,
		ReadTimeout: 15*time.Minute, IdleTimeout: 60*time.Second,
		MaxHeaderBytes: 64 << 10,
		// Propagate process cancellation to uploads and thumbnail jobs.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	fmt.Fprintf(out, "Ploos Video Studio: http://%s\n", addr)
	done := make(chan struct{})
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		select {
		case <-ctx.Done():
			shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := srv.Shutdown(shutdown); err != nil {
				srv.Close()
			}
		case <-done:
		}
	}()
	defer func() { close(done); <-stopped }()
	if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (u *UI) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; img-src 'self'; media-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
		w.Header().Set("Cache-Control", "no-store")
		// Protect localhost services from DNS rebinding. A local origin is
		// mandatory for all state-changing requests in addition to CSRF.
		p := strconv.Itoa(u.port)
		if r.Host != "127.0.0.1:"+p && r.Host != "localhost:"+p {
			http.Error(w, "Local workspace only", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodPost && r.Header.Get("Origin") != "http://"+r.Host {
			http.Error(w, "Invalid request origin", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (u *UI) render(w http.ResponseWriter, status int, view string, p page) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := u.tpl.ExecuteTemplate(w, view, p); err != nil {
		log.Printf("render local UI: %v", err)
	}
}

func (u *UI) fail(w http.ResponseWriter, status int, message string) {
	u.render(w, status, "error", page{Title: "Workspace error", Error: message})
}

func (u *UI) styles(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Write(u.css)
}

func (u *UI) home(w http.ResponseWriter, r *http.Request) {
	assets, err := u.store.Assets(r.Context())
	if err != nil {
		u.fail(w, 500, "Unable to read the media library.")
		return
	}
	projects, err := u.store.Projects(r.Context())
	if err != nil {
		u.fail(w, 500, "Unable to read saved projects.")
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	kind := r.URL.Query().Get("kind")
	if kind != "video" && kind != "audio" {
		kind = "all"
	}
	filtered := make([]library.Asset, 0)
	for _, a := range assets {
		if query != "" && !strings.Contains(strings.ToLower(a.OriginalName), strings.ToLower(query)) {
			continue
		}
		if kind == "video" && !a.HasVideo || kind == "audio" && a.HasVideo {
			continue
		}
		filtered = append(filtered, a)
	}
	imported := r.URL.Query().Get("imported")
	notice := ""
	if imported != "" {
		if a, err := u.store.Asset(r.Context(), imported); err == nil {
			notice = a.OriginalName
		}
	}
	u.render(w, 200, "home", page{Title: "Media library", Token: u.token, Search: query, Kind: kind, Imported: notice, Assets: filtered, Projects: projects})
}

func (u *UI) asset(w http.ResponseWriter, r *http.Request) {
	a, err := u.store.Asset(r.Context(), r.PathValue("id"))
	if err != nil {
		u.fail(w, 404, "Asset not found.")
		return
	}
	preview := previewType(a)
	u.render(w, 200, "asset", page{Title: a.OriginalName, Asset: &a, Preview: preview})
}

func (u *UI) project(w http.ResponseWriter, r *http.Request) {
	p, err := u.store.Project(r.Context(), r.PathValue("id"))
	if err != nil {
		u.fail(w, 404, "Project not found.")
		return
	}
	v := page{Title: p.Manifest.Name, Project: &p}
	for _, c := range p.Manifest.Clips {
		id, ok := strings.CutPrefix(c.Path, "assets/")
		if !ok {
			u.fail(w, 500, "Project contains an invalid media reference.")
			return
		}
		a, err := u.store.Asset(r.Context(), id)
		if err != nil {
			u.fail(w, 500, "Project media is missing.")
			return
		}
		fps := float64(p.Manifest.FPS)
		v.Clips = append(v.Clips, clipView{Asset: a, Start: fmt.Sprintf("%.2f s", float64(c.StartFrame)/fps), Length: fmt.Sprintf("%.2f s", float64(c.Frames)/fps)})
	}
	if p.Manifest.Soundtrack != "" {
		id, ok := strings.CutPrefix(p.Manifest.Soundtrack, "assets/")
		if !ok {
			u.fail(w, 500, "Project contains an invalid soundtrack reference.")
			return
		}
		a, err := u.store.Asset(r.Context(), id)
		if err != nil {
			u.fail(w, 500, "Project soundtrack is missing.")
			return
		}
		v.Soundtrack = a.OriginalName
	}
	u.render(w, 200, "project", v)
}

func (u *UI) thumbnail(w http.ResponseWriter, r *http.Request) {
	select {
	case u.thumbs <- struct{}{}:
		defer func() { <-u.thumbs }()
	case <-r.Context().Done():
		return
	}
	path, err := u.store.Thumbnail(r.Context(), r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeContent(w, r, "thumbnail.jpg", st.ModTime(), f)
}

// Never infer browser content type from an arbitrary filename. A small
// allowlist of FFprobe-identified formats is previewable in modern browsers.
func previewType(a library.Asset) string {
	f := ","+a.Media.Format.FormatName+","
	switch {
	case strings.Contains(f, ",mp4,"):
		if a.HasVideo { return "video/mp4" }
		if a.HasAudio { return "audio/mp4" }
	case strings.Contains(f, ",wav,") && a.HasAudio:
		return "audio/wav"
	case strings.Contains(f, ",mp3,") && a.HasAudio:
		return "audio/mpeg"
	case strings.Contains(f, ",ogg,"):
		if a.HasVideo { return "video/ogg" }
		if a.HasAudio { return "audio/ogg" }
	case strings.Contains(f, ",webm,"):
		if a.HasVideo { return "video/webm" }
		if a.HasAudio { return "audio/webm" }
	}
	return ""
}

func (u *UI) media(w http.ResponseWriter, r *http.Request) {
	a, f, err := u.store.MediaFile(r.Context(), r.PathValue("id"))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	typ := previewType(a)
	if typ == "" {
		http.Error(w, "Browser preview unavailable for this format", http.StatusUnsupportedMediaType)
		return
	}
	st, err := f.Stat()
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", typ)
	http.ServeContent(w, r, a.OriginalName, st.ModTime(), f)
}

func (u *UI) upload(w http.ResponseWriter, r *http.Request) {
	// Allow one file and a small form-overhead allowance; never buffer the
	// file in memory. ImportReader stages and hashes the incoming stream.
	r.Body = http.MaxBytesReader(w, r.Body, maxUpload+64*1024)
	m, err := r.MultipartReader()
	if err != nil {
		u.fail(w, 400, "Choose a video or audio file to import.")
		return
	}
	token, err := m.NextPart()
	if err != nil || token.FormName() != "csrf" {
		u.fail(w, 403, "Invalid upload token.")
		return
	}
	b, err := io.ReadAll(io.LimitReader(token, 129))
	if err != nil || subtle.ConstantTimeCompare(b, []byte(u.token)) != 1 {
		u.fail(w, 403, "Invalid upload token.")
		return
	}
	token.Close()
	part, err := m.NextPart()
	if err != nil || part.FormName() != "file" || part.FileName() == "" {
		u.fail(w, 400, "Choose a video or audio file to import.")
		return
	}
	// Enforce the payload limit independently of multipart overhead.
	reader := &limitedReader{r: part, remaining: maxUpload}
	a, err := u.store.ImportReader(r.Context(), part.FileName(), reader)
	if err != nil {
		if errors.Is(err, errTooLarge) {
			u.fail(w, 413, "This file exceeds the 2 GiB browser import limit. Use the CLI for larger files.")
			return
		}
		log.Printf("local upload failed: %v", err)
		u.fail(w, 400, "Import failed. Check that the file is readable video or audio with a known duration.")
		return
	}
	http.Redirect(w, r, "/?"+url.Values{"imported": {a.ID}}.Encode(), http.StatusSeeOther)
}

var errTooLarge = errors.New("upload exceeds limit")

type limitedReader struct {
	r io.Reader
	remaining int64
}

func (r *limitedReader) Read(p []byte) (int, error) {
	if r.remaining > 0 {
		if int64(len(p)) > r.remaining { p = p[:r.remaining] }
		n, err := r.r.Read(p)
		r.remaining -= int64(n)
		return n, err
	}
	var one [1]byte
	n, err := r.r.Read(one[:])
	if n != 0 { return 0, errTooLarge }
	return 0, err
}

func duration(raw string) string {
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v < 0 || v > 1e9 || math.IsNaN(v) || math.IsInf(v, 0) { return "—" }
	seconds := int(v+0.5)
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}
func size(n int64) string {
	if n >= 1<<30 { return fmt.Sprintf("%.1f GiB", float64(n)/(1<<30)) }
	if n >= 1<<20 { return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20)) }
	return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
}
func dimensions(a library.Asset) string {
	if s, ok := a.Media.Video(); ok { return fmt.Sprintf("%d × %d", s.Width, s.Height) }
	return "Audio"
}
