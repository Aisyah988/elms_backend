#!/usr/bin/env bash
# Uji konkurensi peminjaman: beberapa sesi berebut satu eksemplar.
# Pemakaian: PSQL="psql -d elms" ./concurrency_test.sh
set -u
PSQL=${PSQL:-psql -d elms}
Q="$PSQL -At -q"
$Q <<'SQL'
INSERT INTO users(id,email,password_hash,full_name,user_type) VALUES ('00000000-0000-0000-0000-0000000000f1','cc@elms.example','x','Uji Konkurensi','staff');
INSERT INTO library_members(id,member_no,membership_type_id,full_name,id_type,id_number_enc,id_number_hash,birth_date,home_branch_id,status,joined_at,expires_at)
 SELECT '00000000-0000-0000-0000-0000000000f2','M-CC',(SELECT id FROM membership_types WHERE code='student'),'Uji','ktp','\x00','hash-cc','2000-01-01',(SELECT id FROM branches WHERE code='PST'),'active',CURRENT_DATE,CURRENT_DATE+365;
CREATE OR REPLACE FUNCTION test_try_borrow(p_copy uuid, p_lock boolean, p_sleep float) RETURNS text AS $$
DECLARE s text; t uuid; b uuid := (SELECT id FROM branches WHERE code='PST');
BEGIN
  IF p_lock THEN SELECT status INTO s FROM book_copies WHERE id=p_copy FOR UPDATE;
  ELSE SELECT status INTO s FROM book_copies WHERE id=p_copy; END IF;
  PERFORM pg_sleep(p_sleep);
  IF s <> 'available' THEN RETURN 'REJECTED(status='||s||')'; END IF;
  INSERT INTO borrowing_transactions(tx_no,member_id,branch_id,staff_id)
   VALUES ('TX-'||gen_random_uuid(),'00000000-0000-0000-0000-0000000000f2',b,'00000000-0000-0000-0000-0000000000f1') RETURNING id INTO t;
  INSERT INTO borrowing_details(transaction_id,copy_id,due_date) VALUES (t,p_copy,CURRENT_DATE+14);
  UPDATE book_copies SET status='on_loan' WHERE id=p_copy;
  RETURN 'BORROWED';
EXCEPTION WHEN unique_violation THEN RETURN 'REJECTED(unique_violation)';
END $$ LANGUAGE plpgsql;
SQL
run() { # $1 = copy barcode, $2 = lock(true/false), $3 = jumlah sesi
  local copy; copy=$($Q -c "SELECT id FROM book_copies WHERE barcode='$1'")
  $Q -c "UPDATE book_copies SET status='available' WHERE id='$copy' AND status<>'available'" >/dev/null 2>&1
  for i in $(seq 1 "$3"); do ( sleep "0.0$i"; $Q -c "SELECT test_try_borrow('$copy',$2,0.4)" ) & done | sort | uniq -c
  wait
}
echo "== Skenario A: 10 petugas berebut 1 eksemplar, DENGAN row lock (FOR UPDATE)"; run ELMS-000003 true 10
echo "== Skenario B: 2 petugas, TANPA lock (hanya unique index sebagai pengaman)"; run ELMS-000004 false 2
echo "== Verifikasi: jumlah pinjaman aktif per eksemplar yang diuji (harus 1 dan 1)"
$Q -c "SELECT c.barcode||' -> '||count(*) FROM borrowing_details d JOIN book_copies c ON c.id=d.copy_id WHERE d.status='active' AND c.barcode IN ('ELMS-000003','ELMS-000004') GROUP BY c.barcode ORDER BY 1"
# bersihkan fixture
$Q <<'SQL'
DELETE FROM borrowing_transactions WHERE member_id='00000000-0000-0000-0000-0000000000f2';
UPDATE book_copies SET status='available' WHERE barcode IN ('ELMS-000003','ELMS-000004') AND status='on_loan';
DELETE FROM library_members WHERE id='00000000-0000-0000-0000-0000000000f2';
DELETE FROM users WHERE id='00000000-0000-0000-0000-0000000000f1';
DROP FUNCTION test_try_borrow(uuid,boolean,float);
SQL
