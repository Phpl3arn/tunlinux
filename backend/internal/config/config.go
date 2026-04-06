package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Port              string
	DatabaseURL       string
	JWTSecret         string
	AllowedOrigins    []string
	Environment       string
	GPGKeyPath        string
	MirrorBaseURL     string
}

func Load() *Config {
	// Database URL'yi environment variable'lardan oluştur
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "tun")
	dbPassword := getEnv("DB_PASSWORD", "tun")
	dbName := getEnv("DB_NAME", "tunlinux")
	databaseURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPassword, dbHost, dbPort, dbName)

	origins := getEnv("ALLOWED_ORIGINS", "http://localhost:3000,https://tunlinux.org")
	
	return &Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    databaseURL,
		JWTSecret:      getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		AllowedOrigins: strings.Split(origins, ","),
		Environment:    getEnv("ENVIRONMENT", "development"),
		GPGKeyPath:     getEnv("GPG_KEY_PATH", "/etc/tun/signing-key.gpg"),
		MirrorBaseURL:  getEnv("MIRROR_BASE_URL", "https://mirror.tunlinux.org"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
