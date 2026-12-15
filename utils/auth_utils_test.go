package utils

import (
	"strings"
	"testing"
)

func TestTokens(t *testing.T) {
	r1, h1, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	r2, _, _ := NewToken()
	if r1 == r2 || len(r1) < 40 {
		t.Fatal("token harus acak dan panjang")
	}
	if h1 != HashToken(r1) || len(h1) != 64 || h1 == r1 {
		t.Fatal("hash harus deterministik, 64 hex, dan berbeda dari token")
	}
	if !EqualConstTime("abc", "abc") || EqualConstTime("abc", "abd") || EqualConstTime("abc", "ab") || EqualConstTime("", "x") {
		t.Fatal("EqualConstTime salah")
	}
}

func TestArgon2id(t *testing.T) {
	h := &Argon2idHasher{Memory: 8 * 1024, Time: 1, Threads: 1, KeyLen: 32, SaltLen: 16} // ringan untuk tes
	a, err := h.Hash("rahasia-panjang")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := h.Hash("rahasia-panjang")
	if a == b {
		t.Fatal("salt harus acak sehingga hash berbeda")
	}
	if !strings.HasPrefix(a, "$argon2id$v=19$m=8192,t=1,p=1$") {
		t.Fatalf("format PHC salah: %s", a)
	}
	if !h.Verify(a, "rahasia-panjang") {
		t.Fatal("password benar harus lolos")
	}
	if h.Verify(a, "salah") {
		t.Fatal("password salah harus ditolak")
	}
	// hash lama dengan parameter berbeda tetap terverifikasi oleh hasher berparameter baru
	if !NewArgon2idHasher().Verify(a, "rahasia-panjang") {
		t.Fatal("verifikasi harus memakai parameter dari hash tersimpan")
	}
	for _, bad := range []string{"", "plain", "$argon2id$v=19$m=1,t=1,p=1$xx", "$bcrypt$v=19$m=1,t=1,p=1$YQ$YQ", "$argon2id$v=18$m=8192,t=1,p=1$YQ$YQ", "$argon2id$v=19$m=8192,t=1,p=1$!!$YQ"} {
		if h.Verify(bad, "x") {
			t.Errorf("hash rusak %q harus ditolak", bad)
		}
	}
}
