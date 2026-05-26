package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	ModelApiKey string
	AIModel     string
}

// set required config and verify if api_key is present
func Load() (Config, error) {
	_ = godotenv.Load()
	cfg := Config{
		Port:        getEnv("PORT", "8080"),
		ModelApiKey: os.Getenv("GEMINI_API_KEY"),
		AIModel:     getEnv("GEMINI_MODEL", "gemini-3.5-flash"),
	}

	if cfg.ModelApiKey == "" {
		return Config{}, errors.New("API_KEY is required")
	}

	return cfg, nil
}

// interact with os to get environmental variables
func getEnv(key string, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}
