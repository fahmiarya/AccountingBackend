# Core Accounting App Backend

Backend sistem akuntansi core berbasis Go, PostgreSQL, Gin, GORM, dan golang-migrate.

---

## 1. Arsitektur & Struktur Proyek

Proyek ini menggunakan *Layered Architecture*:

```
AccountingGO/
├── cmd/
│   └── api/                # Application entry point (main.go)
├── internal/
│   ├── config/             # Konfigurasi aplikasi dari environment variable (.env)
│   ├── database/           # Koneksi database GORM, connection pool, & runner migrasi
│   ├── routes/             # Registrasi endpoint & router Gin
│   ├── controllers/        # HTTP Handlers
│   ├── services/           # Business logic & double-entry bookkeeping rules
│   ├── repositories/       # Abstraksi akses database
│   ├── models/             # GORM models (accounts, transactions, journals, idempotency_keys)
│   ├── dto/                # Request & response data transfer objects
│   ├── middleware/         # Middleware (CORS, Recovery, Logger)
│   └── validators/         # Validator input request
├── migrations/             # SQL migrations versioned (up & down)
├── tests/                  # Automated unit & integration tests
├── .env.example            # Template file environment
├── .gitlint                # Konfigurasi commit message linter (Conventional Commits)
├── .golangci.yml           # Konfigurasi static code analysis Go
├── lefthook.yml            # Konfigurasi Git hooks manager
├── go.mod                  # Go module definition
├── go.sum                  # Go checksum
└── REQUIREMENT.md          # Dokumen spesifikasi sistem
```

---

## 2. Prasyarat & Lingkungan

- **Go**: Versi 1.22 ke atas (teruji pada Go 1.27)
- **PostgreSQL**: Versi 13 ke atas (teruji pada PostgreSQL 18)
- **Python & pip**: Versi 3.10 ke atas (digunakan untuk Gitlint)
- **Shell yang didukung di Windows**: PowerShell, Git Bash, Command Prompt (CMD).

---

## 3. Git Hooks & Code Quality Tooling

Proyek ini menggunakan **Lefthook** sebagai pengelola Git hooks, **golangci-lint** untuk pemeriksaan kualitas kode Go, dan **Gitlint** untuk validasi pesan komit sesuai standar *Conventional Commits*.

### 3.1 Instalasi Perkakas

Jalankan perintah berikut untuk menginstal perkakas yang dibutuhkan:

```bash
# 1. Pasang Lefthook (Git hooks manager)
go install github.com/evilmartians/lefthook@v1.10.0

# 2. Pasang golangci-lint (Go linter)
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# 3. Pasang Gitlint (Commit message linter)
pip install gitlint
```

#### Konfigurasi PATH di Windows:
Pastikan direktori bin Go dan Python Scripts telah terdaftar di environment variable `PATH`:
- Go binaries: `%USERPROFILE%\go\bin` (misal `C:\Users\<USER>\go\bin`)
- Python Scripts: `%APPDATA%\Python\Python314\Scripts` atau direktori Scripts Python lokal Anda

### 3.2 Mengaktifkan Git Hooks

Setelah memasang Lefthook, aktifkan hooks di repositori lokal:

```bash
lefthook install
```

Perintah di atas akan menyinkronkan hook ke `.git/hooks/` secara otomatis.

### 3.3 Konfigurasi Hooks yang Aktif

| Hook | Pemeriksaan yang Dijalankan | Keterangan |
|------|-----------------------------|------------|
| **`pre-commit`** | `gofmt` & `golangci-lint` | Memastikan kode Go terformat rapi dan bebas dari isu linter sebelum di-commit. |
| **`commit-msg`** | `gitlint` | Memvalidasi pesan komit sesuai *Conventional Commits*. |
| **`pre-push`** | `go vet ./...` & `go test ./...` | Memastikan unit test lulus dan kode lolos validasi `go vet` sebelum di-push. |

### 3.4 Standar Pesan Komit (Conventional Commits)

Format pesan komit yang diterima:
`<type>(<optional-scope>): <description>`

Tipe yang diizinkan: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`.

**Contoh pesan komit yang valid:**
- `feat: add journal endpoint`
- `fix: prevent duplicate transactions`
- `test: add ledger validation tests`
- `refactor: improve transaction service`
- `chore: configure git hooks`
- `feat(api): add idempotency support`

**Pesan yang akan ditolak:**
- `update code` (tidak menggunakan tipe awalan)
- `FEAT: add endpoint` (huruf kapital tidak diizinkan pada tipe)
- `fix: ` (deskripsi kosong)

---

## 4. Langkah Setup & Menjalankan Aplikasi

### 1. Salin Environment Configuration
Buat file `.env` dari `.env.example`:
```bash
cp .env.example .env
```
Sesuaikan nilai konfigurasi di `.env` terutama kredensial PostgreSQL (`DB_USER`, `DB_PASSWORD`, `DB_NAME`).

### 2. Buat Database PostgreSQL
Pastikan database PostgreSQL sudah dibuat:
```sql
CREATE DATABASE accounting_db;
```

### 3. Jalankan Aplikasi
Saat aplikasi dijalankan, migrasi database di folder `migrations/` akan dieksekusi secara otomatis:
```bash
go run ./cmd/api
```

---

## 5. Menjalankan Pengujian & Quality Checks Manual

### Unit Tests (Tanpa Memerlukan PostgreSQL)
Secara default, unit tests dapat dijalankan kapan saja tanpa memerlukan database yang aktif:
```bash
go test -v ./...
```

### Integration Tests (Memerlukan PostgreSQL Aktif)
Pengujian integrasi yang bergantung pada database dipisahkan menggunakan build tag `integration`:
```bash
go test -v -tags=integration ./tests/...
```

### Menjalankan Pemeriksaan Kualitas Manual
```bash
# Jalankan seluruh pemeriksaan pre-commit via Lefthook
lefthook run pre-commit

# Jalankan linter golangci-lint secara langsung
golangci-lint run ./...

# Validasi format pesan komit secara manual
gitlint --msg-filename .git/COMMIT_EDITMSG
```

---

## 6. Troubleshooting

1. **`Unformatted Go code detected` pada saat commit:**
   - Jalankan pemformat otomatis Go:
     ```bash
     gofmt -w .
     ```
   - Lalu tambahkan kembali file yang telah diformat ke git staging (`git add ...`) dan lakukan commit ulang.

2. **`CT1 Title does not follow ConventionalCommits.org format`:**
   - Ubah pesan komit agar diawali dengan tipe standar (misal `feat: `, `fix: `, `chore: `) dengan huruf kecil.

3. **`Can't find lefthook in PATH`:**
   - Pastikan path `C:\Users\<USER>\go\bin` telah dimasukkan ke dalam variabel lingkungan `PATH`.
   - Buka terminal baru setelah memperbarui `PATH`.

4. **Bypass Hooks Sementara (Hanya untuk Kondisi Darurat):**
   - Lewati hook commit: `git commit --no-verify -m "feat: message"`
   - Lewati hook push: `git push --no-verify`
   - Menonaktifkan Lefthook sementara: `LEFTHOOK=0 git commit -m "..."`
