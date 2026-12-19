// Package config reads the API's settings from environment variables.
// For local development it also loads a .env file, so nobody has to export
// variables by hand. Real environment variables always win over the file.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Port        string
	DatabaseURL string
	KeySecret   string // encrypts the product keys; checkout.NewKeyCipher checks it
}

// Load reads the config. It looks for a .env file in the current directory
// first, then in the parent (the repo root when running from backend/).
func Load() (Config, error) {
	for _, path := range []string{".env", "../.env"} {
		found, err := LoadDotEnv(path)
		if err != nil {
			return Config{}, err
		}
		if found {
			break
		}
	}

	cfg := Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		KeySecret:   os.Getenv("KEY_ENCRYPTION_KEY"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is not set: copy .env.example to .env and fill it in")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// LoadDotEnv sets KEY=VALUE pairs from the file as environment variables,
// skipping blank lines, # comments and keys that are already set.
// It reports whether the file existed.
func LoadDotEnv(path string) (bool, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return true, fmt.Errorf("%s line %d: expected KEY=VALUE", path, lineNo)
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, alreadySet := os.LookupEnv(key); alreadySet {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return true, fmt.Errorf("set %s: %w", key, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return true, fmt.Errorf("read %s: %w", path, err)
	}
	return true, nil
}
