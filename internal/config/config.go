// Package config loads the blog configuration once, from BLOG_* environment
// variables and an optional yaml file, into a validated Config. It is the
// only package that reads viper or the environment.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/spf13/afero"
	"github.com/spf13/viper"
)

// EnvPrefix is the prefix of every environment variable the blog reads.
const EnvPrefix = "BLOG"

// Config is the whole blog configuration.
type Config struct {
	Addr string `mapstructure:"addr"`
	// MetricsAddr serves Prometheus metrics; empty turns them off.
	MetricsAddr string `mapstructure:"metrics_addr"`
	LogLevel    string `mapstructure:"log_level"`
}

// Load reads the defaults, then blog.yaml in the working directory or the
// file given, both from fsys, then the environment. A missing default file
// is fine; a missing file that was asked for is an error.
func Load(fsys afero.Fs, file string) (Config, error) {
	v := viper.New()
	v.SetFs(fsys)
	v.SetDefault("addr", ":8080")
	v.SetDefault("metrics_addr", ":9101")
	v.SetDefault("log_level", "info")
	v.SetEnvPrefix(EnvPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AllowEmptyEnv(true)
	v.AutomaticEnv()

	if file != "" {
		v.SetConfigFile(file)
	} else {
		v.SetConfigName("blog")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
	}
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if file != "" || !errors.As(err, &notFound) {
			return Config{}, fmt.Errorf("read config: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate reports the first invalid setting.
func (c Config) Validate() error {
	if c.Addr == "" {
		return errors.New("addr is required")
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(c.LogLevel)); err != nil {
		return fmt.Errorf("log_level %q: want debug, info, warn or error", c.LogLevel)
	}
	return nil
}

// Level is LogLevel parsed; call Validate first.
func (c Config) Level() slog.Level {
	var level slog.Level
	_ = level.UnmarshalText([]byte(c.LogLevel))
	return level
}
