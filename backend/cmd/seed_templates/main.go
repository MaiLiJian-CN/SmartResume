package main

import (
	"flag"
	"log"

	"smartresume-backend/config"
	"smartresume-backend/internal/services"
)

func main() {
	dir := flag.String("dir", "./storage/templates", "template seed directory containing *.json files")
	flag.Parse()

	cfg := config.Load()
	db := services.InitDB(cfg)

	n, err := services.SeedTemplatesFromDir(db, *dir)
	if err != nil {
		log.Fatalf("seed templates failed: %v", err)
	}
	log.Printf("seeded templates: %d", n)
}
