-- Uji constraint dan trigger database ELMS. Setiap uji mencetak PASS/FAIL.
-- Jalankan: psql -d elms -f tests/constraints_test.sql  (pada database yang sudah ada schema+seed+demo)
BEGIN;
CREATE FUNCTION pg_temp.expect_error(label text, stmt text, state text DEFAULT NULL) RETURNS void AS $$
BEGIN
  BEGIN
    EXECUTE stmt;
    RAISE NOTICE 'FAIL  %  (seharusnya ditolak)', label;
  EXCEPTION WHEN OTHERS THEN
    IF state IS NULL OR SQLSTATE = state THEN RAISE NOTICE 'PASS  %  [%]', label, SQLSTATE;
    ELSE RAISE NOTICE 'FAIL  %  (SQLSTATE % bukan %)', label, SQLSTATE, state; END IF;
  END;
END; $$ LANGUAGE plpgsql;

-- fixture
INSERT INTO users(id,email,password_hash,full_name,user_type) VALUES
 ('00000000-0000-0000-0000-0000000000a1','pustakawan@elms.example','x','Pustakawan Uji','staff'),
 ('00000000-0000-0000-0000-0000000000a2','anggota@elms.example','x','Anggota Uji','member');
INSERT INTO library_members(id,member_no,membership_type_id,full_name,id_type,id_number_enc,id_number_hash,birth_date,home_branch_id,status,joined_at,expires_at)
SELECT '00000000-0000-0000-0000-0000000000b1','M-0001',(SELECT id FROM membership_types WHERE code='student'),'Anggota Uji','student_card','\x00','hash-1','2004-05-01',(SELECT id FROM branches WHERE code='PST'),'active',CURRENT_DATE,CURRENT_DATE+365;
INSERT INTO borrowing_transactions(id,tx_no,member_id,branch_id,staff_id)
SELECT '00000000-0000-0000-0000-0000000000c1','TX/PST/2027/0001','00000000-0000-0000-0000-0000000000b1',(SELECT id FROM branches WHERE code='PST'),'00000000-0000-0000-0000-0000000000a1';
CREATE TEMP TABLE t_copy AS SELECT id FROM book_copies ORDER BY barcode LIMIT 1;

-- 1 state machine eksemplar
SELECT pg_temp.expect_error('T01 transisi tidak valid available->in_transit ditolak',
  'UPDATE book_copies SET status=''in_transit'' WHERE id=(SELECT id FROM t_copy)', '23514');
SET LOCAL elms.user_id = '00000000-0000-0000-0000-0000000000a1';
UPDATE book_copies SET status='on_loan' WHERE id=(SELECT id FROM t_copy);
DO $$ DECLARE v int; h int; BEGIN
  SELECT version INTO v FROM book_copies WHERE id=(SELECT id FROM t_copy);
  SELECT count(*) INTO h FROM copy_status_history WHERE copy_id=(SELECT id FROM t_copy) AND changed_by IS NOT NULL;
  RAISE NOTICE '%  T02 transisi valid: version=% dan riwayat tercatat (%)', CASE WHEN v=2 AND h=1 THEN 'PASS' ELSE 'FAIL' END, v, h; END $$;

-- 2 satu pinjaman aktif per eksemplar
INSERT INTO borrowing_details(transaction_id,copy_id,due_date)
SELECT '00000000-0000-0000-0000-0000000000c1', id, CURRENT_DATE+14 FROM t_copy;
SELECT pg_temp.expect_error('T03 pinjaman aktif ganda pada eksemplar sama ditolak',
  'INSERT INTO borrowing_details(transaction_id,copy_id,due_date) SELECT ''00000000-0000-0000-0000-0000000000c1'', id, CURRENT_DATE+14 FROM t_copy', '23505');

-- 3 reservasi
INSERT INTO reservations(record_id,member_id,pickup_branch_id)
SELECT c.record_id,'00000000-0000-0000-0000-0000000000b1',(SELECT id FROM branches WHERE code='PST') FROM book_copies c WHERE c.id=(SELECT id FROM t_copy);
SELECT pg_temp.expect_error('T04 reservasi aktif ganda (anggota+judul sama) ditolak',
  'INSERT INTO reservations(record_id,member_id,pickup_branch_id) SELECT c.record_id,''00000000-0000-0000-0000-0000000000b1'',(SELECT id FROM branches WHERE code=''PST'') FROM book_copies c WHERE c.id=(SELECT id FROM t_copy)', '23505');
SELECT pg_temp.expect_error('T05 reservasi ready tanpa eksemplar ditahan ditolak',
  'UPDATE reservations SET status=''ready'' WHERE member_id=''00000000-0000-0000-0000-0000000000b1''', '23514');

