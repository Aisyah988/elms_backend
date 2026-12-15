package models

import "time"

// LockoutPolicy: akun terkunci setelah MaxFailures gagal berturut-turut (FR-004, BRS-022).
type LockoutPolicy struct {
	MaxFailures int
	Duration    time.Duration
}

var DefaultLockout = LockoutPolicy{MaxFailures: 5, Duration: 15 * time.Minute}

// OnFailure menghitung kondisi baru setelah satu login gagal.
// Saat batas tercapai akun dikunci dan penghitung di-reset ke 0 (K-07).
func (p LockoutPolicy) OnFailure(current int, now time.Time) (newCount int, lockedUntil *time.Time) {
	current++
	if current >= p.MaxFailures {
		t := now.Add(p.Duration)
		return 0, &t
	}
	return current, nil
}

// IsLocked: true selama waktu sekarang masih sebelum lockedUntil.
func IsLocked(lockedUntil *time.Time, now time.Time) bool {
	return lockedUntil != nil && now.Before(*lockedUntil)
}

const (
	// IdleTimeout: sesi berakhir bila tidak aktif 30 menit (FR-002).
	IdleTimeout = 30 * time.Minute
	// AbsoluteTimeout: batas umur sesi walau terus aktif. Default sementara (K-06).
	AbsoluteTimeout = 12 * time.Hour
	// TouchInterval: pembaruan sesi dibatasi agar tidak menulis DB di setiap request.
	TouchInterval = time.Minute
)

// Expired: lewat batas idle (ExpiresAt) atau batas absolut.
func (s Session) Expired(now time.Time) bool {
	return !now.Before(s.ExpiresAt) || !now.Before(s.CreatedAt.Add(AbsoluteTimeout))
}

// NextExpiry menghitung expires_at baru (sliding) tanpa melewati batas absolut.
func (s Session) NextExpiry(now time.Time) time.Time {
	idle, abs := now.Add(IdleTimeout), s.CreatedAt.Add(AbsoluteTimeout)
	if abs.Before(idle) {
		return abs
	}
	return idle
}

// ShouldTouch: perbarui hanya bila sudah lewat TouchInterval sejak terakhir terlihat.
func (s Session) ShouldTouch(now time.Time) bool {
	return now.Sub(s.LastSeenAt) >= TouchInterval
}
