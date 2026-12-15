package services

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Aisyah988/elms_backend/app/auth/models"
	"github.com/Aisyah988/elms_backend/utils"
)

var t0 = time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC)

// ---------- repo palsu ----------

type fakeRepo struct {
	users    map[string]*models.User // kunci: identifier
	sessions map[string]*models.Session
	audits   []*models.AuditLog
	touched  int
	failErr  error
}

func newFake() *fakeRepo {
	return &fakeRepo{users: map[string]*models.User{}, sessions: map[string]*models.Session{}}
}

func (f *fakeRepo) FindUserByIdentifier(_ context.Context, id string) (*models.User, error) {
	if u, ok := f.users[id]; ok {
		return u, nil
	}
	return nil, models.ErrNotFound
}
func (f *fakeRepo) RecordLoginFailure(_ context.Context, userID string, p models.LockoutPolicy, now time.Time) (*time.Time, error) {
	for _, u := range f.users {
		if u.ID == userID {
			c, lu := p.OnFailure(u.FailedLoginCount, now)
			u.FailedLoginCount, u.LockedUntil = c, lu
			return lu, nil
		}
	}
	return nil, models.ErrNotFound
}
func (f *fakeRepo) ResetLoginFailure(_ context.Context, userID string, _ time.Time) error {
	for _, u := range f.users {
		if u.ID == userID {
			u.FailedLoginCount, u.LockedUntil = 0, nil
		}
	}
	return nil
}
func (f *fakeRepo) CreateSession(_ context.Context, s *models.Session) error {
	s.ID = "sess-1"
	f.sessions[s.TokenHash] = s
	return nil
}
func (f *fakeRepo) FindSessionByTokenHash(_ context.Context, h string) (*models.Session, error) {
	if s, ok := f.sessions[h]; ok {
		return s, nil
	}
	return nil, models.ErrNotFound
}
func (f *fakeRepo) TouchSession(context.Context, string, time.Time, time.Time) error {
	f.touched++
	return nil
}
func (f *fakeRepo) DeleteSession(_ context.Context, h string) error {
	delete(f.sessions, h)
	return nil
}
func (f *fakeRepo) LoadPrincipal(_ context.Context, userID string) (*models.Principal, error) {
	for _, u := range f.users {
		if u.ID == userID && u.Status == "active" {
			return models.NewPrincipal(u.ID, u.Email, u.FullName, u.UserType, []string{models.RoleLibrarian}, nil, []models.Permission{models.CatalogRead}), nil
		}
	}
	return nil, models.ErrNotFound
}
func (f *fakeRepo) WriteAudit(_ context.Context, e *models.AuditLog) error {
	if f.failErr != nil {
		return f.failErr
	}
	f.audits = append(f.audits, e)
	return nil
}
func (f *fakeRepo) actions() string {
	var a []string
	for _, e := range f.audits {
		a = append(a, e.Action)
	}
	return strings.Join(a, ",")
}

// ---------- hasher palsu ----------

type fakeHasher struct{ verifyCalls int }

func (h *fakeHasher) Hash(p string) (string, error) { return "hash:" + p, nil }
func (h *fakeHasher) Verify(enc, p string) bool     { h.verifyCalls++; return enc == "hash:"+p }

func setup() (*authConstructor, *fakeRepo, *fakeHasher) {
	repo, hasher := newFake(), &fakeHasher{}
	repo.users["budi@elms.test"] = &models.User{ID: "u1", Email: "budi@elms.test", PasswordHash: "hash:benar", FullName: "Budi", UserType: "staff", Status: "active"}
	repo.users["off@elms.test"] = &models.User{ID: "u2", Email: "off@elms.test", PasswordHash: "hash:benar", Status: "inactive"}
	svc := &authConstructor{repo: repo, hasher: hasher, now: func() time.Time { return t0 }}
	return svc, repo, hasher
}

var meta = models.ClientMeta{IP: "10.0.0.1", UserAgent: "test", RequestID: "rid-1"}

func appErr(t *testing.T, err error, status int, code string) *utils.AppError {
	t.Helper()
	ae, ok := utils.AsAppError(err)
	if !ok || ae.Status != status || ae.Code != code {
		t.Fatalf("ingin %d %s, dapat %v", status, code, err)
	}
	return ae
}

