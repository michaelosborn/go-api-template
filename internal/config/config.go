package config

import (
	"bonnet/api/internal/utils"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	IsLocal   string
	Port      string
	JWTSecret string
}

func NewConfig() Config {
	// get current project directory
	dir, err := os.Getwd()
	if err != nil {
		log.Fatal("Error getting current working directory")
	}

	envPath := filepath.Join(dir, ".env")
	if _, statErr := os.Stat(envPath); os.IsNotExist(statErr) {
		envPath = filepath.Join(dir, "..", ".env")
	}
	if err := godotenv.Load(envPath); err != nil {
		log.Println("Warning: .env file not loaded (using environment variables)")
	}

	return Config{
		IsLocal:   utils.Env("ENVIRONMENT", "production"),
		Port:      utils.Env("PORT", "80"),
		JWTSecret: utils.Env("JWT_SECRET", ""),
	}
}

func (c Config) IsDevelopment() bool {
	//if lowercase for comparison
	return strings.ToLower(c.IsLocal) == "development" ||
		strings.ToLower(c.IsLocal) == "dev" ||
		strings.ToLower(c.IsLocal) == "local"

}

func (c Config) IsProduction() bool {
	return strings.ToLower(c.IsLocal) == "production" ||
		strings.ToLower(c.IsLocal) == "prod"
}
