package models

import "sort"

// Principal adalah identitas yang sudah terautentikasi pada satu request.
type Principal struct {
	UserID    string
	Email     string
	FullName  string
	UserType  string // staff | member
	Roles     []string
	BranchIDs []string // penempatan titik layanan (FR-007)
	SessionID string
	CSRFToken string
	perms     map[Permission]struct{}
}

func NewPrincipal(userID, email, fullName, userType string, roles, branchIDs []string, perms []Permission) *Principal {
	m := make(map[Permission]struct{}, len(perms))
	for _, p := range perms {
		m[p] = struct{}{}
	}
	return &Principal{UserID: userID, Email: email, FullName: fullName, UserType: userType, Roles: roles, BranchIDs: branchIDs, perms: m}
}

func (p *Principal) Has(perm Permission) bool {
	_, ok := p.perms[perm]
	return ok
}

// HasAny true bila memiliki salah satu permission.
func (p *Principal) HasAny(perms ...Permission) bool {
	for _, x := range perms {
		if p.Has(x) {
			return true
		}
	}
	return false
}

// Permissions mengembalikan daftar permission terurut.
func (p *Principal) Permissions() []string {
	out := make([]string, 0, len(p.perms))
	for k := range p.perms {
		out = append(out, string(k))
	}
	sort.Strings(out)
	return out
}
