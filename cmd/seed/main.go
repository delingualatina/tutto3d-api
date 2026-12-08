package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"

	"github.com/joho/godotenv"
	"tutto3d-api/internal/config"
	"tutto3d-api/internal/db"
	"tutto3d-api/internal/models"
	"tutto3d-api/internal/repository"
)

func main() {
	_ = godotenv.Load()

	filePath := flag.String("file", "../lumina3D/src/data/products.json", "Path to products.json seed file")
	flag.Parse()

	cfg := config.Load()
	ctx := context.Background()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}

	raw, err := os.ReadFile(*filePath)
	if err != nil {
		log.Fatalf("read seed file %q: %v", *filePath, err)
	}

	var products []models.Product
	if err := json.Unmarshal(raw, &products); err != nil {
		log.Fatalf("parse seed JSON: %v", err)
	}

	repo := repository.NewPostgresProductRepo(pool)
	for i := range products {
		if err := products[i].NormalizeAndValidate(); err != nil {
			log.Fatalf("invalid product at index %d (%s): %v", i, products[i].Name, err)
		}
		saved, err := repo.Upsert(ctx, &products[i])
		if err != nil {
			log.Fatalf("upsert product %q: %v", products[i].ID, err)
		}
		log.Printf("seeded: %s (%s)", saved.Name, saved.ID)
	}

	log.Printf("done! seeded %d products into Supabase PostgreSQL.", len(products))
}
