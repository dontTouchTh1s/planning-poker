package httpapi

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

func staticHandler(staticFS fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/static/")
		if name == "" || strings.HasSuffix(name, "/") {
			http.NotFound(w, r)
			return
		}
		clean := path.Clean(name)
		if clean != name || strings.HasPrefix(clean, "..") {
			http.NotFound(w, r)
			return
		}
		data, err := fs.ReadFile(staticFS, clean)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		switch path.Ext(clean) {
		case ".css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		case ".js":
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		case ".svg":
			w.Header().Set("Content-Type", "image/svg+xml")
		default:
			w.Header().Set("Content-Type", "application/octet-stream")
		}
		w.Header().Set("Cache-Control", "no-cache")
		w.Write(data)
	})
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	s.serveHTML(w, "index.html")
}

func (s *Server) handleRoomPage(w http.ResponseWriter, r *http.Request) {
	s.serveHTML(w, "room.html")
}

func (s *Server) serveHTML(w http.ResponseWriter, name string) {
	data, err := fs.ReadFile(s.pages, name)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(data)
}
