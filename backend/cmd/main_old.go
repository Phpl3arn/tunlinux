package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"tun-linux/internal/config"
	"tun-linux/internal/database"
	"tun-linux/internal/router"
)

func main() {
	// Config yükle
	cfg := config.Load()

	// Database bağlantısı
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	fmt.Println("✅ PostgreSQL bağlantısı başarılı!")

	// Router oluştur ve başlat
	r := router.Setup(db, cfg.JWTSecret, cfg.AllowedOrigins)

	log.Printf("🚀 Sunucu hazır: http://localhost%s/", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Server start failed: %v", err)
	}
}
