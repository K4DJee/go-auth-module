package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost        string
	DBUser        string
	DBPassword    string
	DBName        string
	DBPort        string
	DBSSLMode     string
	ServerPort    string
	AccessSecret  string
	RefreshSecret string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
}

func Load() *Config {
	if err := godotenv.Load("../../.env"); err != nil {
		log.Println("No .env file found")
	}

	accessTTL, refreshTTL, err := parseTTLs()
	if err != nil {
		log.Fatalf("Error parsing: %s", err)
	}

	return &Config{
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBUser:        getEnv("DB_USER", "postgres"),
		DBPassword:    getEnv("DB_PASSWORD", "postgres"),
		DBName:        getEnv("DB_NAME", "auth_module"),
		DBPort:        getEnv("DB_PORT", "5432"),
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		AccessSecret:  getEnv("AccessSecret", ""),
		RefreshSecret: getEnv("RefreshSecret", ""),
		AccessTTL:     accessTTL,
		RefreshTTL:    refreshTTL,
	}
}

func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		c.DBHost, c.DBUser, c.DBPassword, c.DBName, c.DBPort,
	)
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	} else {
		return value
	}
}

func parseTTLs() (time.Duration, time.Duration, error) {
	accessTTL, err := time.ParseDuration(getEnv("AccessTTL", "15m"))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid AccessTTL: %w", err)
	}

	refreshTTL, err := time.ParseDuration(getEnv("RefreshTTL", "168h"))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid RefreshTTL: %w", err)
	}
	return accessTTL, refreshTTL, nil
}
