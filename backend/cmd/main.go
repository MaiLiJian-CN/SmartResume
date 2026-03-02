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
	if cfg.Env != "dev" && (cfg.JwtSecret == "" || cfg.JwtSecret == "dev-secret") {
		log.Fatal("JWT_SECRET must be set in non-dev environments")
	}

	db := services.InitDB(cfg)
	if err := services.EnsureTemplates(db); err != nil {
		log.Fatalf("ensure templates failed: %v", err)
	}
	handlers.Init(cfg)

	r := router.New(cfg)

	addr := cfg.ServerAddr()
	log.Printf("SmartResume backend listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
