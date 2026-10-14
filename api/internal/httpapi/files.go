// File storage — admin uploads land on local disk under UPLOAD_DIR and
// are served verbatim at GET /api/v1/files/{key}. The operator can back
// these up alongside the database. For multi-instance deploys swap this
// for an S3-compatible backend; the rest of the site already keys URLs
// off SiteContent, so the only API surface that changes is this file.
package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
)

const (
	// uploadDir is the on-disk root. Created on first upload.
	uploadDir = "uploads"
	// maxUpload caps a single file. The largest thing we currently expect
	// is a kit .zip with a handful of SVGs, well under 25 MB.
	maxUpload = 25 << 20
)

// uploadsPath returns the absolute upload directory, resolved against the
// working directory of the running server. We don't put user files in the
// repo.
func uploadsPath() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.Join(wd, uploadDir), nil
}

// randomKey generates a 16-hex-char key that becomes the URL path. No
// directory traversal is possible because we only ever serve a file if
// its key matches the format and the resolved path is inside uploadDir.
func randomKey(ext string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	name := hex.EncodeToString(b)
	if ext == "" {
		return name
	}
	ext = strings.TrimPrefix(strings.ToLower(ext), ".")
	if ext != "" {
		return name + "." + ext
	}
	return name
}

func (s *Server) uploadFile(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(maxUpload); err != nil {
		writeError(w, http.StatusBadRequest, "upload too large or malformed")
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing 'file' field")
		return
	}
	defer file.Close()

	upDir, err := uploadsPath()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "uploads path")
		return
	}
	if err := os.MkdirAll(upDir, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, "mkdir uploads")
		return
	}
	key := randomKey(filepath.Ext(header.Filename))
	dst, err := os.Create(filepath.Join(upDir, key))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "create file")
		return
	}
	defer dst.Close()
	if _, err := io.Copy(dst, file); err != nil {
		writeError(w, http.StatusInternalServerError, "write file")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"key":         key,
		"url":         "/api/v1/files/" + key,
		"filename":    header.Filename,
		"size":        header.Size,
		"contentType": header.Header.Get("Content-Type"),
	})
}

func (s *Server) listFiles(w http.ResponseWriter, _ *http.Request) {
	upDir, err := uploadsPath()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "uploads path")
		return
	}
	entries, err := os.ReadDir(upDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeJSON(w, http.StatusOK, map[string]any{"files": []any{}})
			return
		}
		writeError(w, http.StatusInternalServerError, "read uploads")
		return
	}
	type fileInfo struct {
		Key      string `json:"key"`
		URL      string `json:"url"`
		Filename string `json:"filename"`
		Size     int64  `json:"size"`
		Modified string `json:"modified"`
	}
	out := make([]fileInfo, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, fileInfo{
			Key:      e.Name(),
			URL:      "/api/v1/files/" + e.Name(),
			Filename: e.Name(),
			Size:     info.Size(),
			Modified: info.ModTime().UTC().Format("2006-01-02T15:04:05Z"),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": out})
}

func (s *Server) deleteFile(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if !validKey(key) {
		writeError(w, http.StatusBadRequest, "bad key")
		return
	}
	upDir, err := uploadsPath()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "uploads path")
		return
	}
	if err := os.Remove(filepath.Join(upDir, key)); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeError(w, http.StatusNotFound, "no such file")
			return
		}
		writeError(w, http.StatusInternalServerError, "delete")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// serveFile streams an upload to the public. The key is the random hex
// name produced at upload time (no slashes, no path traversal). We resolve
// the path and confirm it stays inside uploadDir before opening.
func (s *Server) serveFile(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if !validKey(key) {
		http.NotFound(w, r)
		return
	}
	upDir, err := uploadsPath()
	if err != nil {
		http.Error(w, "uploads path", http.StatusInternalServerError)
		return
	}
	rel := filepath.Join(upDir, key)
	abs, err := filepath.Abs(rel)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	upAbs, err := filepath.Abs(upDir)
	if err != nil {
		http.Error(w, "uploads path", http.StatusInternalServerError)
		return
	}
	if !strings.HasPrefix(abs, upAbs+string(filepath.Separator)) {
		http.NotFound(w, r)
		return
	}
	f, err := os.Open(abs)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "open", http.StatusInternalServerError)
		return
	}
	defer f.Close()
	stat, _ := f.Stat()
	if stat != nil {
		http.ServeContent(w, r, key, stat.ModTime(), f)
		return
	}
	if _, err := io.Copy(w, f); err != nil {
		fmt.Fprintln(os.Stderr, "serve upload:", err)
	}
}

// validKey restricts file keys to a conservative charset so the path
// resolver can do its job. Both random-key uploads (hex.ext) and
// hand-picked seeds (e.g. "agreement.pdf") must pass; the path-traversal
// check (resolved path inside uploadDir) is the real guard.
func validKey(key string) bool {
	if key == "" || len(key) > 64 {
		return false
	}
	if key[0] == '.' || key == ".." {
		return false
	}
	for _, r := range key {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= '0' && r <= '9':
		case r == '.':
		case r == '-':
		case r == '_':
		default:
			return false
		}
	}
	return true
}
