package main

import (
    "log"

    "smartresume-backend/config"
    "smartresume-backend/internal/handlers"
    "smartresume-backend/internal/router"
    "smartresume-backend/internal/services"
)

func main() {
    cfg := config.Load()

    services.InitDB(cfg)
    handlers.Init(cfg)

    r := router.New(cfg)

    addr := cfg.ServerAddr()
    log.Printf("SmartResume backend listening on %s", addr)
    if err := r.Run(addr); err != nil {
        log.Fatalf("server error: %v", err)
    }
}
