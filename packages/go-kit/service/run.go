package service

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc"
)

// Group runs long-lived components and stops them all when one fails or
// ctx ends.
type Group struct {
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	once   sync.Once
	err    error
}

// NewGroup derives a cancellable group from ctx.
func NewGroup(ctx context.Context) *Group {
	c, cancel := context.WithCancel(ctx)
	return &Group{ctx: c, cancel: cancel}
}

// Context is canceled when the group stops.
func (g *Group) Context() context.Context { return g.ctx }

// Go runs fn; a non-nil error stops the group.
func (g *Group) Go(fn func(ctx context.Context) error) {
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if err := fn(g.ctx); err != nil && !errors.Is(err, context.Canceled) {
			g.once.Do(func() { g.err = err })
			g.cancel()
		}
	}()
}

// Wait blocks until every component returned.
func (g *Group) Wait() error {
	g.wg.Wait()
	g.cancel()
	return g.err
}

// HTTP serves h on port and shuts down gracefully (10 s) when ctx ends.
func HTTP(port int, h http.Handler, logger *slog.Logger) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		srv := &http.Server{
			Addr:              fmt.Sprintf(":%d", port),
			Handler:           h,
			ReadHeaderTimeout: 5 * time.Second,
			IdleTimeout:       120 * time.Second,
		}
		errc := make(chan error, 1)
		go func() {
			logger.Info("http server listening", "addr", srv.Addr)
			errc <- srv.ListenAndServe()
		}()
		select {
		case err := <-errc:
			return fmt.Errorf("http server: %w", err)
		case <-ctx.Done():
			sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			return srv.Shutdown(sctx)
		}
	}
}

// GRPC serves s on port and stops gracefully when ctx ends.
func GRPC(port int, s *grpc.Server, logger *slog.Logger) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		var lc net.ListenConfig
		lis, err := lc.Listen(ctx, "tcp", fmt.Sprintf(":%d", port))
		if err != nil {
			return fmt.Errorf("grpc listen: %w", err)
		}
		errc := make(chan error, 1)
		go func() {
			logger.Info("grpc server listening", "addr", lis.Addr().String())
			errc <- s.Serve(lis)
		}()
		select {
		case err := <-errc:
			return fmt.Errorf("grpc server: %w", err)
		case <-ctx.Done():
			stopped := make(chan struct{})
			go func() { s.GracefulStop(); close(stopped) }()
			select {
			case <-stopped:
			case <-time.After(10 * time.Second):
				s.Stop()
			}
			return nil
		}
	}
}

// Every runs fn at interval until ctx ends, logging failures.
func Every(interval time.Duration, logger *slog.Logger, name string, fn func(ctx context.Context) error) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return nil
			case <-t.C:
				if err := fn(ctx); err != nil {
					logger.ErrorContext(ctx, "periodic task failed", "task", name, "error", err.Error())
				}
			}
		}
	}
}

// LoadDotEnv loads KEY=VALUE lines from the .env next to go.work, or from
// the dev-only .env.example when no .env exists, for native dev
// (`pnpm dev`, `pnpm db:migrate`). Variables already set win, and nothing
// happens outside a repo checkout (containers get env from compose).
func LoadDotEnv() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.work")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
	f, err := os.OpenInRoot(dir, ".env")
	if err != nil {
		if f, err = os.OpenInRoot(dir, ".env.example"); err != nil {
			return
		}
	}
	defer func() { _ = f.Close() }()
	applyDotEnv(bufio.NewScanner(f))
}

func applyDotEnv(sc *bufio.Scanner) {
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(strings.TrimPrefix(line, "export "), "=")
		if !ok {
			continue
		}
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
		}
		if _, set := os.LookupEnv(k); !set {
			_ = os.Setenv(k, v)
		}
	}
}
