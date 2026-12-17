package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"golang.org/x/sync/errgroup"

	"github.com/jwhumphries/blog/internal/config"
	"github.com/jwhumphries/blog/internal/metrics"
	"github.com/jwhumphries/blog/internal/site"
	"github.com/jwhumphries/blog/internal/static"
	"github.com/jwhumphries/blog/version"
)

func runServer(ctx context.Context, cfg config.Config) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.Level()}))

	dist, err := static.Dist()
	if err != nil {
		return fmt.Errorf("open embedded site: %w", err)
	}
	s, err := site.Load(dist)
	if err != nil {
		return err
	}
	m := metrics.New()

	g, ctx := errgroup.WithContext(ctx)
	logger.InfoContext(ctx, "starting server", "addr", cfg.Addr, "version", version.Version)
	g.Go(func() error { return start(ctx, cfg.Addr, newServer(logger, s, m)) })
	if cfg.MetricsAddr != "" {
		logger.InfoContext(ctx, "starting metrics server", "addr", cfg.MetricsAddr)
		g.Go(func() error { return start(ctx, cfg.MetricsAddr, newMetricsServer(m)) })
	}
	return g.Wait()
}

func start(ctx context.Context, addr string, e *echo.Echo) error {
	return echo.StartConfig{
		Address:         addr,
		HideBanner:      true,
		HidePort:        true,
		GracefulTimeout: 10 * time.Second,
		BeforeServeFunc: func(s *http.Server) error {
			s.ReadHeaderTimeout = 10 * time.Second
			return nil
		},
	}.Start(ctx, e)
}

// newServer builds the site server. It has no side effects, so tests build
// it too.
func newServer(logger *slog.Logger, s *site.Site, m *metrics.Metrics) *echo.Echo {
	e := echo.NewWithConfig(echo.Config{
		Logger:      logger,
		IPExtractor: echo.ExtractIPFromXFFHeader(),
	})
	e.Use(middleware.Recover())
	e.Use(requestLogger(logger))
	e.Use(m.Middleware())
	e.Use(middleware.Secure())

	e.GET("/healthz", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	s.Register(e)
	return e
}

func newMetricsServer(m *metrics.Metrics) *echo.Echo {
	e := echo.New()
	e.GET("/metrics", echo.WrapHandler(m.Handler()))
	return e
}

func requestLogger(logger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			req := c.Request()
			if req.URL.Path == "/healthz" {
				return next(c)
			}
			method, path, start := req.Method, req.URL.Path, time.Now()
			err := next(c)
			_, status := echo.ResolveResponseStatus(c.Response(), err)
			logger.Info("request",
				"method", method,
				"path", path,
				"status", status,
				"duration", time.Since(start).String(),
			)
			return err
		}
	}
}
