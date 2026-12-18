package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "# comment\n\nCFG_TEST_PLAIN=hello\nCFG_TEST_QUOTED=\"with spaces\"\nCFG_TEST_URL=postgres://u:p@host/db?sslmode=disable\nCFG_TEST_PRESET=from-file\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CFG_TEST_PRESET", "from-env") // a real env var must win over the file
	for _, k := range []string{"CFG_TEST_PLAIN", "CFG_TEST_QUOTED", "CFG_TEST_URL"} {
		t.Setenv(k, "") // registers cleanup...
		os.Unsetenv(k)  // ...then makes the key truly unset
	}

	found, err := loadDotEnv(path)
	if err != nil || !found {
		t.Fatalf("loadDotEnv() = %v, %v; want true, nil", found, err)
	}

	tests := []struct{ key, want string }{
		{"CFG_TEST_PLAIN", "hello"},
		{"CFG_TEST_QUOTED", "with spaces"},
		{"CFG_TEST_URL", "postgres://u:p@host/db?sslmode=disable"}, // '=' inside the value is kept
		{"CFG_TEST_PRESET", "from-env"},
	}
	for _, tt := range tests {
		if got := os.Getenv(tt.key); got != tt.want {
			t.Errorf("%s = %q, want %q", tt.key, got, tt.want)
		}
	}
}

func TestLoadDotEnvMissingFile(t *testing.T) {
	found, err := loadDotEnv(filepath.Join(t.TempDir(), "nope.env"))
	if found || err != nil {
		t.Fatalf("loadDotEnv(missing) = %v, %v; want false, nil", found, err)
	}
}

func TestLoadDotEnvBadLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	os.WriteFile(path, []byte("NOT_A_PAIR\n"), 0o600)
	if _, err := loadDotEnv(path); err == nil {
		t.Fatal("want an error for a line without '='")
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Chdir(t.TempDir()) // no .env here or in the parent temp dir
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("want an error when DATABASE_URL is empty")
	}
}

func TestLoadDefaultsPort(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", "postgres://localhost/x")
	t.Setenv("PORT", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want 8080", cfg.Port)
	}
}
