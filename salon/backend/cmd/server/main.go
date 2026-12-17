package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"salon/internal/config"
	"salon/internal/db"
	"salon/internal/router"
)

func main() {
	cfg := config.Load()

	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	defer conn.Close()

	if err := db.SeedIfEmpty(conn); err != nil {
		log.Fatalf("database seed failed: %v", err)
	}

	handler := router.New(router.Deps{
		DB:     conn,
		Config: cfg,
		Now:    time.Now,
	})

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var ln net.Listener
	if cfg.UnixSocket != "" {
		if sockDir := filepath.Dir(cfg.UnixSocket); sockDir != "" && sockDir != "." {
			_ = os.MkdirAll(sockDir, 0o700)
		}
		_ = os.Remove(cfg.UnixSocket)
		ln, err = net.Listen("unix", cfg.UnixSocket)
		if err != nil {
			log.Fatalf("unix socket listen error: %v", err)
		}
		_ = os.Chmod(cfg.UnixSocket, 0o600)
		defer os.Remove(cfg.UnixSocket)
		log.Printf("DnyansonsDesk Salon SaaS backend listening on unix://%s (db: %s)", cfg.UnixSocket, cfg.DBPath)
	} else {
		srv.Addr = ":" + cfg.Port
		ln, err = net.Listen("tcp", srv.Addr)
		if err != nil {
			log.Fatalf("tcp listen error: %v", err)
		}
		log.Printf("DnyansonsDesk Salon SaaS backend listening on http://localhost%s (db: %s)", srv.Addr, cfg.DBPath)
	}

	errCh := make(chan error, 1)
	go func() {
		if serveErr := srv.Serve(ln); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
		close(errCh)
	}()

	select {
	case serveErr := <-errCh:
		if serveErr != nil {
			log.Fatalf("server error: %v", serveErr)
		}
	case <-sigCtx.Done():
		log.Printf("shutting down gracefully...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown error: %v", err)
		}
	}
}
