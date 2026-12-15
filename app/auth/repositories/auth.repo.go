package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/Aisyah988/elms_backend/app/auth/models"
	"github.com/Aisyah988/elms_backend/config"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AuthRepo interface {
	// FindUserByIdentifier mencari berdasarkan email atau nomor anggota. models.ErrNotFound bila tidak ada.
	FindUserByIdentifier(ctx context.Context, identifier string) (*models.User, error)
	// RecordLoginFailure menambah penghitung gagal (dengan penguncian baris) dan mengunci akun bila batas tercapai.
	RecordLoginFailure(ctx context.Context, userID string, policy models.LockoutPolicy, now time.Time) (*time.Time, error)
	ResetLoginFailure(ctx context.Context, userID string, now time.Time) error

	CreateSession(ctx context.Context, s *models.Session) error
	FindSessionByTokenHash(ctx context.Context, tokenHash string) (*models.Session, error)
	TouchSession(ctx context.Context, sessionID string, lastSeen, expires time.Time) error
	DeleteSession(ctx context.Context, tokenHash string) error

	// LoadPrincipal memuat user aktif beserta role, permission, dan penempatan cabang.
	LoadPrincipal(ctx context.Context, userID string) (*models.Principal, error)
	WriteAudit(ctx context.Context, e *models.AuditLog) error
}

type authConstructor struct {
	db *config.Database
}

func (r *authConstructor) conn(ctx context.Context) *gorm.DB {
	return r.db.DB[config.DBElms].WithContext(ctx)
}

// FindUserByIdentifier implements AuthRepo.
func (r *authConstructor) FindUserByIdentifier(ctx context.Context, identifier string) (*models.User, error) {
	members := r.db.DB[config.DBElms].Table("library_members").Select("user_id").Where("member_no = ?", identifier)

	var u models.User
	err := r.conn(ctx).Where("email = ?", identifier).Or("id IN (?)", members).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// RecordLoginFailure implements AuthRepo.
func (r *authConstructor) RecordLoginFailure(ctx context.Context, userID string, policy models.LockoutPolicy, now time.Time) (*time.Time, error) {
	var lockedUntil *time.Time
	err := r.conn(ctx).Transaction(func(tx *gorm.DB) error {
		var u models.User
		// FOR UPDATE: dua login gagal bersamaan tidak boleh menghilangkan satu hitungan.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&u, "id = ?", userID).Error; err != nil {
			return err
		}
		count, lu := policy.OnFailure(u.FailedLoginCount, now)
		lockedUntil = lu
		var lockCol any = gorm.Expr("NULL")
		if lu != nil {
			lockCol = *lu
		}
		return tx.Model(&models.User{}).Where("id = ?", userID).
			Updates(map[string]any{"failed_login_count": count, "locked_until": lockCol}).Error
	})
	if err != nil {
		return nil, err
	}
	return lockedUntil, nil
}

// ResetLoginFailure implements AuthRepo.
func (r *authConstructor) ResetLoginFailure(ctx context.Context, userID string, now time.Time) error {
	return r.conn(ctx).Model(&models.User{}).Where("id = ?", userID).
		Updates(map[string]any{"failed_login_count": 0, "locked_until": gorm.Expr("NULL"), "last_login_at": now}).Error
}

// CreateSession implements AuthRepo.
func (r *authConstructor) CreateSession(ctx context.Context, s *models.Session) error {
	return r.conn(ctx).Create(s).Error
}

// FindSessionByTokenHash implements AuthRepo.
func (r *authConstructor) FindSessionByTokenHash(ctx context.Context, tokenHash string) (*models.Session, error) {
	var s models.Session
	err := r.conn(ctx).Where("token_hash = ?", tokenHash).First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// TouchSession implements AuthRepo.
func (r *authConstructor) TouchSession(ctx context.Context, sessionID string, lastSeen, expires time.Time) error {
	return r.conn(ctx).Model(&models.Session{}).Where("id = ?", sessionID).
		Updates(map[string]any{"last_seen_at": lastSeen, "expires_at": expires}).Error
}

// DeleteSession implements AuthRepo.
func (r *authConstructor) DeleteSession(ctx context.Context, tokenHash string) error {
	return r.conn(ctx).Where("token_hash = ?", tokenHash).Delete(&models.Session{}).Error
}

// LoadPrincipal implements AuthRepo.
func (r *authConstructor) LoadPrincipal(ctx context.Context, userID string) (*models.Principal, error) {
	var u models.User
	err := r.conn(ctx).Where("status = ?", "active").First(&u, "id = ?", userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, models.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	var roles, perms, branches []string
	if err := r.conn(ctx).Table("roles AS r").
		Joins("JOIN user_roles ur ON ur.role_id = r.id").
		Where("ur.user_id = ?", userID).Order("r.code").
		Pluck("r.code", &roles).Error; err != nil {
		return nil, err
	}
	if err := r.conn(ctx).Table("user_roles AS ur").
		Joins("JOIN role_permissions rp ON rp.role_id = ur.role_id").
		Joins("JOIN permissions p ON p.id = rp.permission_id").
		Where("ur.user_id = ?", userID).Distinct().
		Pluck("p.code", &perms).Error; err != nil {
		return nil, err
	}
	if err := r.conn(ctx).Table("user_branches").
		Where("user_id = ?", userID).Order("branch_id").
		Pluck("branch_id", &branches).Error; err != nil {
		return nil, err
	}

	permissions := make([]models.Permission, 0, len(perms))
	for _, p := range perms {
		permissions = append(permissions, models.Permission(p))
	}
	return models.NewPrincipal(u.ID, u.Email, u.FullName, u.UserType, roles, branches, permissions), nil
}

// WriteAudit implements AuthRepo.
func (r *authConstructor) WriteAudit(ctx context.Context, e *models.AuditLog) error {
	return r.conn(ctx).Create(e).Error
}

func InitAuthRepo(db *config.Database) AuthRepo {
	return &authConstructor{db: db}
}
