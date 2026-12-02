package main

import (
	"crypto/subtle"
	"encoding/csv"
	"encoding/json"
	"errors"
	"strings"

	"fmt"
	"github.com/go-sql-driver/mysql"
	"net/http"
	"os"
	"strconv"
	"time"
)

type kv struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
}

// adminOnly menolak request tanpa header X-Admin-Key yang cocok dengan ADMIN_KEY.
func adminOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := os.Getenv("ADMIN_KEY")
		user := env("ADMIN_USER", "nafis")
		if key == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Admin-Key")), []byte(key)) != 1 || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Admin-User")), []byte(user)) != 1 {
			jsonResponse(w, http.StatusUnauthorized, map[string]string{"error": "Username atau password salah."})
			return
		}
		next(w, r)
	}
}

func groupCount(q string) ([]kv, error) {
	rows, err := db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []kv{}
	for rows.Next() {
		var x kv
		if err := rows.Scan(&x.Label, &x.Value); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func adminStats(w http.ResponseWriter, r *http.Request) {
	var total int
	var first, last *string
	if err := db.QueryRow("SELECT COUNT(*), MIN(submitted_at), MAX(submitted_at) FROM respondents").Scan(&total, &first, &last); err != nil {
		serverError(w, err)
		return
	}
	queries := map[string]string{
		"per_hari":      "SELECT DATE_FORMAT(submitted_at,'%Y-%m-%d'), COUNT(*) FROM respondents GROUP BY 1 ORDER BY 1",
		"per_fakultas":  "SELECT fakultas, COUNT(*) FROM respondents GROUP BY 1 ORDER BY 2 DESC",
		"per_angkatan":  "SELECT COALESCE(CAST(angkatan AS CHAR),'-'), COUNT(*) FROM respondents GROUP BY 1 ORDER BY 1",
		"per_jenjang":   "SELECT COALESCE(jenjang,'Lainnya'), COUNT(*) FROM respondents GROUP BY 1 ORDER BY 2 DESC",
		"rata_konstruk": "SELECT i.construct, ROUND(AVG(a.value),2) FROM answers a JOIN items i ON i.code=a.item_code GROUP BY 1 ORDER BY 1",
	}
	res := map[string]any{"total": total, "pertama": first, "terakhir": last}
	for k, q := range queries {
		v, err := groupCount(q)
		if err != nil {
			serverError(w, err)
			return
		}
		res[k] = v
	}
	target, _ := strconv.Atoi(env("TARGET_RESPONDEN", "267"))
	res["target"] = target

	rows, err := db.Query("SELECT nama,nim,jurusan,fakultas,DATE_FORMAT(submitted_at,'%Y-%m-%d %H:%i') FROM respondents ORDER BY submitted_at DESC, id DESC LIMIT 15")
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	latest := []map[string]string{}
	for rows.Next() {
		var a, b, c, d, e string
		if err := rows.Scan(&a, &b, &c, &d, &e); err != nil {
			serverError(w, err)
			return
		}
		latest = append(latest, map[string]string{"nama": a, "nim": b, "jurusan": c, "fakultas": d, "waktu": e})
	}
	res["terbaru"] = latest
	jsonResponse(w, http.StatusOK, res)
}

func adminExport(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT * FROM v_export_wide ORDER BY id")
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="kuesioner.csv"`)
	cw := csv.NewWriter(w)
	cw.Write(cols)
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return
		}
		rec := make([]string, len(cols))
		for i, v := range vals {
			switch x := v.(type) {
			case nil:
			case time.Time:
				rec[i] = x.Format("2006-01-02 15:04:05")
			case []byte:
				rec[i] = string(x)
			default:
				rec[i] = fmtAny(x)
			}
		}
		cw.Write(rec)
	}
	cw.Flush()
}

func fmtAny(v any) string { return fmt.Sprint(v) }

type adminRespondent struct {
	ID           int            `json:"id"`
	Nama         string         `json:"nama"`
	NIM          string         `json:"nim"`
	Jurusan      string         `json:"jurusan"`
	Fakultas     string         `json:"fakultas"`
	Angkatan     *int           `json:"angkatan"`
	JenisKelamin *string        `json:"jenis_kelamin"`
	Jenjang      *string        `json:"jenjang"`
	Frekuensi    *string        `json:"frekuensi"`
	LamaPakai    *string        `json:"lama_pakai"`
	Waktu        string         `json:"waktu"`
	Answers      map[string]int `json:"answers"`
}

func adminList(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT id,nama,nim,jurusan,fakultas,angkatan,jenis_kelamin,jenjang,frekuensi,lama_pakai,DATE_FORMAT(submitted_at,'%Y-%m-%d %H:%i') FROM respondents ORDER BY id")
	if err != nil {
		serverError(w, err)
		return
	}
	defer rows.Close()
	list := []*adminRespondent{}
	byID := map[int]*adminRespondent{}
	for rows.Next() {
		x := &adminRespondent{Answers: map[string]int{}}
		if err := rows.Scan(&x.ID, &x.Nama, &x.NIM, &x.Jurusan, &x.Fakultas, &x.Angkatan, &x.JenisKelamin, &x.Jenjang, &x.Frekuensi, &x.LamaPakai, &x.Waktu); err != nil {
			serverError(w, err)
			return
		}
		list = append(list, x)
		byID[x.ID] = x
	}
	ar, err := db.Query("SELECT respondent_id,item_code,value FROM answers")
	if err != nil {
		serverError(w, err)
		return
	}
	defer ar.Close()
	for ar.Next() {
		var id, v int
		var code string
		if err := ar.Scan(&id, &code, &v); err != nil {
			serverError(w, err)
			return
		}
		if x := byID[id]; x != nil {
			x.Answers[code] = v
		}
	}
	jsonResponse(w, http.StatusOK, list)
}

func nullIfEmpty(s *string) any {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	return *s
}

func adminUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		clientError(w, "ID tidak valid.")
		return
	}
	var in adminRespondent
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in); err != nil {
		clientError(w, "Format data tidak valid.")
		return
	}
	if strings.TrimSpace(in.Nama) == "" || strings.TrimSpace(in.NIM) == "" || strings.TrimSpace(in.Jurusan) == "" || strings.TrimSpace(in.Fakultas) == "" {
		clientError(w, "Nama, NIM, jurusan, dan fakultas wajib diisi.")
		return
	}
	for _, v := range in.Answers {
		if v < 1 || v > 7 {
			clientError(w, "Nilai jawaban harus antara 1 sampai 7.")
			return
		}
	}
	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		serverError(w, err)
		return
	}
	defer tx.Rollback()
	_, err = tx.Exec(`UPDATE respondents SET nama=?,nim=?,jurusan=?,fakultas=?,angkatan=?,jenis_kelamin=?,jenjang=?,frekuensi=?,lama_pakai=? WHERE id=?`,
		strings.TrimSpace(in.Nama), strings.TrimSpace(in.NIM), strings.TrimSpace(in.Jurusan), strings.TrimSpace(in.Fakultas), in.Angkatan,
		nullIfEmpty(in.JenisKelamin), nullIfEmpty(in.Jenjang), nullIfEmpty(in.Frekuensi), nullIfEmpty(in.LamaPakai), id)
	if err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && me.Number == 1062 {
			clientError(w, "NIM ini sudah dipakai responden lain.")
			return
		}
		if errors.As(err, &me) && (me.Number == 1265 || me.Number == 1366) {
			clientError(w, "Nilai pilihan tidak sesuai opsi yang tersedia.")
			return
		}
		serverError(w, err)
		return
	}
	for code, v := range in.Answers {
		if _, err := tx.Exec("INSERT INTO answers (respondent_id,item_code,value) VALUES (?,?,?) ON DUPLICATE KEY UPDATE value=VALUES(value)", id, code, v); err != nil {
			clientError(w, "Kode pertanyaan "+code+" tidak dikenal.")
			return
		}
	}
	if err := tx.Commit(); err != nil {
		serverError(w, err)
		return
	}
	jsonResponse(w, http.StatusOK, map[string]string{"message": "Tersimpan."})
}

func adminDelete(w http.ResponseWriter, r *http.Request) {
	if _, err := db.Exec("DELETE FROM respondents WHERE id=?", r.PathValue("id")); err != nil {
		serverError(w, err)
		return
	}
	jsonResponse(w, http.StatusOK, map[string]string{"message": "Terhapus."})
}
