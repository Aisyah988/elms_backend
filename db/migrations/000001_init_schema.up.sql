-- =====================================================================
-- ELMS - Enterprise Library Management System
-- Database schema (PostgreSQL 16)   Doc: TDD-ELMS-001 v1.0 (simulasi)
-- Konvensi: PK uuid (gen_random_uuid), waktu timestamptz (UTC),
-- uang bigint Rupiah, status dengan CHECK constraint.
-- =====================================================================
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS unaccent;
CREATE EXTENSION IF NOT EXISTS citext;

-- ---------- Fungsi umum ----------
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN NEW.updated_at := now(); RETURN NEW; END; $$ LANGUAGE plpgsql;

-- ---------- 1. Organisasi ----------
CREATE TABLE branches (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code        text NOT NULL UNIQUE,
  name        text NOT NULL,
  branch_type text NOT NULL CHECK (branch_type IN ('main','branch')),
  address     text,
  phone       text,
  email       citext,
  is_active   boolean NOT NULL DEFAULT true,
  created_at  timestamptz NOT NULL DEFAULT now(),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX uq_single_main_branch ON branches ((true)) WHERE branch_type = 'main';

-- ---------- 2. Akses ----------
CREATE TABLE users (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  email              citext NOT NULL UNIQUE,
  password_hash      text NOT NULL,
  full_name          text NOT NULL,
  user_type          text NOT NULL CHECK (user_type IN ('staff','member')),
  status             text NOT NULL DEFAULT 'active' CHECK (status IN ('active','inactive')),
  failed_login_count integer NOT NULL DEFAULT 0 CHECK (failed_login_count >= 0),
  locked_until       timestamptz,
  last_login_at      timestamptz,
  password_changed_at timestamptz NOT NULL DEFAULT now(),
  created_at         timestamptz NOT NULL DEFAULT now(),
  updated_at         timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE roles (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code text NOT NULL UNIQUE, name text NOT NULL, description text
);
CREATE TABLE permissions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code text NOT NULL UNIQUE, description text
);
CREATE TABLE role_permissions (
  role_id       uuid NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
  permission_id uuid NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
  PRIMARY KEY (role_id, permission_id)
);
CREATE TABLE user_roles (
  user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role_id uuid NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
  PRIMARY KEY (user_id, role_id)
);
CREATE TABLE user_branches (
  user_id   uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  branch_id uuid NOT NULL REFERENCES branches(id) ON DELETE RESTRICT,
  PRIMARY KEY (user_id, branch_id)
);
CREATE TABLE sessions (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash   text NOT NULL UNIQUE,
  csrf_token   text NOT NULL,
  created_at   timestamptz NOT NULL DEFAULT now(),
  last_seen_at timestamptz NOT NULL DEFAULT now(),
  expires_at   timestamptz NOT NULL,
  ip           inet,
  user_agent   text
);
CREATE INDEX idx_sessions_user ON sessions(user_id);
CREATE INDEX idx_sessions_expires ON sessions(expires_at);
CREATE TABLE password_reset_tokens (
  id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash text NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  used_at    timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);

-- ---------- 3. Pengaturan ----------
CREATE TABLE system_settings (
  key         text PRIMARY KEY,
  value       jsonb NOT NULL,
  description text,
  updated_by  uuid REFERENCES users(id),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE holidays (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  holiday_date date NOT NULL,
  branch_id    uuid REFERENCES branches(id) ON DELETE CASCADE,
  name         text NOT NULL
);
CREATE UNIQUE INDEX uq_holiday ON holidays (holiday_date, COALESCE(branch_id, '00000000-0000-0000-0000-000000000000'::uuid));

-- ---------- 4. Keanggotaan ----------
CREATE TABLE membership_types (
  id                      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code                    text NOT NULL UNIQUE,
  name                    text NOT NULL,
  max_loans               integer NOT NULL CHECK (max_loans > 0),
  loan_days               integer NOT NULL CHECK (loan_days > 0),
  max_renewals            integer NOT NULL CHECK (max_renewals >= 0),
  fine_per_day            bigint  NOT NULL CHECK (fine_per_day >= 0),
  max_active_reservations integer NOT NULL DEFAULT 2 CHECK (max_active_reservations >= 0),
  is_active               boolean NOT NULL DEFAULT true
);
CREATE TABLE library_members (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  member_no          text NOT NULL UNIQUE,
  user_id            uuid UNIQUE REFERENCES users(id) ON DELETE SET NULL,
  membership_type_id uuid NOT NULL REFERENCES membership_types(id),
  full_name          text NOT NULL,
  id_type            text NOT NULL CHECK (id_type IN ('ktp','student_card','school_card')),
  id_number_enc      bytea NOT NULL,           -- terenkripsi di aplikasi (AES-GCM)
  id_number_hash     text  NOT NULL UNIQUE,    -- HMAC-SHA256 untuk cek duplikasi
  birth_date         date NOT NULL,
  email              citext,
  phone              text,
  address            text,
  home_branch_id     uuid NOT NULL REFERENCES branches(id),
  status             text NOT NULL DEFAULT 'pending'
                     CHECK (status IN ('pending','active','suspended','inactive','expired')),
  id_document_path   text,
  registered_by      uuid REFERENCES users(id),
  joined_at          date,
  expires_at         date,
  created_at         timestamptz NOT NULL DEFAULT now(),
  updated_at         timestamptz NOT NULL DEFAULT now(),
  CHECK (status <> 'active' OR (joined_at IS NOT NULL AND expires_at IS NOT NULL))
);
CREATE INDEX idx_members_type ON library_members(membership_type_id);
CREATE INDEX idx_members_status ON library_members(status);
CREATE INDEX idx_members_name_trgm ON library_members USING gin (full_name gin_trgm_ops);
CREATE TABLE guardian_consents (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  member_id     uuid NOT NULL REFERENCES library_members(id) ON DELETE CASCADE,
  guardian_name text NOT NULL,
  relationship  text NOT NULL,
  phone         text,
  document_path text NOT NULL,
  consented_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_guardian_member ON guardian_consents(member_id);

-- ---------- 5. Bibliografi ----------
CREATE TABLE publishers (id uuid PRIMARY KEY DEFAULT gen_random_uuid(), name text NOT NULL UNIQUE);
CREATE TABLE authors    (id uuid PRIMARY KEY DEFAULT gen_random_uuid(), name text NOT NULL);
CREATE INDEX idx_authors_name_trgm ON authors USING gin (name gin_trgm_ops);
CREATE TABLE subjects   (id uuid PRIMARY KEY DEFAULT gen_random_uuid(), heading text NOT NULL UNIQUE);
CREATE TABLE categories (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  name text NOT NULL UNIQUE,
  parent_id uuid REFERENCES categories(id)
);
CREATE TABLE classifications (code text PRIMARY KEY, caption text NOT NULL);  -- DDC

CREATE TABLE bibliographic_records (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  title            text NOT NULL,
  subtitle         text,
  isbn             text CHECK (isbn ~ '^([0-9]{9}[0-9Xx]|[0-9]{13})$'),   -- hanya digit
  edition          text,
  publication_year integer CHECK (publication_year BETWEEN 1000 AND 2100),
  publisher_id     uuid REFERENCES publishers(id),
  language         text NOT NULL DEFAULT 'id',
  ddc_code         text REFERENCES classifications(code),
  category_id      uuid REFERENCES categories(id),
  summary          text,
  cover_path       text,
  search_vector    tsvector,
  created_by       uuid REFERENCES users(id),
  created_at       timestamptz NOT NULL DEFAULT now(),
  updated_at       timestamptz NOT NULL DEFAULT now(),
  deleted_at       timestamptz
);
CREATE UNIQUE INDEX uq_record_isbn ON bibliographic_records(isbn) WHERE isbn IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX idx_record_search ON bibliographic_records USING gin (search_vector);
CREATE INDEX idx_record_title_trgm ON bibliographic_records USING gin (title gin_trgm_ops);
CREATE INDEX idx_record_ddc ON bibliographic_records(ddc_code);
CREATE INDEX idx_record_category ON bibliographic_records(category_id);
CREATE TABLE bibliographic_authors (
  record_id uuid NOT NULL REFERENCES bibliographic_records(id) ON DELETE CASCADE,
  author_id uuid NOT NULL REFERENCES authors(id),
  role      text NOT NULL DEFAULT 'author',
  position  smallint NOT NULL DEFAULT 1,
  PRIMARY KEY (record_id, author_id, role)
);
CREATE INDEX idx_biba_author ON bibliographic_authors(author_id);
CREATE TABLE bibliographic_subjects (
  record_id  uuid NOT NULL REFERENCES bibliographic_records(id) ON DELETE CASCADE,
  subject_id uuid NOT NULL REFERENCES subjects(id),
  PRIMARY KEY (record_id, subject_id)
);

CREATE OR REPLACE FUNCTION refresh_record_search(p_id uuid) RETURNS void AS $$
  UPDATE bibliographic_records r SET search_vector =
      setweight(to_tsvector('simple', unaccent(coalesce(r.title,''))), 'A')
   || setweight(to_tsvector('simple', unaccent(coalesce((SELECT string_agg(a.name,' ' ORDER BY ba.position)
         FROM bibliographic_authors ba JOIN authors a ON a.id = ba.author_id WHERE ba.record_id = r.id),''))), 'B')
   || setweight(to_tsvector('simple', unaccent(coalesce(r.subtitle,''))), 'C')
   || setweight(to_tsvector('simple', unaccent(coalesce((SELECT string_agg(s.heading,' ')
         FROM bibliographic_subjects bs JOIN subjects s ON s.id = bs.subject_id WHERE bs.record_id = r.id),''))), 'C')
   || setweight(to_tsvector('simple', unaccent(coalesce(r.summary,''))), 'D')
   || to_tsvector('simple', coalesce(r.isbn,'') || ' ' || coalesce(r.ddc_code,''))
  WHERE r.id = p_id;
$$ LANGUAGE sql;
CREATE OR REPLACE FUNCTION trg_record_search() RETURNS trigger AS $$
BEGIN PERFORM refresh_record_search(NEW.id); RETURN NULL; END; $$ LANGUAGE plpgsql;
CREATE TRIGGER trg_record_search AFTER INSERT OR UPDATE OF title, subtitle, summary, isbn, ddc_code
  ON bibliographic_records FOR EACH ROW EXECUTE FUNCTION trg_record_search();
CREATE OR REPLACE FUNCTION trg_record_search_child() RETURNS trigger AS $$
BEGIN PERFORM refresh_record_search(COALESCE(NEW.record_id, OLD.record_id)); RETURN NULL; END; $$ LANGUAGE plpgsql;
CREATE TRIGGER trg_biba_search AFTER INSERT OR UPDATE OR DELETE ON bibliographic_authors
  FOR EACH ROW EXECUTE FUNCTION trg_record_search_child();
CREATE TRIGGER trg_bibs_search AFTER INSERT OR UPDATE OR DELETE ON bibliographic_subjects
  FOR EACH ROW EXECUTE FUNCTION trg_record_search_child();

-- ---------- 6. Pengadaan: supplier & anggaran (dipakai inventaris) ----------
CREATE TABLE suppliers (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code text NOT NULL UNIQUE, name text NOT NULL, contact_name text,
  email citext NOT NULL, phone text, address text, is_active boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE budgets (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  branch_id uuid NOT NULL REFERENCES branches(id),
  fiscal_year integer NOT NULL CHECK (fiscal_year BETWEEN 2000 AND 2100),
  allocated_amount bigint NOT NULL CHECK (allocated_amount >= 0),
  UNIQUE (branch_id, fiscal_year)
);
CREATE TABLE procurement_requests (
  id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  request_no           text NOT NULL UNIQUE,
  branch_id            uuid NOT NULL REFERENCES branches(id),
  requested_by         uuid NOT NULL REFERENCES users(id),
  supplier_id          uuid REFERENCES suppliers(id),
  status               text NOT NULL DEFAULT 'draft' CHECK (status IN
     ('draft','submitted','branch_approved','director_approved','approved','rejected',
      'ordered','partially_received','received','closed','cancelled')),
  total_estimate       bigint NOT NULL DEFAULT 0 CHECK (total_estimate >= 0),
  needs_finance_review boolean NOT NULL DEFAULT false,
  revision_no          integer NOT NULL DEFAULT 1,
  reject_reason        text,
  submitted_at         timestamptz,
  decided_at           timestamptz,
  created_at           timestamptz NOT NULL DEFAULT now(),
  updated_at           timestamptz NOT NULL DEFAULT now(),
  CHECK (status <> 'rejected' OR reject_reason IS NOT NULL)
);
CREATE INDEX idx_preq_status ON procurement_requests(status);
CREATE INDEX idx_preq_branch ON procurement_requests(branch_id, created_at DESC);
CREATE TABLE procurement_items (
  id                   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id           uuid NOT NULL REFERENCES procurement_requests(id) ON DELETE CASCADE,
  title                text NOT NULL,
  author               text,
  publisher            text,
  isbn                 text,
  quantity             integer NOT NULL CHECK (quantity > 0),
  est_unit_price       bigint NOT NULL CHECK (est_unit_price >= 0),
  suggested_by_member  uuid REFERENCES library_members(id),
  record_id            uuid REFERENCES bibliographic_records(id)
);
CREATE INDEX idx_pitems_request ON procurement_items(request_id);
CREATE TABLE procurement_approvals (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  request_id  uuid NOT NULL REFERENCES procurement_requests(id) ON DELETE CASCADE,
  revision_no integer NOT NULL,
  step        text NOT NULL CHECK (step IN ('branch_manager','library_director','finance_director')),
  approver_id uuid NOT NULL REFERENCES users(id),
  decision    text NOT NULL CHECK (decision IN ('approved','rejected')),
  reason      text,
  decided_at  timestamptz NOT NULL DEFAULT now(),
  UNIQUE (request_id, revision_no, step),
  CHECK (decision <> 'rejected' OR reason IS NOT NULL)
);
CREATE TABLE purchase_orders (
  id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  po_no        text NOT NULL UNIQUE,
  request_id   uuid NOT NULL UNIQUE REFERENCES procurement_requests(id),
  supplier_id  uuid NOT NULL REFERENCES suppliers(id),
  status       text NOT NULL DEFAULT 'issued' CHECK (status IN ('issued','emailed','partially_received','received','cancelled')),
  total_amount bigint NOT NULL CHECK (total_amount >= 0),
  issued_by    uuid NOT NULL REFERENCES users(id),
  issued_at    timestamptz NOT NULL DEFAULT now(),
  emailed_at   timestamptz
);
CREATE TABLE purchase_order_items (
  id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  po_id               uuid NOT NULL REFERENCES purchase_orders(id) ON DELETE CASCADE,
  procurement_item_id uuid NOT NULL REFERENCES procurement_items(id),
  quantity            integer NOT NULL CHECK (quantity > 0),
  unit_price          bigint NOT NULL CHECK (unit_price >= 0)
);
CREATE TABLE goods_receipts (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  po_id uuid NOT NULL REFERENCES purchase_orders(id),
  received_by uuid NOT NULL REFERENCES users(id),
  received_at timestamptz NOT NULL DEFAULT now(),
  delivery_note_no text, note text
);
CREATE TABLE goods_receipt_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  receipt_id uuid NOT NULL REFERENCES goods_receipts(id) ON DELETE CASCADE,
  po_item_id uuid NOT NULL REFERENCES purchase_order_items(id),
  qty_received integer NOT NULL CHECK (qty_received >= 0),
  qty_rejected integer NOT NULL DEFAULT 0 CHECK (qty_rejected >= 0),
  discrepancy_note text
);

-- ---------- 7. Inventaris ----------
CREATE TABLE book_copies (
  id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  record_id             uuid NOT NULL REFERENCES bibliographic_records(id),
  barcode               text NOT NULL UNIQUE,
  home_branch_id        uuid NOT NULL REFERENCES branches(id),
  current_branch_id     uuid NOT NULL REFERENCES branches(id),
  shelf_location        text,
  status                text NOT NULL DEFAULT 'available' CHECK (status IN
     ('available','on_loan','reserved','in_transit','damaged','lost','withdrawn')),
  condition_note        text,
  price                 bigint CHECK (price >= 0),
  acquired_at           date,
  goods_receipt_item_id uuid REFERENCES goods_receipt_items(id),
  withdrawn_reason      text,
  withdrawn_at          timestamptz,
  version               integer NOT NULL DEFAULT 1,
  created_at            timestamptz NOT NULL DEFAULT now(),
  updated_at            timestamptz NOT NULL DEFAULT now(),
  CHECK (status <> 'withdrawn' OR (withdrawn_at IS NOT NULL AND withdrawn_reason IS NOT NULL))
);
CREATE INDEX idx_copies_record_status ON book_copies(record_id, status);
CREATE INDEX idx_copies_current_branch ON book_copies(current_branch_id, status);
CREATE INDEX idx_copies_home_branch ON book_copies(home_branch_id);

-- State machine status eksemplar (selaras dengan FSD bagian 7)
CREATE TABLE copy_status_transitions (
  from_status text NOT NULL, to_status text NOT NULL, PRIMARY KEY (from_status, to_status)
);
INSERT INTO copy_status_transitions VALUES
 ('available','on_loan'),('on_loan','available'),('on_loan','in_transit'),('in_transit','available'),
 ('on_loan','reserved'),('in_transit','reserved'),('reserved','on_loan'),('reserved','available'),
 ('available','damaged'),('on_loan','damaged'),('damaged','available'),
 ('on_loan','lost'),('available','lost'),('lost','available'),
 ('damaged','withdrawn'),('lost','withdrawn');
CREATE TABLE copy_status_history (
  id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  copy_id     uuid NOT NULL REFERENCES book_copies(id) ON DELETE CASCADE,
  from_status text, to_status text NOT NULL,
  changed_at  timestamptz NOT NULL DEFAULT now(),
  changed_by  uuid
);
CREATE INDEX idx_copy_hist ON copy_status_history(copy_id, changed_at DESC);

CREATE OR REPLACE FUNCTION trg_copy_status_guard() RETURNS trigger AS $$
BEGIN
  IF NEW.status IS DISTINCT FROM OLD.status THEN
    IF NOT EXISTS (SELECT 1 FROM copy_status_transitions t WHERE t.from_status = OLD.status AND t.to_status = NEW.status) THEN
      RAISE EXCEPTION 'Transisi status eksemplar tidak valid: % -> %', OLD.status, NEW.status USING ERRCODE = 'check_violation';
    END IF;
    INSERT INTO copy_status_history(copy_id, from_status, to_status, changed_by)
      VALUES (NEW.id, OLD.status, NEW.status, NULLIF(current_setting('elms.user_id', true), '')::uuid);
    NEW.version := OLD.version + 1;
  END IF;
  NEW.updated_at := now();
  RETURN NEW;
END; $$ LANGUAGE plpgsql;
CREATE TRIGGER trg_copy_status_guard BEFORE UPDATE ON book_copies
  FOR EACH ROW EXECUTE FUNCTION trg_copy_status_guard();
CREATE OR REPLACE FUNCTION trg_copy_status_init() RETURNS trigger AS $$
BEGIN INSERT INTO copy_status_history(copy_id, from_status, to_status, changed_by)
  VALUES (NEW.id, NULL, NEW.status, NULLIF(current_setting('elms.user_id', true), '')::uuid); RETURN NULL; END; $$ LANGUAGE plpgsql;
CREATE TRIGGER trg_copy_status_init AFTER INSERT ON book_copies FOR EACH ROW EXECUTE FUNCTION trg_copy_status_init();

CREATE TABLE copy_movements (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  copy_id        uuid NOT NULL REFERENCES book_copies(id),
  from_branch_id uuid NOT NULL REFERENCES branches(id),
  to_branch_id   uuid NOT NULL REFERENCES branches(id),
  reason         text NOT NULL CHECK (reason IN ('transfer','return_transit','arrival')),
  moved_by       uuid REFERENCES users(id),
  moved_at       timestamptz NOT NULL DEFAULT now(),
  note           text,
  CHECK (from_branch_id <> to_branch_id)
);
CREATE INDEX idx_movements_copy ON copy_movements(copy_id, moved_at DESC);
CREATE TABLE stock_opname_sessions (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  branch_id uuid NOT NULL REFERENCES branches(id),
  status text NOT NULL DEFAULT 'open' CHECK (status IN ('open','closed')),
  started_by uuid NOT NULL REFERENCES users(id),
  started_at timestamptz NOT NULL DEFAULT now(),
  closed_at timestamptz, note text
);
CREATE UNIQUE INDEX uq_open_opname_per_branch ON stock_opname_sessions(branch_id) WHERE status = 'open';
CREATE TABLE stock_opname_items (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  session_id uuid NOT NULL REFERENCES stock_opname_sessions(id) ON DELETE CASCADE,
  copy_id uuid NOT NULL REFERENCES book_copies(id),
  scanned_by uuid NOT NULL REFERENCES users(id),
  scanned_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (session_id, copy_id)
);

-- ---------- 8. Sirkulasi ----------
CREATE TABLE borrowing_transactions (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  tx_no           text NOT NULL UNIQUE,
  member_id       uuid NOT NULL REFERENCES library_members(id),
  branch_id       uuid NOT NULL REFERENCES branches(id),
  staff_id        uuid NOT NULL REFERENCES users(id),
  borrowed_at     timestamptz NOT NULL DEFAULT now(),   -- waktu kejadian bisnis
  recorded_at     timestamptz NOT NULL DEFAULT now(),   -- waktu input ke sistem
  is_backfilled   boolean NOT NULL DEFAULT false,       -- input susulan (prosedur offline)
  note            text
);
CREATE INDEX idx_btx_member ON borrowing_transactions(member_id, borrowed_at DESC);
CREATE INDEX idx_btx_branch ON borrowing_transactions(branch_id, borrowed_at DESC);
CREATE TABLE borrowing_details (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  transaction_id uuid NOT NULL REFERENCES borrowing_transactions(id) ON DELETE CASCADE,
  copy_id        uuid NOT NULL REFERENCES book_copies(id),
  due_date       date NOT NULL,
  renewal_count  integer NOT NULL DEFAULT 0 CHECK (renewal_count >= 0),
  status         text NOT NULL DEFAULT 'active' CHECK (status IN ('active','returned','lost')),
  returned_at    timestamptz,
  CHECK ((status = 'active') = (returned_at IS NULL) OR status = 'lost')
);
-- Jaminan tingkat database: satu eksemplar hanya boleh punya SATU pinjaman aktif
CREATE UNIQUE INDEX uq_active_loan_per_copy ON borrowing_details(copy_id) WHERE status = 'active';
CREATE INDEX idx_bdet_tx ON borrowing_details(transaction_id);
CREATE INDEX idx_bdet_overdue ON borrowing_details(due_date) WHERE status = 'active';
CREATE TABLE loan_renewals (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  detail_id uuid NOT NULL REFERENCES borrowing_details(id) ON DELETE CASCADE,
  old_due_date date NOT NULL, new_due_date date NOT NULL,
  renewed_by uuid NOT NULL REFERENCES users(id), renewed_at timestamptz NOT NULL DEFAULT now(),
  CHECK (new_due_date > old_due_date)
);
CREATE TABLE return_transactions (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  return_no   text NOT NULL UNIQUE,
  detail_id   uuid NOT NULL UNIQUE REFERENCES borrowing_details(id),
  branch_id   uuid NOT NULL REFERENCES branches(id),
  staff_id    uuid NOT NULL REFERENCES users(id),
  returned_at timestamptz NOT NULL DEFAULT now(),
  recorded_at timestamptz NOT NULL DEFAULT now(),
  is_backfilled boolean NOT NULL DEFAULT false,
  condition   text NOT NULL CHECK (condition IN ('good','damaged','lost')),
  days_late   integer NOT NULL DEFAULT 0 CHECK (days_late >= 0),
  note        text
);
CREATE INDEX idx_rtx_branch ON return_transactions(branch_id, returned_at DESC);
CREATE TABLE reservations (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  record_id          uuid NOT NULL REFERENCES bibliographic_records(id),
  member_id          uuid NOT NULL REFERENCES library_members(id),
  pickup_branch_id   uuid NOT NULL REFERENCES branches(id),
  status             text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','ready','fulfilled','expired','cancelled')),
  queued_at          timestamptz NOT NULL DEFAULT now(),
  ready_at           timestamptz,
  hold_expires_at    timestamptz,
  held_copy_id       uuid REFERENCES book_copies(id),
  fulfilled_detail_id uuid REFERENCES borrowing_details(id),
  cancel_reason      text,
  updated_at         timestamptz NOT NULL DEFAULT now(),
  CHECK (status <> 'ready' OR (held_copy_id IS NOT NULL AND hold_expires_at IS NOT NULL))
);
CREATE UNIQUE INDEX uq_active_reservation ON reservations(member_id, record_id) WHERE status IN ('queued','ready');
CREATE UNIQUE INDEX uq_held_copy ON reservations(held_copy_id) WHERE status = 'ready';
CREATE INDEX idx_resv_queue ON reservations(record_id, queued_at) WHERE status = 'queued';
CREATE INDEX idx_resv_expiry ON reservations(hold_expires_at) WHERE status = 'ready';

-- ---------- 9. Denda ----------
CREATE TABLE fines (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  member_id     uuid NOT NULL REFERENCES library_members(id),
  detail_id     uuid REFERENCES borrowing_details(id),
  fine_type     text NOT NULL CHECK (fine_type IN ('late','lost','damaged')),
  days_late     integer CHECK (days_late >= 0),
  amount        bigint NOT NULL CHECK (amount > 0),
  amount_paid   bigint NOT NULL DEFAULT 0 CHECK (amount_paid >= 0),
  amount_waived bigint NOT NULL DEFAULT 0 CHECK (amount_waived >= 0),
  status        text NOT NULL DEFAULT 'unpaid' CHECK (status IN ('unpaid','partial','paid','waived')),
  assessed_at   timestamptz NOT NULL DEFAULT now(),
  note          text,
  updated_at    timestamptz NOT NULL DEFAULT now(),
  CHECK (amount_paid + amount_waived <= amount)
);
CREATE UNIQUE INDEX uq_fine_per_loan_type ON fines(detail_id, fine_type) WHERE detail_id IS NOT NULL;
CREATE INDEX idx_fines_member_status ON fines(member_id, status);
CREATE TABLE fine_payments (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  fine_id uuid NOT NULL REFERENCES fines(id),
  receipt_no text NOT NULL UNIQUE,
  amount bigint NOT NULL CHECK (amount > 0),
  method text NOT NULL DEFAULT 'cash' CHECK (method IN ('cash')),
  received_by uuid NOT NULL REFERENCES users(id),
  paid_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE fine_waivers (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  fine_id uuid NOT NULL REFERENCES fines(id),
  amount bigint NOT NULL CHECK (amount > 0),
  reason text NOT NULL CHECK (length(trim(reason)) > 0),
  waived_by uuid NOT NULL REFERENCES users(id),
  waived_at timestamptz NOT NULL DEFAULT now()
);

-- ---------- 10. Pendukung ----------
CREATE TABLE doc_counters (counter_key text PRIMARY KEY, last_value bigint NOT NULL DEFAULT 0);
CREATE OR REPLACE FUNCTION next_doc_number(p_prefix text, p_branch text, p_year integer) RETURNS text AS $$
DECLARE v bigint; k text := p_prefix || '/' || p_branch || '/' || p_year;
BEGIN
  INSERT INTO doc_counters(counter_key, last_value) VALUES (k, 1)
  ON CONFLICT (counter_key) DO UPDATE SET last_value = doc_counters.last_value + 1
  RETURNING last_value INTO v;
  RETURN k || '/' || lpad(v::text, 4, '0');
END; $$ LANGUAGE plpgsql;

CREATE TABLE notifications (
  id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  recipient_user_id uuid REFERENCES users(id),
  recipient_email   citext NOT NULL,
  notification_type text NOT NULL,
  subject           text NOT NULL,
  body              text NOT NULL,
  status            text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','sent','failed','cancelled')),
  attempts          integer NOT NULL DEFAULT 0,
  next_attempt_at   timestamptz NOT NULL DEFAULT now(),
  sent_at           timestamptz,
  last_error        text,
  related_type      text, related_id uuid,
  dedupe_key        text UNIQUE,
  created_at        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_notif_pending ON notifications(next_attempt_at) WHERE status = 'pending';
CREATE TABLE audit_logs (
  id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  occurred_at   timestamptz NOT NULL DEFAULT now(),
  actor_user_id uuid,
  actor_ip      inet,
  action        text NOT NULL,
  entity_type   text NOT NULL,
  entity_id     text,
  before_data   jsonb,
  after_data    jsonb,
  request_id    text
);
CREATE INDEX idx_audit_entity ON audit_logs(entity_type, entity_id);
CREATE INDEX idx_audit_actor ON audit_logs(actor_user_id, occurred_at DESC);
CREATE INDEX idx_audit_time ON audit_logs(occurred_at DESC);
CREATE OR REPLACE FUNCTION trg_audit_immutable() RETURNS trigger AS $$
BEGIN RAISE EXCEPTION 'audit_logs bersifat append-only' USING ERRCODE = 'insufficient_privilege'; END; $$ LANGUAGE plpgsql;
CREATE TRIGGER trg_audit_immutable BEFORE UPDATE OR DELETE ON audit_logs FOR EACH ROW EXECUTE FUNCTION trg_audit_immutable();
-- Idempotensi lintas endpoint (peminjaman, pengembalian, pembayaran). Dibersihkan job harian (> 24 jam).
CREATE TABLE idempotency_keys (
  id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id       uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  endpoint      text NOT NULL,
  idem_key      text NOT NULL,
  request_hash  text NOT NULL,
  response_code integer,
  response_body jsonb,
  created_at    timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, endpoint, idem_key)
);
CREATE INDEX idx_idem_created ON idempotency_keys(created_at);
CREATE TABLE import_jobs (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  job_type text NOT NULL CHECK (job_type IN ('collections','members')),
  mode text NOT NULL CHECK (mode IN ('dry_run','commit')),
  file_name text NOT NULL,
  status text NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','running','completed','failed')),
  total_rows integer, valid_rows integer, error_rows integer, error_report jsonb,
  created_by uuid NOT NULL REFERENCES users(id),
  created_at timestamptz NOT NULL DEFAULT now(), finished_at timestamptz
);

-- ---------- updated_at triggers ----------
DO $$ DECLARE t text; BEGIN
  FOREACH t IN ARRAY ARRAY['branches','users','library_members','bibliographic_records','suppliers',
      'procurement_requests','reservations','fines'] LOOP
    EXECUTE format('CREATE TRIGGER trg_%s_updated BEFORE UPDATE ON %I FOR EACH ROW EXECUTE FUNCTION set_updated_at()', t, t);
  END LOOP; END $$;

-- ---------- Views ----------
CREATE VIEW v_record_availability AS
SELECT c.record_id, c.current_branch_id AS branch_id,
       count(*) FILTER (WHERE c.status IN ('available','reserved','on_loan','in_transit','damaged','lost')) AS total_copies,
       count(*) FILTER (WHERE c.status = 'available') AS available_copies
FROM book_copies c WHERE c.status <> 'withdrawn' GROUP BY c.record_id, c.current_branch_id;
CREATE VIEW v_overdue_loans AS
SELECT d.id AS detail_id, t.member_id, d.copy_id, d.due_date,
       (CURRENT_DATE - d.due_date) AS days_overdue, t.branch_id AS borrowed_branch_id
FROM borrowing_details d JOIN borrowing_transactions t ON t.id = d.transaction_id
WHERE d.status = 'active' AND d.due_date < CURRENT_DATE;
