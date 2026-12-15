package models

import "time"

// LoginRequest sesuai schema LoginRequest di openapi.yaml.
type LoginRequest struct {
	Identifier string `json:"identifier" binding:"required"` // email atau nomor anggota
	Password   string `json:"password" binding:"required"`
}

// ClientMeta berisi data klien untuk audit.
type ClientMeta struct {
	IP        string
	UserAgent string
	RequestID string
}

type UserInfo struct {
	ID       string   `json:"id"`
	Email    string   `json:"email"`
	FullName string   `json:"full_name"`
	UserType string   `json:"user_type"`
	Roles    []string `json:"roles"`
}

// SessionInfo sesuai schema Session di openapi.yaml.
type SessionInfo struct {
	User               UserInfo `json:"user"`
	Permissions        []string `json:"permissions"`
	CSRFToken          string   `json:"csrf_token"`
	BranchIDs          []string `json:"branch_ids"`
	IdleTimeoutMinutes int      `json:"idle_timeout_minutes"`
}

func NewSessionInfo(p *Principal) SessionInfo {
	roles, branches := p.Roles, p.BranchIDs
	if roles == nil {
		roles = []string{}
	}
	if branches == nil {
		branches = []string{}
	}
	return SessionInfo{
		User:               UserInfo{ID: p.UserID, Email: p.Email, FullName: p.FullName, UserType: p.UserType, Roles: roles},
		Permissions:        p.Permissions(),
		CSRFToken:          p.CSRFToken,
		BranchIDs:          branches,
		IdleTimeoutMinutes: int(IdleTimeout / time.Minute),
	}
}

// LoginResult dikembalikan service ke handler.
type LoginResult struct {
	RawToken string // hanya untuk cookie; tidak pernah disimpan atau dicatat
	Info     SessionInfo
}
