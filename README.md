# Go + TypeScript Task Manager

Project latihan full-stack sederhana:
- **Backend:** Go, standard library (`net/http`), REST API.
- **Frontend:** TypeScript + Vite.
- **Fitur:** lihat, tambah, tandai selesai/batalkan, dan hapus tugas.
- Data disimpan di memory, jadi akan reset ketika backend direstart.

## Prasyarat

Install:
- Go (disarankan Go 1.22+)
- Node.js LTS dan npm
- Git Bash (Windows)

Cek instalasi dari Git Bash:

```bash
go version
node -v
npm -v
```

## Menjalankan project di Git Bash

Buka Git Bash pada folder project.

### Terminal 1 — Backend

```bash
cd backend
go run .
```

API aktif di `http://localhost:8080`.

Tes endpoint dari Git Bash:

```bash
curl http://localhost:8080/api/tasks
```

Tambah task:

```bash
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Testing endpoint Go"}'
```

### Terminal 2 — Frontend

Buka Git Bash kedua, lalu dari root project:

```bash
cd frontend
npm install
npm run dev
```

Buka alamat yang ditampilkan Vite, biasanya `http://localhost:5173`.

## Endpoint API

| Method | Endpoint | Fungsi |
|---|---|---|
| GET | `/api/tasks` | Ambil semua task |
| POST | `/api/tasks` | Tambah task (`{"title":"..."}`) |
| PATCH | `/api/tasks/{id}` | Toggle status selesai |
| DELETE | `/api/tasks/{id}` | Hapus task |

## Struktur folder

```text
go-typescript-starter/
├── backend/
│   ├── go.mod
│   └── main.go
├── frontend/
│   ├── index.html
│   ├── package.json
│   ├── tsconfig.json
│   ├── vite.config.ts
│   └── src/
│       ├── main.ts
│       └── style.css
└── README.md
```

## Catatan

Ini starter untuk testing lokal, bukan production-ready. Data belum memakai database, autentikasi belum tersedia, dan CORS hanya mengizinkan frontend lokal di port 5173.
