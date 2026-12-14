-- ELMS reference/seed data (simulasi). Jalankan setelah schema.sql
INSERT INTO branches(code,name,branch_type,address) VALUES
 ('PST','Perpustakaan Utama','main','Jl. Merdeka Raya No. 12'),
 ('CB1','Cabang 1','branch','Jl. Kenanga Indah, Komplek D'),
 ('CB2','Cabang 2','branch','Jl. Pegangsaan D, dekat Gedung Balai Kota'),
 ('CB3','Cabang 3','branch','Mal Cipta Indah Selatan, Kecamatan Garung'),
 ('CB4','Cabang 4','branch','Area sekitar Kampus Z, Pintu 1, Jl. Supratna Timur');

INSERT INTO roles(code,name) VALUES
 ('system_admin','System Administrator'),('library_manager','Library Manager'),('librarian','Pustakawan'),
 ('admin_staff','Staf Administrasi'),('branch_manager','Manajer Cabang'),('library_director','Direktur Perpustakaan'),
 ('finance_director','Direktur Keuangan'),('member','Anggota');

INSERT INTO permissions(code,description) VALUES
 ('user.manage','Kelola akun dan role'),('settings.manage','Kelola pengaturan sistem'),('audit.read','Lihat audit log'),
 ('import.manage','Jalankan migrasi data'),('branch.manage','Kelola titik layanan'),
 ('catalog.read','Lihat katalog'),('catalog.write','Kelola rekaman bibliografi'),('copy.write','Kelola eksemplar dan stock opname'),
 ('member.read','Lihat data anggota'),('member.write','Kelola anggota'),
 ('loan.process','Proses peminjaman/pengembalian/perpanjangan'),('loan.read','Lihat transaksi sirkulasi'),
 ('reservation.manage','Kelola reservasi (staf)'),('fine.read','Lihat denda'),('fine.record','Catat pembayaran denda'),('fine.waive','Bebaskan denda'),
 ('procurement.create','Buat usulan pengadaan'),('procurement.read','Lihat pengadaan'),
 ('procurement.review_branch','Review usulan tingkat cabang'),('procurement.approve_director','Approval Direktur Perpustakaan'),
 ('procurement.approve_finance','Review budget Direktur Keuangan'),('po.manage','Kelola PO dan penerimaan barang'),
 ('report.read','Lihat laporan seluruh titik'),('report.read_branch','Lihat laporan cabang sendiri'),('dashboard.read','Lihat dashboard'),
 ('self.read','Akses data milik sendiri (anggota)');

-- Pemetaan role -> permission (selaras matriks RBAC pada FSD bagian 8)
WITH m(role, perm) AS (VALUES
 ('system_admin','user.manage'),('system_admin','settings.manage'),('system_admin','audit.read'),('system_admin','import.manage'),
 ('system_admin','branch.manage'),('system_admin','catalog.read'),('system_admin','member.read'),
 ('library_manager','settings.manage'),('library_manager','audit.read'),('library_manager','catalog.read'),('library_manager','catalog.write'),
 ('library_manager','copy.write'),('library_manager','member.read'),('library_manager','member.write'),('library_manager','loan.read'),
 ('library_manager','fine.read'),('library_manager','fine.waive'),('library_manager','procurement.read'),('library_manager','report.read'),
 ('library_manager','dashboard.read'),('library_manager','reservation.manage'),('library_manager','import.manage'),
 ('librarian','catalog.read'),('librarian','catalog.write'),('librarian','copy.write'),('librarian','member.read'),('librarian','member.write'),
 ('librarian','loan.process'),('librarian','loan.read'),('librarian','reservation.manage'),('librarian','fine.read'),
 ('librarian','procurement.create'),('librarian','procurement.read'),('librarian','report.read_branch'),
 ('admin_staff','catalog.read'),('admin_staff','member.read'),('admin_staff','loan.read'),('admin_staff','fine.read'),('admin_staff','fine.record'),
 ('admin_staff','procurement.read'),('admin_staff','po.manage'),('admin_staff','report.read_branch'),
 ('branch_manager','catalog.read'),('branch_manager','member.read'),('branch_manager','loan.read'),('branch_manager','procurement.read'),
 ('branch_manager','procurement.review_branch'),('branch_manager','report.read_branch'),('branch_manager','dashboard.read'),
 ('library_director','catalog.read'),('library_director','loan.read'),('library_director','procurement.read'),
 ('library_director','procurement.approve_director'),('library_director','report.read'),('library_director','dashboard.read'),
 ('finance_director','procurement.read'),('finance_director','procurement.approve_finance'),('finance_director','report.read'),
 ('member','catalog.read'),('member','self.read'))
INSERT INTO role_permissions(role_id, permission_id)
SELECT r.id, p.id FROM m JOIN roles r ON r.code = m.role JOIN permissions p ON p.code = m.perm;

INSERT INTO membership_types(code,name,max_loans,loan_days,max_renewals,fine_per_day,max_active_reservations) VALUES
 ('student','Mahasiswa',5,14,2,1000,2),('pupil','Pelajar',3,7,1,500,2),('public','Umum',3,7,1,1000,2);

INSERT INTO system_settings(key,value,description) VALUES
 ('procurement.finance_review_threshold','5000000','Total usulan >= nilai ini wajib review budget Direktur Keuangan (Rp)'),
 ('reservation.hold_hours','48','Lama penahanan eksemplar untuk pemesan'),
 ('fine.lost_admin_fee','15000','Biaya pengolahan buku hilang (Rp)'),
 ('transit.max_business_days','3','Batas hari kerja pengiriman antar-titik'),
 ('notification.due_reminder_days','2','Pengingat dikirim H-n jatuh tempo'),
 ('notification.overdue_days','[1,7]','Notifikasi keterlambatan pada H+n'),
 ('overdue.lost_after_days','30','Batas hari sebelum eksemplar dapat ditandai hilang'),
 ('auth.session_idle_minutes','30','Batas tidak aktif sesi'),
 ('auth.max_failed_logins','5','Gagal login sebelum akun terkunci'),
 ('auth.lock_minutes','15','Lama penguncian akun'),
 ('membership.validity_months','12','Masa berlaku keanggotaan'),
 ('membership.minor_age_limit','17','Usia di bawah ini wajib persetujuan wali'),
 ('library.closed_weekdays','[0]','Hari tutup mingguan (0=Minggu); dipakai untuk jatuh tempo dan hitung denda'),
 ('idempotency.retention_hours','24','Lama penyimpanan kunci idempotensi');

INSERT INTO suppliers(code,name,contact_name,email,phone) VALUES
 ('SUP-001','Toko Buku Daring Nusantara (fiktif)','Rina Anggraini','order@tbdnusantara.example','021-5550123');
INSERT INTO budgets(branch_id,fiscal_year,allocated_amount)
SELECT id, 2027, CASE WHEN branch_type='main' THEN 120000000 ELSE 40000000 END FROM branches;
INSERT INTO holidays(holiday_date,name) VALUES ('2027-01-01','Tahun Baru'),('2027-08-17','Hari Kemerdekaan');
INSERT INTO categories(name) VALUES ('Umum'),('Pendidikan'),('Sains dan Teknologi'),('Sastra'),('Sosial dan Humaniora');
INSERT INTO classifications(code,caption) VALUES
 ('000','Karya umum, ilmu komputer'),('100','Filsafat dan psikologi'),('300','Ilmu sosial'),('500','Sains'),
 ('600','Teknologi'),('800','Sastra'),('900','Sejarah dan geografi');