// ---------- tes ----------

func TestLoginSuccess(t *testing.T) {
	svc, repo, _ := setup()
	res, err := svc.Login(context.Background(), models.LoginRequest{Identifier: " budi@elms.test ", Password: "benar"}, meta)
	if err != nil {
		t.Fatal(err)
	}
	if res.RawToken == "" || res.Info.CSRFToken == "" || res.Info.User.ID != "u1" || res.Info.Permissions[0] != "catalog.read" {
		t.Fatalf("hasil login salah: %+v", res)
	}
	s := repo.sessions[utils.HashToken(res.RawToken)]
	if s == nil || s.UserID != "u1" || !s.ExpiresAt.Equal(t0.Add(30*time.Minute)) {
		t.Fatalf("sesi salah: %+v", s)
	}
	if _, stored := repo.sessions[res.RawToken]; stored {
		t.Fatal("token mentah tidak boleh disimpan, hanya hash")
	}
	if repo.actions() != "auth.login" {
		t.Fatalf("audit: %s", repo.actions())
	}
}

func TestLoginValidation(t *testing.T) {
	svc, _, _ := setup()
	_, err := svc.Login(context.Background(), models.LoginRequest{}, meta)
	ae := appErr(t, err, http.StatusUnprocessableEntity, utils.CodeValidationFailed)
	if len(ae.Fields) != 2 {
		t.Fatalf("harus 2 kolom bermasalah: %v", ae.Fields)
	}
}

func TestLoginUnknownUserSameErrorAndTiming(t *testing.T) {
	svc, repo, hasher := setup()
	_, err := svc.Login(context.Background(), models.LoginRequest{Identifier: "tidak@ada", Password: "x"}, meta)
	unknown := appErr(t, err, 401, utils.CodeUnauthenticated)
	if hasher.verifyCalls != 1 {
		t.Fatal("harus tetap memanggil Verify (hash dummy) agar waktu respons setara")
	}
	_, err = svc.Login(context.Background(), models.LoginRequest{Identifier: "budi@elms.test", Password: "salah"}, meta)
	wrong := appErr(t, err, 401, utils.CodeUnauthenticated)
	if unknown.Message != wrong.Message {
		t.Fatal("pesan harus sama agar tidak membocorkan akun terdaftar")
	}
	if repo.actions() != "auth.login_failed,auth.login_failed" {
		t.Fatalf("audit: %s", repo.actions())
	}
}

func TestLoginInactive(t *testing.T) {
	svc, _, _ := setup()
	_, err := svc.Login(context.Background(), models.LoginRequest{Identifier: "off@elms.test", Password: "benar"}, meta)
	appErr(t, err, 401, utils.CodeUnauthenticated)
}

func TestLockoutAfterFiveFailures(t *testing.T) {
	svc, repo, _ := setup()
	req := models.LoginRequest{Identifier: "budi@elms.test", Password: "salah"}
	for i := 1; i <= 4; i++ {
		_, err := svc.Login(context.Background(), req, meta)
		appErr(t, err, 401, utils.CodeUnauthenticated)
	}
	_, err := svc.Login(context.Background(), req, meta)
	ae := appErr(t, err, http.StatusLocked, utils.CodeAccountLocked)
	if data, _ := ae.Data.(map[string]any); data["locked_until"] != t0.Add(15*time.Minute).Format(time.RFC3339) {
		t.Fatalf("locked_until salah: %v", ae.Data)
	}
	// password benar pun ditolak selama terkunci
	_, err = svc.Login(context.Background(), models.LoginRequest{Identifier: "budi@elms.test", Password: "benar"}, meta)
	appErr(t, err, http.StatusLocked, utils.CodeAccountLocked)
	if !strings.Contains(repo.actions(), "auth.account_locked") || !strings.Contains(repo.actions(), "auth.login_blocked") {
		t.Fatalf("audit: %s", repo.actions())
	}
	// setelah 15 menit bisa login lagi dan penghitung bersih
	svc.now = func() time.Time { return t0.Add(15 * time.Minute) }
	if _, err := svc.Login(context.Background(), models.LoginRequest{Identifier: "budi@elms.test", Password: "benar"}, meta); err != nil {
		t.Fatalf("setelah kunci berakhir harus bisa login: %v", err)
	}
	if u := repo.users["budi@elms.test"]; u.FailedLoginCount != 0 || u.LockedUntil != nil {
		t.Fatalf("penghitung harus di-reset: %+v", u)
	}
}

