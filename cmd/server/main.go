package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"tutto3d-api/internal/config"
	"tutto3d-api/internal/db"
	"tutto3d-api/internal/handlers"
	"tutto3d-api/internal/middleware"
	"tutto3d-api/internal/repository"
	"tutto3d-api/internal/storage"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()
	ctx := context.Background()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	if cfg.AutoMigrate {
		if err := db.Migrate(ctx, pool); err != nil {
			log.Fatalf("database migration failed: %v", err)
		}
		log.Println("database schema verified")
	}

	repo := repository.NewPostgresProductRepo(pool)
	productHandler := handlers.NewProductHandler(repo, cfg.AdminAPIKey)

	storageClient := storage.NewSupabaseStorage(cfg.SupabaseURL, cfg.SupabaseServiceKey, cfg.SupabaseStorageBucket)
	if storageClient.IsConfigured() {
		if err := storageClient.EnsureBucket(ctx); err != nil {
			log.Printf("warning: could not verify Supabase Storage bucket %q: %v", storageClient.Bucket(), err)
		} else {
			log.Printf("supabase storage bucket %q ready", storageClient.Bucket())
		}
	}
	storageHandler := handlers.NewStorageHandler(storageClient, cfg.AdminAPIKey)

	mux := http.NewServeMux()
	productHandler.RegisterRoutes(mux)
	storageHandler.RegisterRoutes(mux)

	var handler http.Handler = mux
	handler = middleware.CORS(cfg.AllowedOrigins)(handler)
	handler = middleware.Logger(handler)
	handler = middleware.Recovery(handler)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("tutto3d-api listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
