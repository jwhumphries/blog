package main

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/labstack/echo/v5"

	"github.com/jwhumphries/blog/internal/metrics"
	"github.com/jwhumphries/blog/internal/site"
)

type testApp struct {
	e    *echo.Echo
	logs *bytes.Buffer
}

func newTestApp(t *testing.T) testApp {
	t.Helper()
	logs := &bytes.Buffer{}
	e := newServer(slog.New(slog.NewJSONHandler(logs, nil)), mustSite(t), metrics.New())
	return testApp{e: e, logs: logs}
}

func (a testApp) get(path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	a.e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestHealthz(t *testing.T) {
	app := newTestApp(t)

	rec := app.get("/healthz")

	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("healthz = %d %s, want 200 {\"status\":\"ok\"}", rec.Code, rec.Body)
	}
	if strings.Contains(app.logs.String(), "/healthz") {
		t.Fatalf("healthz was request-logged: %s", app.logs)
	}
}

func TestServesSiteWithSecureHeaders(t *testing.T) {
	app := newTestApp(t)

	rec := app.get("/")

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "home") {
		t.Fatalf("GET / = %d %s, want the home page", rec.Code, rec.Body)
	}
	if got := rec.Header().Get(echo.HeaderXContentTypeOptions); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if !strings.Contains(app.logs.String(), `"msg":"request","method":"GET","path":"/","status":200`) {
		t.Fatalf("request log missing GET /: %s", app.logs)
	}
}

func TestMetricsServer(t *testing.T) {
	m := metrics.New()
	e := newServer(slog.New(slog.DiscardHandler), mustSite(t), m)
	e.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	rec := httptest.NewRecorder()
	newMetricsServer(m).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `http_requests_total{method="GET",path="/",status="200"} 1`) {
		t.Fatalf("/metrics = %d, want the counted request:\n%s", rec.Code, rec.Body)
	}
}

func mustSite(t *testing.T) *site.Site {
	t.Helper()
	s, err := site.Load(fstest.MapFS{"index.html": {Data: []byte("<html>home</html>")}})
	if err != nil {
		t.Fatal(err)
	}
	return s
}