func TestSuccessResetsFailureCounter(t *testing.T) {
	svc, repo, _ := setup()
	_, _ = svc.Login(context.Background(), models.LoginRequest{Identifier: "budi@elms.test", Password: "salah"}, meta)
	_, _ = svc.Login(context.Background(), models.LoginRequest{Identifier: "budi@elms.test", Password: "salah"}, meta)
	if repo.users["budi@elms.test"].FailedLoginCount != 2 {
		t.Fatal("harus 2")
	}
	if _, err := svc.Login(context.Background(), models.LoginRequest{Identifier: "budi@elms.test", Password: "benar"}, meta); err != nil {
		t.Fatal(err)
	}
	if repo.users["budi@elms.test"].FailedLoginCount != 0 {
		t.Fatal("harus di-reset saat sukses")
	}
}

func TestAuditFailureDoesNotBreakLogin(t *testing.T) {
	svc, repo, _ := setup()
	repo.failErr = errors.New("db audit down")
	if _, err := svc.Login(context.Background(), models.LoginRequest{Identifier: "budi@elms.test", Password: "benar"}, meta); err != nil {
		t.Fatalf("kegagalan audit tidak boleh menggagalkan login: %v", err)
	}
}

func TestLogout(t *testing.T) {
	svc, repo, _ := setup()
	res, _ := svc.Login(context.Background(), models.LoginRequest{Identifier: "budi@elms.test", Password: "benar"}, meta)
	if err := svc.Logout(context.Background(), res.RawToken, meta); err != nil {
		t.Fatal(err)
	}
	if len(repo.sessions) != 0 {
		t.Fatal("sesi harus terhapus")
	}
	if err := svc.Logout(context.Background(), res.RawToken, meta); err != nil || svc.Logout(context.Background(), "", meta) != nil {
		t.Fatal("logout harus idempoten")
	}
	if repo.actions() != "auth.login,auth.logout" {
		t.Fatalf("audit: %s", repo.actions())
	}
}

func TestAuthenticate(t *testing.T) {
	svc, repo, _ := setup()
	res, _ := svc.Login(context.Background(), models.LoginRequest{Identifier: "budi@elms.test", Password: "benar"}, meta)

	// 10 menit kemudian: sah, dan sesi diperpanjang (touch)
	svc.now = func() time.Time { return t0.Add(10 * time.Minute) }
	p, err := svc.Authenticate(context.Background(), res.RawToken)
	if err != nil || p.UserID != "u1" || p.SessionID != "sess-1" || p.CSRFToken != res.Info.CSRFToken {
		t.Fatalf("principal salah: %+v %v", p, err)
	}
	if repo.touched != 1 {
		t.Fatalf("touch %d kali, ingin 1", repo.touched)
	}

	// token tak dikenal / kosong
	for _, tok := range []string{"", "salah"} {
		_, err = svc.Authenticate(context.Background(), tok)
		appErr(t, err, 401, utils.CodeUnauthenticated)
	}

	// idle 30 menit sejak login (ExpiresAt belum diperpanjang) -> kedaluwarsa
	repo.sessions[utils.HashToken(res.RawToken)].ExpiresAt = t0.Add(30 * time.Minute)
	svc.now = func() time.Time { return t0.Add(31 * time.Minute) }
	_, err = svc.Authenticate(context.Background(), res.RawToken)
	appErr(t, err, 401, utils.CodeUnauthenticated)

	// akun dinonaktifkan -> sesi tidak berlaku walau belum kedaluwarsa
	svc.now = func() time.Time { return t0.Add(5 * time.Minute) }
	repo.sessions[utils.HashToken(res.RawToken)].ExpiresAt = t0.Add(time.Hour)
	repo.users["budi@elms.test"].Status = "inactive"
	_, err = svc.Authenticate(context.Background(), res.RawToken)
	appErr(t, err, 401, utils.CodeUnauthenticated)
}
