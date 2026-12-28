package httpapi

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"sort"
	"strings"

	"planningpoker/internal/domain"
)

const (
	immutableCacheControl  = "public, max-age=31536000, immutable"
	revalidateCacheControl = "no-cache"
)

type assetVersions struct {
	hashes   map[string]string
	replacer *strings.Replacer
	version  string
}

func buildAssetVersions(staticFS fs.FS) *assetVersions {
	versions := &assetVersions{hashes: map[string]string{}}
	if staticFS == nil {
		versions.replacer = strings.NewReplacer()
		versions.version = "dev"
		return versions
	}
	_ = fs.WalkDir(staticFS, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil
		}
		data, readErr := fs.ReadFile(staticFS, name)
		if readErr != nil {
			return nil
		}
		sum := sha256.Sum256(data)
		versions.hashes[name] = hex.EncodeToString(sum[:])[:12]
		return nil
	})

	names := make([]string, 0, len(versions.hashes))
	for name := range versions.hashes {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		if len(names[i]) != len(names[j]) {
			return len(names[i]) > len(names[j])
		}
		return names[i] < names[j]
	})

	pairs := make([]string, 0, len(names)*2)
	aggregate := sha256.New()
	for _, name := range names {
		hash := versions.hashes[name]
		pairs = append(pairs, "/static/"+name, "/static/"+name+"?v="+hash)
		_, _ = fmt.Fprintf(aggregate, "%s=%s\n", name, hash)
	}
	versions.replacer = strings.NewReplacer(pairs...)
	versions.version = hex.EncodeToString(aggregate.Sum(nil))[:12]
	return versions
}

func (a *assetVersions) hash(name string) string {
	if a == nil {
		return ""
	}
	return a.hashes[name]
}

func (a *assetVersions) rewrite(data []byte) []byte {
	if a == nil || a.replacer == nil {
		return data
	}
	return []byte(a.replacer.Replace(string(data)))
}

func (a *assetVersions) swVersion() string {
	if a == nil || a.version == "" {
		return "dev"
	}
	return a.version
}

func etagMatches(header, etag string) bool {
	if header == "" || etag == "" {
		return false
	}
	for _, candidate := range strings.Split(header, ",") {
		candidate = strings.TrimSpace(candidate)
		if candidate == "*" {
			return true
		}
		candidate = strings.TrimPrefix(candidate, "W/")
		if candidate == etag {
			return true
		}
	}
	return false
}

func writeConditional(w http.ResponseWriter, r *http.Request, data []byte, etag, cacheControl string) {
	w.Header().Set("Cache-Control", cacheControl)
	if etag != "" {
		w.Header().Set("ETag", etag)
	}
	if etag != "" && etagMatches(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	_, _ = w.Write(data)
}

func staticHandler(staticFS fs.FS, versions *assetVersions) http.Handler {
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
		hash := versions.hash(clean)
		if hash == "" {
			sum := sha256.Sum256(data)
			hash = hex.EncodeToString(sum[:])[:12]
		}
		cacheControl := revalidateCacheControl
		if r.URL.Query().Get("v") == hash {
			cacheControl = immutableCacheControl
		}
		writeConditional(w, r, data, `"`+hash+`"`, cacheControl)
	})
}

func (s *Server) serveRootAsset(w http.ResponseWriter, r *http.Request, name, contentType string, headers map[string]string) {
	data, err := fs.ReadFile(s.static, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	data = s.assets.rewrite(data)
	if name == "sw.js" {
		data = []byte(strings.ReplaceAll(string(data), "__PP_ASSET_VERSION__", s.assets.swVersion()))
	}
	w.Header().Set("Content-Type", contentType)
	for key, value := range headers {
		w.Header().Set(key, value)
	}
	sum := sha256.Sum256(data)
	etag := `"` + hex.EncodeToString(sum[:])[:12] + `"`
	writeConditional(w, r, data, etag, revalidateCacheControl)
}

func (s *Server) handleServiceWorker(w http.ResponseWriter, r *http.Request) {
	s.serveRootAsset(w, r, "sw.js", "text/javascript; charset=utf-8", map[string]string{
		"Service-Worker-Allowed": "/",
	})
}

func (s *Server) handleManifest(w http.ResponseWriter, r *http.Request) {
	s.serveRootAsset(w, r, "manifest.webmanifest", "application/manifest+json", nil)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	s.serveHTML(w, r, "index.html")
}

func (s *Server) handleRoomPage(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !domain.ValidRoomID(id) || !s.svc.Exists(id) {
		s.serveHTMLStatus(w, r, "room.html", http.StatusNotFound)
		return
	}
	s.serveHTML(w, r, "room.html")
}

func (s *Server) serveHTML(w http.ResponseWriter, r *http.Request, name string) {
	s.serveHTMLStatus(w, r, name, http.StatusOK)
}

func (s *Server) serveHTMLStatus(w http.ResponseWriter, r *http.Request, name string, status int) {
	data, err := fs.ReadFile(s.pages, name)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	s.ensureCSRF(w, r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(s.assets.rewrite(data))
}
