package utils

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestRequestID(t *testing.T) {
	re := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	seen := map[string]bool{}
	for i := 0; i < 500; i++ {
		id := NewRequestID()
		if !re.MatchString(id) || seen[id] {
			t.Fatalf("id salah atau duplikat: %s", id)
		}
		seen[id] = true
	}
	for _, s := range []string{"abc", "A-1_b", NewRequestID()} {
		if !ValidRequestID(s) {
			t.Errorf("%q seharusnya valid", s)
		}
	}
	for _, s := range []string{"", "a b", "a\nb", "x/y", strings.Repeat("a", 65)} {
		if ValidRequestID(s) {
			t.Errorf("%q seharusnya tidak valid", s)
		}
	}
}

func TestAppError(t *testing.T) {
	e := ErrValidation("data tidak valid", FieldError{"email", "wajib"})
	if e.Status != http.StatusUnprocessableEntity || e.Code != CodeValidationFailed || len(e.Fields) != 1 {
		t.Fatalf("%+v", e)
	}
	wrapped := fmt.Errorf("bungkus: %w", e)
	got, ok := AsAppError(wrapped)
	if !ok || got != e {
		t.Fatal("AsAppError harus menemukan error terbungkus")
	}
	if _, ok := AsAppError(errors.New("biasa")); ok {
		t.Fatal("error biasa bukan AppError")
	}
}

func TestDomainCodesMatchOpenAPI(t *testing.T) {
	b, err := os.ReadFile("../api/openapi.yaml")
	if err != nil {
		t.Skip("openapi.yaml tidak ditemukan")
	}
	m := regexp.MustCompile(`Kode error domain: ([A-Z_,\s]+)\.`).FindSubmatch(b)
	if m == nil {
		t.Fatal("daftar kode domain tidak ditemukan di openapi.yaml")
	}
	spec := map[string]bool{}
	for _, c := range strings.Split(string(m[1]), ",") {
		spec[strings.Join(strings.Fields(c), "")] = true
	}
	if len(spec) != 26 || len(DomainCodes) != 26 {
		t.Fatalf("jumlah: spec=%d kode=%d, harus 26", len(spec), len(DomainCodes))
	}
	for _, c := range DomainCodes {
		if !spec[c] {
			t.Errorf("%s tidak ada di OpenAPI", c)
		}
	}
}
