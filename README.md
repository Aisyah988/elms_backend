# ELMS Backend

Backend **Enterprise Library Management System** (simulasi proyek end-to-end): mengubah perpustakaan manual dengan kantor cabang menjadi sistem terintegrasi (katalog, inventaris, keanggotaan, sirkulasi, reservasi, denda, pengadaan).

> Proyek belajar dan portofolio. Data dan nama pihak dalam dokumen adalah simulasi.
> Project pertama

## Stack

| Bagian | Pilihan |
|---|---|
| Bahasa | Go (modular monolith: handler → service → repository) |
| Database | PostgreSQL 16 (tanpa Redis/broker; job berbasis tabel) |
| Migrasi | golang-migrate |
| Query | sqlc + pgx v5 |
| API | REST, kontrak di `api/openapi.yaml` |
| Frontend | JavaScript (repo terpisah) |

Library lain bersifat **default sementara** sampai standar kantor dikonfirmasi (lihat `docs/keputusan.md`).

## Struktur

```
cmd/api/            titik masuk aplikasi
internal/config/    konfigurasi dari environment
internal/httpapi/   router dan handler lintas-modul
internal/<modul>/   auth, catalog, inventory, membership, circulation,
                    reservation, fine, procurement
db/migrations/      migrasi (golang-migrate)
db/seeds/           seed.sql (data acuan), demo_data.sql (data contoh)
db/tests/           uji constraint dan konkurensi database
db/queries/         query sqlc
api/openapi.yaml    kontrak API (107 operasi)
docs/               dokumen proyek dan konvensi
```

## Menjalankan secara lokal (Windows PowerShell)

Prasyarat: Go, Docker, psql, golang-migrate, sqlc, Git.

```powershell
git clone https://github.com/Aisyah988/elms_backend.git
cd elms_backend
Copy-Item .env.example .env        # lalu edit password di .env (dua tempat)
.\scripts\dev.ps1 up               # PostgreSQL di Docker, port 5433
.\scripts\dev.ps1 migrate-up       # buat 50 tabel
.\scripts\dev.ps1 seed             # data acuan
.\scripts\dev.ps1 demo             # data contoh (opsional)
.\scripts\dev.ps1 db-test          # harus 19 PASS, 0 FAIL
.\scripts\dev.ps1 test             # unit test Go
.\scripts\dev.ps1 run              # server di :8080
```

Cek: `curl http://localhost:8080/healthz` → `{"status":"ok"}`

Linux/macOS/Git Bash memakai `make <target>` dengan nama target yang sama.

Port DB sengaja **5433** agar tidak bentrok dengan PostgreSQL yang terpasang langsung di komputer (5432).

## Konvensi

- Branch, commit, dan PR: lihat `docs/git-workflow.md`.
- Setiap perubahan skema = **file migrasi baru**; jangan mengedit migrasi yang sudah dipakai.
- Rahasia (password, kunci) hanya di `.env`, tidak pernah di-commit.
- Status, uang (bigint Rupiah), dan waktu (UTC `timestamptz`) mengikuti konvensi TDD bagian 6.

## Status

| Fase | Status |
|---|---|
| 1–3 BRD, BPA, FSD | selesai |
| 4 System Design (TDD, ERD, skema DB, OpenAPI) | selesai |
| 5 Persiapan development (repo ini) | berjalan |
| Sprint 1: fondasi, login, sesi, RBAC, audit | berikutnya |

## Dokumen

Daftar dokumen dan keputusan ada di `docs/`.
