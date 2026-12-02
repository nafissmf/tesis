# Kuesioner Digilib UNDIP

Arsitektur: `nginx` (port 80) → `/` ke frontend Nuxt, `/api` ke backend Go. Frontend dan API satu origin, jadi tidak perlu CORS atau URL API di frontend. Semua konfigurasi dari `.env`.

## Menjalankan dengan Docker

MySQL tidak dibuat oleh compose. Impor `init.sql` sekali ke MySQL Anda, dan pastikan network MySQL (`DB_NETWORK`) sudah ada.

```bash
cp .env.example .env            # development
cp .env.example.prod .env       # production (ganti semua CHANGE_ME)
docker compose up --build -d
docker compose logs -f
```

Nginx project tidak membuka port host; akses lewat `global_nginx_proxy` (lihat Production).

## Variabel .env

| Variabel | Keterangan |
|---|---|
| `DB_HOST` `DB_PORT` `DB_NAME` `DB_USER` `DB_PASSWORD` | Koneksi MySQL. `MYSQL_DSN` opsional menimpa semuanya |
| `DB_NETWORK` | Docker network tempat MySQL berada |
| `ADMIN_USER` `ADMIN_KEY` | Login admin (wajib) |
| `IP_HASH_SALT` | Salt hash IP responden (wajib) |
| `TARGET_RESPONDEN` | Target jumlah responden di dashboard |
| `TZ` | Timezone, default `Asia/Jakarta` |
| `CORS_ORIGIN` | Kosongkan bila lewat nginx |
| `NUXT_PUBLIC_API_BASE` | Kosong = same-origin |
| `GATEWAY_NETWORK` `SERVER_NAME` `CLIENT_MAX_BODY_SIZE` `PROXY_READ_TIMEOUT` | Nginx |

Backend berhenti saat start bila `ADMIN_USER`, `ADMIN_KEY`, `IP_HASH_SALT`, atau `DB_*` belum diisi.

## Production

- Server memakai `global_nginx_proxy` di port 80/443. Nginx project ini tidak membuka port host; pasang `deploy/global-nginx-kuesioner.conf` di global proxy dan samakan `GATEWAY_NETWORK` dengan network-nya.
- `api` dan `web` hanya terbuka di network internal project.
- Gunakan user MySQL khusus aplikasi, bukan `root`.

## Tanpa Docker

```bash
cd backend && export $(grep -v '^#' ../.env | xargs) && go run .
cd frontend && npm install && npm run dev   # /api diproksikan ke BACKEND_URL
```
