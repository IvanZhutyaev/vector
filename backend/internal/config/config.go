package config

import (
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	AIBaseURL    string
	DatabaseURL  string
	CORSOrigin   string
}

func Load() Config {
	loadEnvFiles()
	return Config{
		Port:        getenv("BACKEND_PORT", "8080"),
		AIBaseURL:   getenv("AI_BASE_URL", "http://localhost:8000"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		CORSOrigin:  getenv("CORS_ORIGIN", "*"),
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// loadEnvFiles ищет .env от текущей директории вверх, чтобы go run работал
// и из backend/, и из корня репозитория. Уже заданные переменные не перетираются.
func loadEnvFiles() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for range 5 {
		_ = godotenv.Load(filepath.Join(dir, ".env"))
		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
}
