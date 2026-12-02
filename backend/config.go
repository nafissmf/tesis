package main

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// config dibaca sekali dari environment (.env) saat aplikasi start.
type config struct {
	Port          string
	DSN           string
	CORSOrigin    string
	IPHashSalt    string
	AdminUser     string
	AdminKey      string
	TargetRespond int
}

var cfg config

// loadConfig membaca seluruh konfigurasi dari environment.
// Variabel wajib yang kosong menghentikan aplikasi agar tidak jalan dengan nilai bawaan yang tidak aman.
func loadConfig() {
	var missing []string
	need := func(key string) string {
		v := strings.TrimSpace(os.Getenv(key))
		if v == "" {
			missing = append(missing, key)
		}
		return v
	}

	cfg.Port = env("PORT", "8080")
	cfg.AdminUser = need("ADMIN_USER")
	cfg.AdminKey = need("ADMIN_KEY")
	cfg.IPHashSalt = need("IP_HASH_SALT")
	cfg.CORSOrigin = strings.TrimRight(strings.TrimSpace(os.Getenv("CORS_ORIGIN")), "/")

	target, err := strconv.Atoi(env("TARGET_RESPONDEN", "0"))
	if err != nil || target < 0 {
		log.Fatal("TARGET_RESPONDEN harus berupa angka >= 0")
	}
	cfg.TargetRespond = target

	if dsn := strings.TrimSpace(os.Getenv("MYSQL_DSN")); dsn != "" {
		cfg.DSN = dsn
	} else {
		host, port := need("DB_HOST"), env("DB_PORT", "3306")
		name, user := need("DB_NAME"), need("DB_USER")
		pass := os.Getenv("DB_PASSWORD")
		tz := env("TZ", "Asia/Jakarta")
		cfg.DSN = fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=%s",
			user, pass, host, port, name, url.QueryEscape(tz))
	}

	if len(missing) > 0 {
		log.Fatalf("environment wajib belum diisi: %s", strings.Join(missing, ", "))
	}
}
