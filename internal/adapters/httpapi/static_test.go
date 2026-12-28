package httpapi_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"planningpoker/internal/adapters/httpapi"
	"planningpoker/internal/adapters/system"
	"planningpoker/internal/app"
)

func assetHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])[:12]
}

func getBody(t *testing.T, client *http.Client, rawURL string, headers map[string]string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		t.Fatalf("new request %s: %v", rawURL, err)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", rawURL, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read %s: %v", rawURL, err)
	}
	return resp, string(body)
}

func TestContentHashedAssetsAndConditionalRevalidation(t *testing.T) {
	svc := app.NewService(system.Clock{}, system.IDGenerator{}, newFakeRepo())
	if _, err := svc.Load(context.Background()); err != nil {
		t.Fatalf("Load: %v", err)
	}
	styleData := []byte("body{color:red}")
	appData := []byte("console.log(1);")
	iconData := []byte("png")
	styleHash := assetHash(styleData)
	appHash := assetHash(appData)
	iconHash := assetHash(iconData)

	pages := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte(`<!doctype html><link rel="stylesheet" href="/static/style.css"><script src="/static/app.js"></script>`)},
		"room.html":  &fstest.MapFile{Data: []byte(`<!doctype html><script src="/static/app.js"></script>`)},
	}
	static := fstest.MapFS{
		"style.css":            &fstest.MapFile{Data: styleData},
		"app.js":               &fstest.MapFile{Data: appData},
		"sw.js":                &fstest.MapFile{Data: []byte(`const CACHE = "pp-shell-__PP_ASSET_VERSION__"; const SHELL = ["/static/style.css", "/static/app.js"];`)},
		"manifest.webmanifest": &fstest.MapFile{Data: []byte(`{"icons":[{"src":"/static/icon-192.png"}]}`)},
		"icon-192.png":         &fstest.MapFile{Data: iconData},
	}
	ts := httptest.NewServer(httpapi.New(svc, pages, static).Handler())
	t.Cleanup(ts.Close)
	client := ts.Client()

	resp, page := getBody(t, client, ts.URL+"/", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("index status = %d", resp.StatusCode)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("index Cache-Control = %q, want no-store", cc)
	}
	for _, want := range []string{
		"/static/style.css?v=" + styleHash,
		"/static/app.js?v=" + appHash,
	} {
		if !strings.Contains(page, want) {
			t.Fatalf("index body missing %q: %s", want, page)
		}
	}

	resp, body := getBody(t, client, ts.URL+"/static/style.css?v="+styleHash, nil)
	if resp.StatusCode != http.StatusOK || body != string(styleData) {
		t.Fatalf("versioned style status/body = %d %q", resp.StatusCode, body)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "public, max-age=31536000, immutable" {
		t.Fatalf("versioned Cache-Control = %q", cc)
	}
	etag := resp.Header.Get("ETag")
	if etag != `"`+styleHash+`"` {
		t.Fatalf("versioned ETag = %q", etag)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/css; charset=utf-8" {
		t.Fatalf("versioned Content-Type = %q", ct)
	}
	if csp := resp.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") {
		t.Fatalf("CSP unexpectedly changed: %q", csp)
	}

	resp, body = getBody(t, client, ts.URL+"/static/style.css?v="+styleHash, map[string]string{
		"If-None-Match": etag,
	})
	if resp.StatusCode != http.StatusNotModified || body != "" {
		t.Fatalf("versioned conditional GET = %d %q, want 304 empty", resp.StatusCode, body)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "public, max-age=31536000, immutable" {
		t.Fatalf("304 Cache-Control = %q", cc)
	}

	resp, body = getBody(t, client, ts.URL+"/static/style.css", nil)
	if resp.StatusCode != http.StatusOK || body != string(styleData) {
		t.Fatalf("unversioned style status/body = %d %q", resp.StatusCode, body)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("unversioned Cache-Control = %q", cc)
	}
	resp, _ = getBody(t, client, ts.URL+"/static/style.css", map[string]string{
		"If-None-Match": resp.Header.Get("ETag"),
	})
	if resp.StatusCode != http.StatusNotModified {
		t.Fatalf("unversioned conditional GET = %d, want 304", resp.StatusCode)
	}

	resp, _ = getBody(t, client, ts.URL+"/static/style.css?v=stale", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("stale version status = %d", resp.StatusCode)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("stale version Cache-Control = %q", cc)
	}

	resp, sw := getBody(t, client, ts.URL+"/sw.js", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("sw.js status = %d", resp.StatusCode)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("sw.js Cache-Control = %q", cc)
	}
	if strings.Contains(sw, "__PP_ASSET_VERSION__") {
		t.Fatalf("sw.js still has placeholder: %s", sw)
	}
	for _, want := range []string{"/static/style.css?v=" + styleHash, "/static/app.js?v=" + appHash} {
		if !strings.Contains(sw, want) {
			t.Fatalf("sw.js missing %q: %s", want, sw)
		}
	}
	swETag := resp.Header.Get("ETag")
	if swETag == "" {
		t.Fatal("sw.js has no ETag")
	}
	resp, _ = getBody(t, client, ts.URL+"/sw.js", map[string]string{"If-None-Match": swETag})
	if resp.StatusCode != http.StatusNotModified {
		t.Fatalf("sw.js conditional GET = %d, want 304", resp.StatusCode)
	}

	resp, manifest := getBody(t, client, ts.URL+"/manifest.webmanifest", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("manifest status = %d", resp.StatusCode)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("manifest Cache-Control = %q", cc)
	}
	if !strings.Contains(manifest, "/static/icon-192.png?v="+iconHash) {
		t.Fatalf("manifest icons not versioned: %s", manifest)
	}
	manifestETag := resp.Header.Get("ETag")
	resp, _ = getBody(t, client, ts.URL+"/manifest.webmanifest", map[string]string{"If-None-Match": manifestETag})
	if resp.StatusCode != http.StatusNotModified {
		t.Fatalf("manifest conditional GET = %d, want 304", resp.StatusCode)
	}
}
