# Learning Backend API

RESTful API sederhana menggunakan Gin dan GORM untuk mengelola data posts dan tasks.

## Prasyarat
- Go 1.22 atau lebih baru
- MySQL berjalan lokal (contoh DSN ada di `models/setup.go`)
- Opsional: [air](https://github.com/air-verse/air) untuk hot reload saat pengembangan

## Konfigurasi Database
- Default DSN di `models/setup.go`: `root:@tcp(127.0.0.1:3306)/db_go_api`
- Buat database-nya terlebih dahulu:
  ```sql
  CREATE DATABASE db_go_api;
  ```
- Jika user/password atau host berbeda, sesuaikan DSN di file tersebut.

## Menjalankan Proyek
1. Pasang dependency: `go mod tidy`
2. Jalankan sekali (tanpa hot reload): `go run main.go`
3. Mode pengembangan dengan hot reload (Windows/PowerShell):
   ```powershell
   go install github.com/air-verse/air@latest
   # pastikan %USERPROFILE%\go\bin ada di PATH
   mkdir tmp  # diperlukan karena output binary diarahkan ke tmp\main.exe
   air
   ```

Server berjalan pada `http://localhost:3000` (lihat `main.go`).

## Endpoint
- `GET /` � health check sederhana
- `GET /api/posts` � daftar posts
- `POST /api/posts` � buat post baru
- `GET /api/tasks` � daftar tasks
- `POST /api/tasks` � buat task baru (`dueDate` format `YYYY-MM-DD`)

### Contoh Payload
- Buat Post:
  ```json
  {
    "title": "Judul",
    "content": "Isi konten"
  }
  ```
- Buat Task:
  ```json
  {
    "title": "Belajar Go",
    "content": "Mengerjakan API",
    "dueDate": "2025-09-30"
  }
  ```

## Struktur Direktori
- `controllers/` � handler HTTP Gin
- `models/` � definisi model dan koneksi database
- `main.go` � entry point aplikasi

## Troubleshooting
- `...\tmp\main.exe is not recognized` saat menjalankan air ? buat folder `tmp` terlebih dahulu: `mkdir tmp`.
- Error validasi `dueDate` ? gunakan format tanggal `YYYY-MM-DD`.
- Gagal konek DB ? sesuaikan DSN di `models/setup.go` dan pastikan database `db_go_api` sudah dibuat.