package config

import (
	"os"
	"strings"
)

type Config struct {
	Port                  string
	DatabaseURL           string
	AdminAPIKey           string
	AllowedOrigins        []string
	AutoMigrate           bool
	SupabaseURL           string
	SupabaseServiceKey    string
	SupabaseStorageBucket string
}

func Load() Config {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	rawOrigins := strings.TrimSpace(os.Getenv("ALLOWED_ORIGINS"))
	var origins []string
	if rawOrigins == "" {
		origins = []string{"http://localhost:3000", "http://localhost:3001"}
	} else {
		for _, o := range strings.Split(rawOrigins, ",") {
			trimmed := strings.TrimSpace(o)
			if trimmed != "" {
				origins = append(origins, trimmed)
			}
		}
	}

	autoMigrate := true
	if strings.EqualFold(strings.TrimSpace(os.Getenv("AUTO_MIGRATE")), "false") {
		autoMigrate = false
	}

	bucket := strings.TrimSpace(os.Getenv("SUPABASE_STORAGE_BUCKET"))
	if bucket == "" {
		bucket = "products"
	}

	return Config{
		Port:                  port,
		DatabaseURL:           strings.TrimSpace(os.Getenv("DATABASE_URL")),
		AdminAPIKey:           strings.TrimSpace(os.Getenv("ADMIN_API_KEY")),
		AllowedOrigins:        origins,
		AutoMigrate:           autoMigrate,
		SupabaseURL:           strings.TrimRight(strings.TrimSpace(os.Getenv("SUPABASE_URL")), "/"),
		SupabaseServiceKey:    strings.TrimSpace(os.Getenv("SUPABASE_SERVICE_ROLE_KEY")),
		SupabaseStorageBucket: bucket,
	}
}
