package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("LOG_LEVEL", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Env != "development" || c.HTTPAddr != ":8080" || c.LogLevel != "info" {
		t.Fatalf("default tidak sesuai: %+v", c)
	}
}

func TestLoadInvalid(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	if _, err := Load(); err == nil {
		t.Fatal("APP_ENV tidak valid seharusnya error")
	}
	t.Setenv("APP_ENV", "production")
	t.Setenv("LOG_LEVEL", "verbose")
	if _, err := Load(); err == nil {
		t.Fatal("LOG_LEVEL tidak valid seharusnya error")
	}
}
