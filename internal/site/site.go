// Package site serves the embedded Hugo build. Text files are brotli
// compressed once at load, so requests only pick a variant.
package site

import (
	"bytes"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"regexp"
	"strings"

	"github.com/andybalholm/brotli"
	"github.com/labstack/echo/v5"
)

// minCompressBytes is the size below which brotli is not worth a variant.
const minCompressBytes = 1024

// Hugo fingerprints pipeline assets with a sha256 in the file name.
var fingerprint = regexp.MustCompile(`\.[0-9a-f]{64}\.[a-z0-9]+$`)

func compressible(ext string) bool {
	switch ext {
	case ".html", ".css", ".js", ".json", ".xml", ".svg", ".txt", ".md":
		return true
	}
	return false
}

type file struct {
	body         []byte
	br           []byte
	contentType  string
	cacheControl string
}

// Site is the loaded build, keyed by URL path.
type Site struct {
	files    map[string]*file
	notFound *file
}

// Load reads every file in fsys and prepares its response.
func Load(fsys fs.FS) (*Site, error) {
	s := &Site{files: map[string]*file{}}
	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		f, err := newFile(name, body)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		s.files["/"+name] = f
		if name == "index.html" || strings.HasSuffix(name, "/index.html") {
			s.files["/"+strings.TrimSuffix(name, "index.html")] = f
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("load site: %w", err)
	}
	s.notFound = s.files["/404.html"]
	return s, nil
}

func newFile(name string, body []byte) (*file, error) {
	ext := strings.ToLower(path.Ext(name))
	f := &file{body: body, contentType: mime.TypeByExtension(ext)}
	if f.contentType == "" {
		f.contentType = http.DetectContentType(body)
	}
	switch {
	case fingerprint.MatchString(name):
		f.cacheControl = "public, max-age=31536000, immutable"
	case ext == ".html" || ext == ".xml" || ext == ".json":
		f.cacheControl = "no-cache"
	default:
		f.cacheControl = "public, max-age=3600"
	}
	if compressible(ext) && len(body) >= minCompressBytes {
		var buf bytes.Buffer
		w := brotli.NewWriterLevel(&buf, brotli.BestCompression)
		if _, err := w.Write(body); err != nil {
			return nil, err
		}
		if err := w.Close(); err != nil {
			return nil, err
		}
		if buf.Len() < len(body) {
			f.br = buf.Bytes()
		}
	}
	return f, nil
}

// Register serves the site on the catch-all route.
func (s *Site) Register(e *echo.Echo) {
	e.Match([]string{http.MethodGet, http.MethodHead}, "/*", s.serve)
}

func (s *Site) serve(c *echo.Context) error {
	req := c.Request()
	p := req.URL.Path
	if f, ok := s.files[p]; ok {
		return write(c, http.StatusOK, f)
	}
	if !strings.HasSuffix(p, "/") {
		if _, ok := s.files[p+"/"]; ok {
			target := p + "/"
			if req.URL.RawQuery != "" {
				target += "?" + req.URL.RawQuery
			}
			return c.Redirect(http.StatusMovedPermanently, target)
		}
	}
	if s.notFound == nil {
		return echo.ErrNotFound
	}
	return write(c, http.StatusNotFound, s.notFound)
}

func write(c *echo.Context, status int, f *file) error {
	h := c.Response().Header()
	h.Set(echo.HeaderCacheControl, f.cacheControl)
	body := f.body
	if f.br != nil {
		h.Set(echo.HeaderVary, echo.HeaderAcceptEncoding)
		if acceptsBrotli(c.Request().Header.Get(echo.HeaderAcceptEncoding)) {
			h.Set(echo.HeaderContentEncoding, "br")
			body = f.br
		}
	}
	return c.Blob(status, f.contentType, body)
}

func acceptsBrotli(header string) bool {
	for part := range strings.SplitSeq(header, ",") {
		coding, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if strings.TrimSpace(coding) == "br" {
			return strings.ReplaceAll(params, " ", "") != "q=0"
		}
	}
	return false
}
