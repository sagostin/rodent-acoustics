// Package web serves the built Vue SPA from an embedded filesystem in
// production. scripts/build.sh copies web/dist into internal/web/dist before
// compiling; the committed placeholder index.html keeps `go build ./...`
// working on a fresh checkout.
//
// URL contract: every non-/api path that isn't a real file falls back to
// index.html so vue-router can resolve the frozen routes (/b/<box-id>, …).
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var dist embed.FS

// SPAHandler serves embedded static assets for GET/HEAD and falls back to
// index.html for unknown non-API paths. API paths that reach here are
// genuinely unknown, so they get a 404 instead of the SPA.
func SPAHandler() http.HandlerFunc {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // embed layout is fixed at build time
	}
	files := http.FileServer(http.FS(sub))
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		p := path.Clean("/" + r.URL.Path) // strips ., .., leading slash games
		if p != "/" {
			if f, err := sub.Open(strings.TrimPrefix(p, "/")); err == nil {
				_ = f.Close()
				r.URL.Path = p
				files.ServeHTTP(w, r)
				return
			}
		}
		serveIndex(w, sub)
	}
}

func serveIndex(w http.ResponseWriter, sub fs.FS) {
	data, err := fs.ReadFile(sub, "index.html")
	if err != nil {
		http.Error(w, "frontend not built — run scripts/build.sh", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}
