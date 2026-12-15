# Catatan keputusan

| ID | Keputusan | Status |
|---|---|---|
| K-01 | Stack mengikuti pola kode kantor: Gin (HTTP), GORM (akses database), struktur `app/<modul>/{handlers,services,repositories,models}` dengan pola interface + `InitXxx`. golang-migrate tetap untuk skema; sqlc dan pgx langsung ditinggalkan | Disepakati |
| K-02 | PostgreSQL 16 di Docker (port host 5433) | Disepakati |
| K-03 | Router memakai Gin; middleware global: request ID, access log, recovery, security headers, formatter respons | Disepakati |
| K-04 | Aturan baru BRS-015 s.d. 023 (mis. jatuh tempo digeser ke hari buka berikutnya) dimasukkan ke FSD/BRD v1.1 | Menunggu revisi |
| K-05 | Kode error infrastruktur `INTERNAL_ERROR`, `METHOD_NOT_ALLOWED`, `SERVICE_UNAVAILABLE` ditambahkan di luar 26 kode domain (sudah dicantumkan di OpenAPI) | Disepakati |
| K-06 | Sesi: idle 30 menit (FSD) ditambah batas absolut 12 jam. Batas absolut belum ada di FSD, masuk revisi v1.1 | Default sementara |
| K-07 | Lockout: penghitung gagal di-reset ke 0 saat akun dikunci, sehingga setelah 15 menit pengguna mendapat 5 kesempatan baru | Disepakati |
| K-08 | Bentuk respons memakai amplop kantor (`success`, `message`, `code`, `data`, `errors`, `request_id`) yang diisi lewat `response_message`/`response_data` di context, menggantikan RFC 7807. OpenAPI (schema Problem) perlu disesuaikan | Disepakati, OpenAPI menyusul |
| K-09 | `ACCOUNT_LOCKED` memakai HTTP 423 (belum ada di OpenAPI) | Disepakati, OpenAPI menyusul |
| K-10 | GORM tidak menjalankan AutoMigrate; skema hanya dari file migrasi, sehingga trigger dan constraint tetap menjadi pengaman utama | Disepakati |
