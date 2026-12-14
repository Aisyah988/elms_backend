-- Membatalkan migrasi awal: menghapus SELURUH isi schema public (tabel, fungsi, extension).
-- Hanya untuk lingkungan lokal/dev. Jangan dijalankan di produksi.
DROP SCHEMA public CASCADE;
CREATE SCHEMA public;
