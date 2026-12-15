package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("DATABASE_URL", "postgres://x")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Env != "development" || c.HTTPAddr != ":8080" || c.LogLevel != "info" || c.CookieSecure {
		t.Fatalf("default tidak sesuai: %+v", c)
	}
}

func TestLoadInvalid(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("APP_ENV", "prod")
	if _, err := Load(); err == nil {
		t.Fatal("APP_ENV tidak valid seharusnya error")
	}
	t.Setenv("APP_ENV", "production")
	t.Setenv("LOG_LEVEL", "verbose")
	if _, err := Load(); err == nil {
		t.Fatal("LOG_LEVEL tidak valid seharusnya error")
	}
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("DATABASE_URL kosong seharusnya error")
	}
}

func TestCookieSecureOutsideDevelopment(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("APP_ENV", "production")
	t.Setenv("LOG_LEVEL", "info")
	c, err := Load()
	if err != nil || !c.CookieSecure {
		t.Fatalf("production harus CookieSecure: %+v %v", c, err)
	}
}
