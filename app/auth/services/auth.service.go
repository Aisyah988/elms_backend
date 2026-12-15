package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Aisyah988/elms_backend/app/auth/models"
	Repo "github.com/Aisyah988/elms_backend/app/auth/repositories"
	"github.com/Aisyah988/elms_backend/utils"
)

type AuthService interface {
	Login(ctx context.Context, req models.LoginRequest, meta models.ClientMeta) (*models.LoginResult, error)
	Logout(ctx context.Context, rawToken string, meta models.ClientMeta) error
	// Authenticate memvalidasi token sesi dan mengembalikan principal (dipakai middleware).
	Authenticate(ctx context.Context, rawToken string) (*models.Principal, error)
}

type authConstructor struct {
	repo   Repo.AuthRepo
	hasher utils.PasswordHasher
	now    func() time.Time

	dummyOnce sync.Once
	dummyHash string
}

// Pesan sengaja sama untuk email tidak dikenal, password salah, dan akun nonaktif
// agar penyerang tidak bisa menebak akun mana yang terdaftar.
func errInvalidCredentials() *utils.AppError {
	return utils.NewAppError(http.StatusUnauthorized, utils.CodeUnauthenticated, "email/nomor anggota atau password salah")
}

func errLocked(until time.Time) *utils.AppError {
	e := utils.NewAppError(http.StatusLocked, utils.CodeAccountLocked, "akun terkunci sementara karena terlalu banyak percobaan gagal")
	e.Data = map[string]any{"locked_until": until.UTC().Format(time.RFC3339)}
	return e
}

func errSessionInvalid() *utils.AppError {
	return utils.NewAppError(http.StatusUnauthorized, utils.CodeUnauthenticated, "sesi tidak valid atau berakhir, silakan login")
}

