# Kuesioner Digilib UNDIP

## Menjalankan dengan Docker

Aplikasi menggunakan MySQL container yang sudah Anda jalankan; Docker Compose ini **tidak** membuat container database baru. Pastikan container MySQL memublikasikan port ke Windows host, misalnya `3306:3306`, lalu impor `init.sql` sekali saja.

1. Salin `.env.example` menjadi `.env` dan sesuaikan `MYSQL_DSN` dengan user, password, serta port container MySQL Anda.
2. Setelah Docker Desktop aktif, jalankan dari folder proyek:

```powershell
docker compose up --build -d
```

Buka `http://localhost:3000`. Frontend berjalan dalam mode produksi, sehingga responden tidak akan melihat layar pemuatan Nuxt/development. Untuk memantau log: `docker compose logs -f`.

Jika MySQL Anda tidak memublikasikan port tetapi berada di Docker network tertentu, beri tahu nama network-nya agar konfigurasi API dapat dihubungkan langsung ke network tersebut.

## Menjalankan tanpa Docker

Impor `init.sql` ke MySQL, lalu sesuaikan `MYSQL_DSN` bila kredensial database Anda berbeda.

```powershell
cd backend
go mod tidy
go run .
```

Di terminal lain:

```powershell
cd frontend
npm.cmd install
npm.cmd run dev
```

Frontend berjalan di `http://localhost:3000` dan API Go di `http://localhost:8080`.
