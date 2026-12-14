# Alur Git

- `main` selalu hijau (CI lulus). Kerja lewat branch dan Pull Request, bahkan bila sendirian; itu latihan review.
- Nama branch: `feat/<singkat>`, `fix/<singkat>`, `docs/<singkat>`, `chore/<singkat>`.
- Pesan commit (Conventional Commits): `feat(auth): tambah login`, `fix(db): perbaiki trigger`, `docs: ...`.
- Satu PR = satu tujuan; sertakan acuan tiket/FR di deskripsi dan hasil tes.
- Migrasi: nomor berurutan `0000NN_nama.up.sql` dan `.down.sql`. Jangan ubah migrasi yang sudah di-merge.
