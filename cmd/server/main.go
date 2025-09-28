package main

import (
    "log"
    "net/http"

    "star_blog/internal/config"
    "star_blog/internal/db"
    "star_blog/internal/server"
)

func main() {
    cfg := config.Load()

    if err := db.Init(cfg.MySQLDSN); err != nil {
        log.Fatalf("failed to connect database: %v", err)
    }

    r := server.NewRouter(cfg)

    srv := &http.Server{
        Addr:    ":" + cfg.Port,
        Handler: r,
    }

    log.Printf("server listening on :%s", cfg.Port)
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatalf("server error: %v", err)
    }
}


