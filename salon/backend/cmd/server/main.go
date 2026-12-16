package main

import (
	"log"
	"net/http"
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

	addr := ":" + cfg.Port
	log.Printf("DnyansonsDesk Salon SaaS backend listening on http://localhost%s (db: %s)", addr, cfg.DBPath)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
