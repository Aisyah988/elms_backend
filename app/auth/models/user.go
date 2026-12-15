// Package models berisi struct GORM (pemetaan tabel), DTO, dan aturan domain autentikasi.
package models

import (
	"errors"
	"time"
)

// ErrNotFound dikembalikan repository saat baris tidak ada (menggantikan gorm.ErrRecordNotFound).
var ErrNotFound = errors.New("data tidak ditemukan")

// User memetakan tabel users.
type User struct {
	ID               string     `gorm:"column:id;primaryKey"`
	Email            string     `gorm:"column:email"`
	PasswordHash     string     `gorm:"column:password_hash"`
	FullName         string     `gorm:"column:full_name"`
	UserType         string     `gorm:"column:user_type"` // staff | member
	Status           string     `gorm:"column:status"`    // active | inactive
	FailedLoginCount int        `gorm:"column:failed_login_count"`
	LockedUntil      *time.Time `gorm:"column:locked_until"`
	LastLoginAt      *time.Time `gorm:"column:last_login_at"`
	CreatedAt        time.Time  `gorm:"column:created_at"`
	UpdatedAt        time.Time  `gorm:"column:updated_at"`
}

func (User) TableName() string { return "users" }

// Session memetakan tabel sessions. Hanya hash token yang disimpan.
type Session struct {
	ID         string    `gorm:"column:id;primaryKey;default:gen_random_uuid()"`
	UserID     string    `gorm:"column:user_id"`
	TokenHash  string    `gorm:"column:token_hash"`
	CSRFToken  string    `gorm:"column:csrf_token"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	LastSeenAt time.Time `gorm:"column:last_seen_at"`
	ExpiresAt  time.Time `gorm:"column:expires_at"`
	IP         *string   `gorm:"column:ip"`
	UserAgent  *string   `gorm:"column:user_agent"`
}

func (Session) TableName() string { return "sessions" }

// AuditLog memetakan tabel audit_logs (append-only; dijaga trigger di database).
type AuditLog struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement"`
	OccurredAt  time.Time `gorm:"column:occurred_at"`
	ActorUserID *string   `gorm:"column:actor_user_id"`
	ActorIP     *string   `gorm:"column:actor_ip"`
	Action      string    `gorm:"column:action"`
	EntityType  string    `gorm:"column:entity_type"`
	EntityID    *string   `gorm:"column:entity_id"`
	BeforeData  *string   `gorm:"column:before_data;type:jsonb"`
	AfterData   *string   `gorm:"column:after_data;type:jsonb"`
	RequestID   *string   `gorm:"column:request_id"`
}

func (AuditLog) TableName() string { return "audit_logs" }
