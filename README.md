# Test Logic Developer - Vivere Group

Project web manajemen berita menggunakan Go (backend), Vue 3 (frontend), dan MySQL, beserta integrasi Spaceflight News API.

## Tech Stack
- Backend: Go (GORM, MySQL Driver)
- Frontend: Vue 3, Vite
- Database: MySQL 8

## Cara Menjalankan

### 1. Setup Database
Buat database `vivere_db` dan import file SQL yang ada di folder `database/`:

```bash
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS vivere_db;"
mysql -u root -p vivere_db < database/vivere_db.sql
```

*(Catatan: Jika MySQL berjalan di Docker port 3306, tambahkan `--protocol=TCP -h 127.0.0.1 -P 3306`).*

### 2. Jalankan Backend
Masuk ke folder `backend/`, sesuaikan username/password database di `main.go` jika berbeda (default: `root:root123`), lalu jalankan:

```bash
cd backend
go mod tidy
go run main.go
```

Backend berjalan di `http://localhost:8081`.

### 3. Jalankan Frontend
Buka terminal baru, masuk ke folder `frontend/`, install dependency, dan jalankan:

```bash
cd frontend
npm install
npm run dev
```

Buka URL yang muncul di terminal (default `http://localhost:5173`).

## Daftar Endpoint API
- `GET /news` — Ambil semua data berita
- `POST /news` — Tambah berita baru
- `PUT /news/:id` — Update data berita
- `DELETE /news/:id` — Hapus data berita