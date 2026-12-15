package models

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC)

func TestLockout(t *testing.T) {
	p := DefaultLockout
	n := 0
	var lu *time.Time
	for i := 1; i <= 4; i++ {
		n, lu = p.OnFailure(n, t0)
		if lu != nil || n != i {
			t.Fatalf("gagal ke-%d: count=%d lock=%v", i, n, lu)
		}
	}
	n, lu = p.OnFailure(n, t0)
	if lu == nil || n != 0 || !lu.Equal(t0.Add(15*time.Minute)) {
		t.Fatalf("gagal ke-5 harus mengunci 15 menit: n=%d lu=%v", n, lu)
	}
	if !IsLocked(lu, t0.Add(14*time.Minute+59*time.Second)) || IsLocked(lu, t0.Add(15*time.Minute)) || IsLocked(nil, t0) {
		t.Fatal("IsLocked salah")
	}
}

func TestSessionPolicy(t *testing.T) {
	s := Session{CreatedAt: t0, LastSeenAt: t0, ExpiresAt: t0.Add(IdleTimeout)}
	if s.Expired(t0.Add(29*time.Minute)) || !s.Expired(t0.Add(30*time.Minute)) {
		t.Fatal("batas idle 30 menit salah")
	}
	if s.ShouldTouch(t0.Add(59*time.Second)) || !s.ShouldTouch(t0.Add(time.Minute)) {
		t.Fatal("ShouldTouch salah")
	}
	if got := s.NextExpiry(t0.Add(20 * time.Minute)); !got.Equal(t0.Add(50 * time.Minute)) {
		t.Fatalf("sliding salah: %v", got)
	}
	if got := s.NextExpiry(t0.Add(AbsoluteTimeout - 5*time.Minute)); !got.Equal(t0.Add(AbsoluteTimeout)) {
		t.Fatalf("batas absolut salah: %v", got)
	}
	s2 := Session{CreatedAt: t0, ExpiresAt: t0.Add(24 * time.Hour)}
	if !s2.Expired(t0.Add(AbsoluteTimeout)) {
		t.Fatal("sesi harus mati di batas absolut")
	}
}

func TestPrincipal(t *testing.T) {
	p := NewPrincipal("u1", "a@b.c", "Nama", "staff", []string{RoleLibrarian}, nil, []Permission{LoanProcess, CatalogRead})
	if !p.Has(CatalogRead) || p.Has(UserManage) || !p.HasAny(UserManage, LoanProcess) || p.HasAny() {
		t.Fatal("Has/HasAny salah")
	}
	if got := strings.Join(p.Permissions(), ","); got != "catalog.read,loan.process" {
		t.Fatalf("Permissions harus terurut: %s", got)
	}
	info := NewSessionInfo(p)
	if info.IdleTimeoutMinutes != 30 || info.BranchIDs == nil || info.User.Roles[0] != RoleLibrarian {
		t.Fatalf("SessionInfo salah: %+v", info)
	}
}

func TestPermissionsAndRolesMatchSeed(t *testing.T) {
	b, err := os.ReadFile("../../../db/seeds/seed.sql")
	if err != nil {
		t.Skip("seed.sql tidak ditemukan")
	}
	s := string(b)
	section := func(from string) string {
		i := strings.Index(s, from)
		if i < 0 {
			t.Fatalf("bagian %q tidak ditemukan", from)
		}
		j := strings.Index(s[i:], ";")
		return s[i : i+j]
	}
	codes := func(block string) []string {
		var out []string
		for _, m := range regexp.MustCompile(`\('([a-z_.]+)','`).FindAllStringSubmatch(block, -1) {
			out = append(out, m[1])
		}
		sort.Strings(out)
		return out
	}
	var wantPerm []string
	for _, p := range AllPermissions {
		wantPerm = append(wantPerm, string(p))
	}
	sort.Strings(wantPerm)
	if got := codes(section("INSERT INTO permissions")); strings.Join(got, ",") != strings.Join(wantPerm, ",") || len(got) != 26 {
		t.Fatalf("permission tidak sama dengan seed:\nseed=%v\nkode=%v", got, wantPerm)
	}
	wantRole := append([]string(nil), AllRoles...)
	sort.Strings(wantRole)
	if got := codes(section("INSERT INTO roles")); strings.Join(got, ",") != strings.Join(wantRole, ",") || len(got) != 8 {
		t.Fatalf("role tidak sama dengan seed:\nseed=%v\nkode=%v", got, wantRole)
	}
}
