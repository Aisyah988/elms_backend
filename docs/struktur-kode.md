# Struktur kode dan pola (mengikuti kode kantor)

## Peta file
```
main.go                          titik masuk: config -> database -> routes -> server
config/config.go                 baca environment variable
config/database.go               Database{DB map[string]*gorm.DB}, nama koneksi: config.DBElms
utils/                           log, AppError + kode error, token, hash password (tanpa framework)
utils/response/                  OK(), Fail(), Write(): amplop JSON
middlewares/                     request id, access log, recovery, security headers, formatter, auth
routes/routes.go                 wiring repo -> service -> handler dan daftar endpoint
app/<modul>/models/              struct GORM (pemetaan tabel), DTO request/response, aturan domain
app/<modul>/repositories/        akses database (GORM)
app/<modul>/services/            logika bisnis, mengembalikan *utils.AppError
app/<modul>/handlers/            Gin handler tipis: bind request, panggil service, isi response
```

## Alur satu request
```
Request -> RequestID -> AccessLog -> Recovery -> SecurityHeaders -> Formatter
        -> (Authenticate -> RequirePermission) -> Handler -> Service -> Repository -> PostgreSQL
Handler mengisi ctx.Set("response_message"/"response_data") dan ctx.Status(...);
Formatter menulis JSON di akhir.
```

## Pola per lapisan (sama dengan staging.handler / staging.service / failurehandler.repo)
| Lapisan | Bentuk |
|---|---|
| Handler | `type XHandler interface{...}`, struct `xConstructor`, `InitXHandler(service)` |
| Service | `type XService interface{...}`, struct `xConstructor`, `InitXService(repo, ...)` |
| Repository | `type XRepo interface{...}`, struct dengan `db *config.Database`, `InitXRepo(db)`; query lewat `r.db.DB[config.DBElms]` |

## Menambah modul baru
1. Buat `app/<modul>/{models,repositories,services,handlers}`.
2. Model GORM dengan `TableName()` yang menunjuk tabel hasil migrasi (jangan memakai AutoMigrate).
3. Repository: interface + `InitXRepo`; error "tidak ada baris" diubah menjadi `models.ErrNotFound`.
4. Service: terima `context.Context`, kembalikan `*utils.AppError` untuk kesalahan bisnis (pakai kode di `utils/apperror.go`).
5. Handler: `response.OK(...)` atau `response.Fail(ctx, err)`; jangan menulis JSON sendiri.
6. Daftarkan di `routes/routes.go`; pasang `middlewares.RequirePermission(...)` sesuai `x-permission` di OpenAPI.
7. Tes service memakai repo palsu (lihat `auth.service_test.go`).

## Dua hal yang sengaja berbeda dari contoh kode kantor
- **Goroutine dan context request.** Context dari `ctx.Request.Context()` dibatalkan begitu respons terkirim. Kode di dalam `go func(){...}` yang memakainya bisa berhenti di tengah jalan. Pakai `context.WithoutCancel(ctx)` atau `context.Background()` untuk pekerjaan latar belakang (nanti dipakai di job notifikasi dan importer).
- **Error dari handler.** `ctx.Errors.Errors()` hanya membaca daftar error dan tidak mengubah respons. Di sini semua error lewat `response.Fail(ctx, err)` sehingga status dan kode selalu terisi.
