package config_test

import (
	"path/filepath"
	"testing"

	"github.com/spf13/afero"

	"github.com/jwhumphries/blog/internal/config"
)

func TestDefaults(t *testing.T) {
	cfg, err := config.Load(afero.NewMemMapFs(), "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := config.Config{Addr: ":8080", MetricsAddr: ":9101", LogLevel: "info"}
	if cfg != want {
		t.Fatalf("cfg = %+v, want %+v", cfg, want)
	}
}

func TestEnvironmentOverrides(t *testing.T) {
	t.Setenv("BLOG_ADDR", ":9000")
	t.Setenv("BLOG_METRICS_ADDR", "")
	t.Setenv("BLOG_LOG_LEVEL", "debug")

	cfg, err := config.Load(afero.NewMemMapFs(), "")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Addr != ":9000" || cfg.MetricsAddr != "" || cfg.LogLevel != "debug" {
		t.Fatalf("cfg = %+v, want env values", cfg)
	}
}

func TestFile(t *testing.T) {
	fsys := afero.NewMemMapFs()
	path, err := filepath.Abs("blog.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := afero.WriteFile(fsys, path, []byte("log_level: warn\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load(fsys, "")
	if err != nil || cfg.LogLevel != "warn" {
		t.Fatalf("cfg = %+v, err %v; want log_level warn from blog.yaml", cfg, err)
	}
	if _, err := config.Load(fsys, "missing.yaml"); err == nil {
		t.Fatal("Load(missing.yaml) succeeded, want an error")
	}
}

func TestValidate(t *testing.T) {
	for name, cfg := range map[string]config.Config{
		"no addr":   {LogLevel: "info"},
		"bad level": {Addr: ":8080", LogLevel: "loud"},
	} {
		if cfg.Validate() == nil {
			t.Errorf("%s: Validate passed, want an error", name)
		}
	}
}
