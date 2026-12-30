package main

import (
	"reflect"
	"testing"
)

func TestLoadConfig_UsesAddressDefaultAndParsesOrigins(t *testing.T) {
	values := map[string]string{
		"DATABASE_URL":         "postgres://local:dev-only@db:5432/haxball_kits?sslmode=disable",
		"CORS_ALLOWED_ORIGINS": "http://localhost:5173, chrome-extension://abc123, moz-extension://6f1b0c1e-4a3d-4fd8-9b2c-8d7e6f5a4b3c",
		"TRUSTED_PROXY_HOPS":   " 1 ",
	}

	got, err := loadConfig(func(key string) string { return values[key] })
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}
	if got.httpAddr != "127.0.0.1:3000" {
		t.Errorf("httpAddr = %q, want %q", got.httpAddr, "127.0.0.1:3000")
	}
	if !reflect.DeepEqual(got.corsAllowedOrigins, []string{
		"http://localhost:5173",
		"chrome-extension://abc123",
		"moz-extension://6f1b0c1e-4a3d-4fd8-9b2c-8d7e6f5a4b3c",
	}) {
		t.Errorf("corsAllowedOrigins = %#v", got.corsAllowedOrigins)
	}
	if got.trustedProxyHops != 1 {
		t.Errorf("trustedProxyHops = %d, want 1", got.trustedProxyHops)
	}
}

func TestLoadConfig_DefaultsTrustedProxyHopsToZero(t *testing.T) {
	values := map[string]string{
		"DATABASE_URL":         "postgres://local:dev-only@db:5432/haxball_kits?sslmode=disable",
		"CORS_ALLOWED_ORIGINS": "http://localhost:5173",
	}

	got, err := loadConfig(func(key string) string { return values[key] })
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}
	if got.trustedProxyHops != 0 {
		t.Errorf("trustedProxyHops = %d, want 0", got.trustedProxyHops)
	}
}

func TestParseTrustedProxyHops_RejectsInvalidValues(t *testing.T) {
	for _, raw := range []string{"-1", "11", "abc", "1.5"} {
		t.Run(raw, func(t *testing.T) {
			if _, err := parseTrustedProxyHops(raw); err == nil {
				t.Errorf("parseTrustedProxyHops(%q) error = nil", raw)
			}
		})
	}
}

func TestLoadConfig_RequiresDatabaseURL(t *testing.T) {
	_, err := loadConfig(func(string) string { return "" })
	if err == nil {
		t.Fatal("loadConfig() error = nil, want missing DATABASE_URL error")
	}
}

func TestLoadConfig_RejectsInvalidDatabaseURL(t *testing.T) {
	values := map[string]string{
		"DATABASE_URL":         "not-a-postgres-url",
		"CORS_ALLOWED_ORIGINS": "http://localhost:5173",
	}
	_, err := loadConfig(func(key string) string { return values[key] })
	if err == nil {
		t.Fatal("loadConfig() error = nil, want invalid DATABASE_URL error")
	}
}

func TestLoadConfig_RequiresValidAddress(t *testing.T) {
	values := map[string]string{
		"DATABASE_URL":         "postgres://local:dev-only@db:5432/haxball_kits?sslmode=disable",
		"HTTP_ADDR":            "localhost",
		"CORS_ALLOWED_ORIGINS": "http://localhost:5173",
	}
	_, err := loadConfig(func(key string) string { return values[key] })
	if err == nil {
		t.Fatal("loadConfig() error = nil, want invalid HTTP_ADDR error")
	}
}

func TestLoadConfig_RequiresExplicitCORSOrigins(t *testing.T) {
	values := map[string]string{
		"DATABASE_URL": "postgres://local:dev-only@db:5432/haxball_kits?sslmode=disable",
	}
	_, err := loadConfig(func(key string) string { return values[key] })
	if err == nil {
		t.Fatal("loadConfig() error = nil, want missing CORS_ALLOWED_ORIGINS error")
	}
}

func TestParseAllowedOrigins_RejectsWildcardAndPaths(t *testing.T) {
	for _, raw := range []string{"*", "https://*.example.com", "https://example.com:99999", "https://example.com/", "https://example.com/path", "file://example.com", "moz-extension://6f1b0c1e-4a3d-4fd8-9b2c-8d7e6f5a4b3c/"} {
		t.Run(raw, func(t *testing.T) {
			if _, err := parseAllowedOrigins(raw); err == nil {
				t.Errorf("parseAllowedOrigins(%q) error = nil", raw)
			}
		})
	}
}
