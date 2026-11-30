package config

import "testing"

func setRequired(t *testing.T) {
	t.Setenv("MONGODB_URI", "mongodb://x")
	t.Setenv("MONGODB_DB", "db")
	t.Setenv("CORS_ORIGIN", "http://localhost:3000")
}

func TestLoadMissingRequired(t *testing.T) {
	t.Setenv("MONGODB_URI", "")
	t.Setenv("MONGODB_DB", "")
	t.Setenv("CORS_ORIGIN", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error")
	}
}

func TestLoadDefaults(t *testing.T) {
	setRequired(t)
	t.Setenv("PORT", "")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != "8080" || c.DefaultPageSize != 10 || c.MaxBodyBytes != 1<<20 || c.LogLevel != "info" {
		t.Fatalf("bad defaults: %+v", c)
	}
}

func TestLoadInvalidNumber(t *testing.T) {
	setRequired(t)
	t.Setenv("DEFAULT_PAGE_SIZE", "abc")
	if _, err := Load(); err == nil {
		t.Fatal("expected error")
	}
}
