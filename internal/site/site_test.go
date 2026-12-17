package site_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/andybalholm/brotli"
	"github.com/labstack/echo/v5"

	"github.com/jwhumphries/blog/internal/site"
)

const fingerprinted = "css/main.0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef.css"

var bigCSS = strings.Repeat(".a{color:red}", 200)

func newEcho(t *testing.T) *echo.Echo {
	t.Helper()
	s, err := site.Load(fstest.MapFS{
		"index.html":         {Data: []byte("<html>home</html>")},
		"posts/a/index.html": {Data: []byte("<html>post a</html>")},
		"404.html":           {Data: []byte("<html>lost</html>")},
		"logo.png":           {Data: []byte("png")},
		fingerprinted:        {Data: []byte(bigCSS)},
	})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	e := echo.New()
	s.Register(e)
	return e
}

func get(e *echo.Echo, method, path string, header map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestServesPagesByDirectory(t *testing.T) {
	e := newEcho(t)
	for path, want := range map[string]string{"/": "home", "/posts/a/": "post a", "/posts/a/index.html": "post a"} {
		rec := get(e, http.MethodGet, path, nil)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("GET %s = %d %q, want 200 %q", path, rec.Code, rec.Body, want)
		}
		if ct := rec.Header().Get(echo.HeaderContentType); !strings.HasPrefix(ct, "text/html") {
			t.Errorf("GET %s Content-Type = %q, want text/html", path, ct)
		}
	}
}

func TestRedirectsDirectoryWithoutSlash(t *testing.T) {
	rec := get(newEcho(t), http.MethodGet, "/posts/a?x=1", nil)

	if rec.Code != http.StatusMovedPermanently || rec.Header().Get(echo.HeaderLocation) != "/posts/a/?x=1" {
		t.Fatalf("GET /posts/a = %d Location %q, want 301 /posts/a/?x=1", rec.Code, rec.Header().Get(echo.HeaderLocation))
	}
}

func TestUnknownPathServesNotFoundPage(t *testing.T) {
	rec := get(newEcho(t), http.MethodGet, "/nope", nil)

	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "lost") {
		t.Fatalf("GET /nope = %d %q, want 404 with 404.html", rec.Code, rec.Body)
	}
}

func TestBrotliWhenAccepted(t *testing.T) {
	e := newEcho(t)

	rec := get(e, http.MethodGet, "/"+fingerprinted, map[string]string{"Accept-Encoding": "gzip, br"})

	if rec.Header().Get(echo.HeaderContentEncoding) != "br" || rec.Header().Get(echo.HeaderVary) != "Accept-Encoding" {
		t.Fatalf("headers = %v, want br and Vary", rec.Header())
	}
	body, err := io.ReadAll(brotli.NewReader(bytes.NewReader(rec.Body.Bytes())))
	if err != nil || string(body) != bigCSS {
		t.Fatalf("decoded body = %d bytes, err %v; want the CSS", len(body), err)
	}

	plain := get(e, http.MethodGet, "/"+fingerprinted, nil)
	if plain.Header().Get(echo.HeaderContentEncoding) != "" || plain.Body.String() != bigCSS {
		t.Fatalf("without br: encoding %q, %d bytes; want plain CSS", plain.Header().Get(echo.HeaderContentEncoding), plain.Body.Len())
	}
}

func TestSmallFilesAreNotCompressed(t *testing.T) {
	rec := get(newEcho(t), http.MethodGet, "/", map[string]string{"Accept-Encoding": "br"})

	if rec.Header().Get(echo.HeaderContentEncoding) != "" {
		t.Fatalf("Content-Encoding = %q, want none for a small page", rec.Header().Get(echo.HeaderContentEncoding))
	}
}

func TestCacheControl(t *testing.T) {
	e := newEcho(t)
	for path, want := range map[string]string{
		"/" + fingerprinted: "public, max-age=31536000, immutable",
		"/logo.png":         "public, max-age=3600",
		"/":                 "no-cache",
	} {
		if got := get(e, http.MethodGet, path, nil).Header().Get(echo.HeaderCacheControl); got != want {
			t.Errorf("GET %s Cache-Control = %q, want %q", path, got, want)
		}
	}
}

func TestHead(t *testing.T) {
	rec := get(newEcho(t), http.MethodHead, "/", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("HEAD / = %d, want 200", rec.Code)
	}
}
