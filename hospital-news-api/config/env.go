package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// EnvConfig holds application environment variables.
type EnvConfig struct {
	AppPort          string
	AppEnv           string
	DatabaseURL      string
	JWTSecret        string
	JWTRefreshSecret string
	SupabaseURL      string
	SupabaseKey      string
	SupabaseBucket   string
}

// LoadEnv loads variables from .env (if present) and returns EnvConfig.
func LoadEnv() *EnvConfig {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from system environment")
	}

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-in-production"
	}

	jwtRefreshSecret := os.Getenv("JWT_REFRESH_SECRET")
	if jwtRefreshSecret == "" {
		jwtRefreshSecret = "dev-refresh-secret-change-in-production"
	}

	supabaseBucket := os.Getenv("SUPABASE_BUCKET")
	if supabaseBucket == "" {
		supabaseBucket = "article-images"
	}

	return &EnvConfig{
		AppPort:          port,
		AppEnv:           env,
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		JWTSecret:        jwtSecret,
		JWTRefreshSecret: jwtRefreshSecret,
		SupabaseURL:      os.Getenv("SUPABASE_URL"),
		SupabaseKey:      os.Getenv("SUPABASE_KEY"),
		SupabaseBucket:   supabaseBucket,
	}
}