-- 4 denda
INSERT INTO fines(id,member_id,detail_id,fine_type,days_late,amount)
SELECT '00000000-0000-0000-0000-0000000000d1','00000000-0000-0000-0000-0000000000b1',d.id,'late',5,5000 FROM borrowing_details d LIMIT 1;
SELECT pg_temp.expect_error('T06 total bayar+bebas melebihi denda ditolak',
  'UPDATE fines SET amount_paid=4000, amount_waived=2000 WHERE id=''00000000-0000-0000-0000-0000000000d1''', '23514');
SELECT pg_temp.expect_error('T07 denda sejenis ganda untuk satu pinjaman ditolak',
  'INSERT INTO fines(member_id,detail_id,fine_type,days_late,amount) SELECT member_id,detail_id,fine_type,3,3000 FROM fines', '23505');
SELECT pg_temp.expect_error('T08 pembebasan denda tanpa alasan ditolak',
  'INSERT INTO fine_waivers(fine_id,amount,reason,waived_by) VALUES (''00000000-0000-0000-0000-0000000000d1'',1000,''   '',''00000000-0000-0000-0000-0000000000a1'')', '23514');

-- 5 audit log append-only
INSERT INTO audit_logs(action,entity_type,entity_id) VALUES ('test','x','1');
SELECT pg_temp.expect_error('T09 audit_logs tidak dapat diubah','UPDATE audit_logs SET action=''edit''','42501');
SELECT pg_temp.expect_error('T10 audit_logs tidak dapat dihapus','DELETE FROM audit_logs','42501');

-- 6 anggota, katalog, cabang
SELECT pg_temp.expect_error('T11 anggota aktif tanpa masa berlaku ditolak',
  'INSERT INTO library_members(member_no,membership_type_id,full_name,id_type,id_number_enc,id_number_hash,birth_date,home_branch_id,status) SELECT ''M-0002'',membership_type_id,''X'',''ktp'',''\x00'',''hash-2'',''2000-01-01'',home_branch_id,''active'' FROM library_members LIMIT 1','23514');
SELECT pg_temp.expect_error('T12 duplikasi nomor identitas (hash) ditolak',
  'INSERT INTO library_members(member_no,membership_type_id,full_name,id_type,id_number_enc,id_number_hash,birth_date,home_branch_id) SELECT ''M-0003'',membership_type_id,''Y'',''ktp'',''\x00'',''hash-1'',''2000-01-01'',home_branch_id FROM library_members LIMIT 1','23505');
SELECT pg_temp.expect_error('T13 format ISBN tidak valid ditolak',
  'INSERT INTO bibliographic_records(title,isbn) VALUES (''X'',''12-34'')','23514');
SELECT pg_temp.expect_error('T14 ISBN duplikat ditolak',
  'INSERT INTO bibliographic_records(title,isbn) VALUES (''Dup'',''9786021234567'')','23505');
SELECT pg_temp.expect_error('T15 hanya boleh satu perpustakaan utama',
  'INSERT INTO branches(code,name,branch_type) VALUES (''PS2'',''Utama Kedua'',''main'')','23505');

-- 7 pengadaan
INSERT INTO procurement_requests(id,request_no,branch_id,requested_by)
SELECT '00000000-0000-0000-0000-0000000000e1','PR/CB1/2027/0001',(SELECT id FROM branches WHERE code='CB1'),'00000000-0000-0000-0000-0000000000a1';
SELECT pg_temp.expect_error('T16 penolakan approval tanpa alasan ditolak',
  'INSERT INTO procurement_approvals(request_id,revision_no,step,approver_id,decision) VALUES (''00000000-0000-0000-0000-0000000000e1'',1,''branch_manager'',''00000000-0000-0000-0000-0000000000a1'',''rejected'')','23514');
SELECT pg_temp.expect_error('T17 status rejected tanpa alasan ditolak',
  'UPDATE procurement_requests SET status=''rejected'' WHERE id=''00000000-0000-0000-0000-0000000000e1''','23514');

-- 8 nomor dokumen
DO $$ DECLARE a text; b text; BEGIN
  a := next_doc_number('PO','PST',2027); b := next_doc_number('PO','PST',2027);
  RAISE NOTICE '%  T18 nomor dokumen berurutan: % lalu %', CASE WHEN a='PO/PST/2027/0001' AND b='PO/PST/2027/0002' THEN 'PASS' ELSE 'FAIL' END, a, b; END $$;

-- 9 pencarian
DO $$ DECLARE n1 int; n2 int; n3 int; BEGIN
  SELECT count(*) INTO n1 FROM bibliographic_records WHERE search_vector @@ plainto_tsquery('simple','pemrograman');
  SELECT count(*) INTO n2 FROM bibliographic_records WHERE search_vector @@ plainto_tsquery('simple','sari wulandari');
  SELECT count(*) INTO n3 FROM bibliographic_records WHERE similarity(title,'Dasar Pemograman Go') > 0.3;
  RAISE NOTICE '%  T19 pencarian FTS judul=% pengarang=% fuzzy(typo)=%', CASE WHEN n1=1 AND n2=1 AND n3>=1 THEN 'PASS' ELSE 'FAIL' END, n1, n2, n3; END $$;
ROLLBACK;
