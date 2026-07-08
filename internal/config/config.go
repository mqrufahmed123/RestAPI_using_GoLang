package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port           string
	DBPath         string
	JWTSecret      []byte
	JWTExpiration  time.Duration
}

func LoadConfig() *Config {
	port := getEnv("PORT", "8080")
	dbPath := getEnv("DB_PATH", "./app.db")
	jwtSecretStr := getEnv("JWT_SECRET", "super-secret-key-change-me-in-production")
	jwtExpStr := getEnv("JWT_EXPIRATION_HOURS", "24")

	jwtExpHours, err := strconv.Atoi(jwtExpStr)
	if err != nil {
		jwtExpHours = 24
	}

	return &Config{
		Port:          port,
		DBPath:        dbPath,
		JWTSecret:     []byte(jwtSecretStr),
		JWTExpiration: time.Duration(jwtExpHours) * time.Hour,
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
