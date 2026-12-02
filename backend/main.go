package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
)

type respondent struct {
	Nama         string         `json:"nama"`
	NIM          string         `json:"nim"`
	Jurusan      string         `json:"jurusan"`
	Fakultas     string         `json:"fakultas"`
	JenisKelamin string         `json:"jenis_kelamin"`
	Jenjang      string         `json:"jenjang"`
	Frekuensi    string         `json:"frekuensi"`
	LamaPakai    string         `json:"lama_pakai"`
	Consent      bool           `json:"consent"`
	Answers      map[string]int `json:"answers"`
}

type item struct {
	Code      string `json:"code"`
	Construct string `json:"construct"`
	Statement string `json:"statement"`
}

var db *sql.DB

func main() {
	loadConfig()
	var err error
	db, err = sql.Open("mysql", cfg.DSN)
	if err != nil {
		log.Fatal(err)
	}
	db.SetConnMaxLifetime(3 * time.Minute)
	db.SetMaxOpenConns(10)
	if err = db.Ping(); err != nil {
		log.Fatalf("database tidak dapat dihubungkan: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", health)
	mux.HandleFunc("GET /api/items", getItems)
	mux.HandleFunc("POST /api/respondents", createRespondent)
	mux.HandleFunc("GET /api/admin/stats", adminOnly(adminStats))
	mux.HandleFunc("GET /api/admin/export", adminOnly(adminExport))
	mux.HandleFunc("GET /api/admin/pls", adminOnly(adminPLS))
	mux.HandleFunc("GET /api/admin/respondents", adminOnly(adminList))
	mux.HandleFunc("PUT /api/admin/respondents/{id}", adminOnly(adminUpdate))
	mux.HandleFunc("DELETE /api/admin/respondents/{id}", adminOnly(adminDelete))
	log.Printf("API berjalan di port %s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, cors(mux)))
}

func health(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, http.StatusOK, map[string]string{"status": "ok"})
}

func getItems(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT code, construct, statement FROM items ORDER BY code")
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	items := []item{}
	for rows.Next() {
		var x item
		if err := rows.Scan(&x.Code, &x.Construct, &x.Statement); err != nil {
			serverError(w, err)
			return
		}
		items = append(items, x)
	}
	jsonResponse(w, http.StatusOK, items)
}

func createRespondent(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var input respondent
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		clientError(w, "Format data tidak valid.")
		return
	}
	if err := validate(input); err != nil {
		clientError(w, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback()
	hash := sha256.Sum256([]byte(clientIP(r) + cfg.IPHashSalt))
	result, err := tx.ExecContext(ctx, `INSERT INTO respondents (nama,nim,jurusan,fakultas,jenis_kelamin,jenjang,frekuensi,lama_pakai,consent,ip_hash) VALUES (?,?,?,?,?,?,?,?,?,?)`, input.Nama, input.NIM, input.Jurusan, input.Fakultas, input.JenisKelamin, input.Jenjang, input.Frekuensi, input.LamaPakai, input.Consent, hex.EncodeToString(hash[:]))
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			clientError(w, "NIM ini sudah mengisi kuesioner.")
			return
		}
		serverError(w, err)
		return
	}
	id, _ := result.LastInsertId()
	stmt, err := tx.PrepareContext(ctx, "INSERT INTO answers (respondent_id,item_code,value) VALUES (?,?,?)")
	if err != nil {
		serverError(w, err)
		return
	}
	defer stmt.Close()
	for code, value := range input.Answers {
		if _, err := stmt.ExecContext(ctx, id, code, value); err != nil {
			serverError(w, err)
			return
		}
	}
	if err = tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	jsonResponse(w, http.StatusCreated, map[string]any{"message": "Terima kasih, jawaban Anda berhasil disimpan.", "id": id})
}

func validate(x respondent) error {
	fields := map[string]string{"nama": x.Nama, "nim": x.NIM, "jurusan": x.Jurusan, "fakultas": x.Fakultas, "jenis kelamin": x.JenisKelamin, "jenjang": x.Jenjang, "frekuensi": x.Frekuensi, "lama penggunaan": x.LamaPakai}
	for name, value := range fields {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("Kolom %s wajib diisi.", name)
		}
	}
	if !x.Consent {
		return errors.New("Persetujuan responden wajib diberikan.")
	}
	if len(x.Answers) != 29 {
		return errors.New("Mohon jawab seluruh 29 pernyataan.")
	}
	for _, value := range x.Answers {
		if value < 1 || value > 7 {
			return errors.New("Nilai jawaban harus antara 1 sampai 7.")
		}
	}
	return nil
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Di balik nginx (same-origin) CORS tidak diperlukan; header hanya dikirim bila CORS_ORIGIN diisi.
		if cfg.CORSOrigin != "" {
			w.Header().Set("Access-Control-Allow-Origin", cfg.CORSOrigin)
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Admin-Key, X-Admin-User")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
func jsonResponse(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}
func clientError(w http.ResponseWriter, msg string) {
	jsonResponse(w, http.StatusBadRequest, map[string]string{"error": msg})
}
func serverError(w http.ResponseWriter, err error) {
	log.Println(err)
	jsonResponse(w, http.StatusInternalServerError, map[string]string{"error": "Terjadi gangguan pada server. Silakan coba lagi."})
}
func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// clientIP mengambil IP asli dari header yang diisi nginx, lalu fallback ke RemoteAddr.
func clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		return ip
	}
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	return ip
}