// Login implements AuthService.
func (s *authConstructor) Login(ctx context.Context, req models.LoginRequest, meta models.ClientMeta) (*models.LoginResult, error) {
	identifier := strings.TrimSpace(req.Identifier)
	var fields []utils.FieldError
	if identifier == "" {
		fields = append(fields, utils.FieldError{Field: "identifier", Message: "wajib diisi"})
	}
	if req.Password == "" {
		fields = append(fields, utils.FieldError{Field: "password", Message: "wajib diisi"})
	}
	if len(fields) > 0 {
		return nil, utils.ErrValidation("data login tidak valid", fields...)
	}

	now := s.now()
	user, err := s.repo.FindUserByIdentifier(ctx, identifier)
	if errors.Is(err, models.ErrNotFound) {
		s.hasher.Verify(s.getDummyHash(), req.Password) // samakan waktu respons dengan akun yang ada
		s.audit(ctx, meta, nil, "auth.login_failed", "user", "", map[string]any{"reason": "unknown_identifier"})
		return nil, errInvalidCredentials()
	}
	if err != nil {
		return nil, err
	}

	if models.IsLocked(user.LockedUntil, now) {
		s.audit(ctx, meta, &user.ID, "auth.login_blocked", "user", user.ID, map[string]any{"reason": "locked"})
		return nil, errLocked(*user.LockedUntil)
	}
	if user.Status != "active" {
		s.hasher.Verify(s.getDummyHash(), req.Password)
		s.audit(ctx, meta, &user.ID, "auth.login_failed", "user", user.ID, map[string]any{"reason": "inactive"})
		return nil, errInvalidCredentials()
	}

	if !s.hasher.Verify(user.PasswordHash, req.Password) {
		lockedUntil, err := s.repo.RecordLoginFailure(ctx, user.ID, models.DefaultLockout, now)
		if err != nil {
			return nil, err
		}
		if lockedUntil != nil {
			s.audit(ctx, meta, &user.ID, "auth.account_locked", "user", user.ID, map[string]any{"locked_until": lockedUntil.UTC().Format(time.RFC3339)})
			return nil, errLocked(*lockedUntil)
		}
		s.audit(ctx, meta, &user.ID, "auth.login_failed", "user", user.ID, map[string]any{"reason": "wrong_password"})
		return nil, errInvalidCredentials()
	}

	// Sukses: reset penghitung, buat sesi.
	if err := s.repo.ResetLoginFailure(ctx, user.ID, now); err != nil {
		return nil, err
	}
	raw, hash, err := utils.NewToken()
	if err != nil {
		return nil, err
	}
	csrf, err := utils.NewCSRFToken()
	if err != nil {
		return nil, err
	}
	sess := &models.Session{
		UserID: user.ID, TokenHash: hash, CSRFToken: csrf,
		CreatedAt: now, LastSeenAt: now, ExpiresAt: now.Add(models.IdleTimeout),
		IP: strPtr(meta.IP), UserAgent: strPtr(meta.UserAgent),
	}
	if err := s.repo.CreateSession(ctx, sess); err != nil {
		return nil, err
	}
	principal, err := s.repo.LoadPrincipal(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	principal.SessionID, principal.CSRFToken = sess.ID, csrf

	s.audit(ctx, meta, &user.ID, "auth.login", "session", sess.ID, nil)
	return &models.LoginResult{RawToken: raw, Info: models.NewSessionInfo(principal)}, nil
}

// Logout implements AuthService. Idempoten: token tidak dikenal dianggap sudah logout.
func (s *authConstructor) Logout(ctx context.Context, rawToken string, meta models.ClientMeta) error {
	if rawToken == "" {
		return nil
	}
	hash := utils.HashToken(rawToken)
	sess, err := s.repo.FindSessionByTokenHash(ctx, hash)
	if errors.Is(err, models.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := s.repo.DeleteSession(ctx, hash); err != nil {
		return err
	}
	s.audit(ctx, meta, &sess.UserID, "auth.logout", "session", sess.ID, nil)
	return nil
}

// Authenticate implements AuthService.
func (s *authConstructor) Authenticate(ctx context.Context, rawToken string) (*models.Principal, error) {
	if rawToken == "" {
		return nil, errSessionInvalid()
	}
	sess, err := s.repo.FindSessionByTokenHash(ctx, utils.HashToken(rawToken))
	if errors.Is(err, models.ErrNotFound) {
		return nil, errSessionInvalid()
	}
	if err != nil {
		return nil, err
	}
	now := s.now()
	if sess.Expired(now) {
		return nil, errSessionInvalid()
	}
	principal, err := s.repo.LoadPrincipal(ctx, sess.UserID)
	if errors.Is(err, models.ErrNotFound) { // akun dinonaktifkan atau dihapus
		return nil, errSessionInvalid()
	}
	if err != nil {
		return nil, err
	}
	if sess.ShouldTouch(now) {
		if err := s.repo.TouchSession(ctx, sess.ID, now, sess.NextExpiry(now)); err != nil {
			utils.Log("warn", "Touch session", err.Error())
		}
	}
	principal.SessionID, principal.CSRFToken = sess.ID, sess.CSRFToken
	return principal, nil
}

func (s *authConstructor) getDummyHash() string {
	s.dummyOnce.Do(func() { s.dummyHash, _ = s.hasher.Hash("dummy-password-for-timing") })
	return s.dummyHash
}

// audit mencatat aksi; kegagalan mencatat tidak menggagalkan request tetapi masuk log error.
func (s *authConstructor) audit(ctx context.Context, meta models.ClientMeta, actor *string, action, entityType, entityID string, after map[string]any) {
	e := &models.AuditLog{
		OccurredAt: s.now(), ActorUserID: actor, ActorIP: strPtr(meta.IP),
		Action: action, EntityType: entityType, EntityID: strPtr(entityID), RequestID: strPtr(meta.RequestID),
	}
	if after != nil {
		if b, err := json.Marshal(after); err == nil {
			js := string(b)
			e.AfterData = &js
		}
	}
	if err := s.repo.WriteAudit(ctx, e); err != nil {
		utils.Log("error", "Audit", action+": "+err.Error())
	}
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func InitAuthService(repo Repo.AuthRepo, hasher utils.PasswordHasher) AuthService {
	return &authConstructor{repo: repo, hasher: hasher, now: time.Now}
}
