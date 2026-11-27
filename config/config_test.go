package config

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNormalizeDockerSQLiteDSNUsesMountedDataDir(t *testing.T) {
	previous := Cfg
	t.Cleanup(func() { Cfg = previous })
	root := t.TempDir()
	appDataDir := filepath.Join(root, "data")
	if err := os.MkdirAll(appDataDir, 0755); err != nil {
		t.Fatal(err)
	}
	Cfg = Config{StorageDriver: "sqlite", DatabaseDSN: "data/infinite-canvas.db?_pragma=busy_timeout(5000)"}

	normalizeDockerSQLiteDSN(appDataDir)

	want := filepath.Join(root, "data", "infinite-canvas.db") + "?_pragma=busy_timeout(5000)"
	if Cfg.DatabaseDSN != want {
		t.Fatalf("DatabaseDSN = %q, want %q", Cfg.DatabaseDSN, want)
	}
}

func TestNormalizeDockerSQLiteDSNLeavesLocalPathWithoutMountedDataDir(t *testing.T) {
	previous := Cfg
	t.Cleanup(func() { Cfg = previous })
	Cfg = Config{StorageDriver: "sqlite", DatabaseDSN: "data/infinite-canvas.db"}

	normalizeDockerSQLiteDSN(filepath.Join(t.TempDir(), "missing-data"))

	if Cfg.DatabaseDSN != "data/infinite-canvas.db" {
		t.Fatalf("DatabaseDSN = %q, want relative local path", Cfg.DatabaseDSN)
	}
}

func TestValidateAcceptsValidSub2APIConfig(t *testing.T) {
	rawKey := []byte("0123456789abcdef0123456789abcdef")
	cfg := Config{
		BasePath:              "/studio/",
		Sub2APIBaseURL:        "https://sub2api.example.com/",
		Sub2APIGatewayBaseURL: "http://sub2api:8080/",
		Sub2APICredentialKey:  base64.RawURLEncoding.EncodeToString(rawKey),
	}
	if err := Validate(&cfg); err != nil {
		t.Fatalf("Validate returned unexpected error: %v", err)
	}
	if cfg.BasePath != "/studio" {
		t.Fatalf("BasePath = %q, want /studio", cfg.BasePath)
	}
	if cfg.Sub2APIBaseURL != "https://sub2api.example.com" {
		t.Fatalf("Sub2APIBaseURL = %q", cfg.Sub2APIBaseURL)
	}
	if cfg.Sub2APIGatewayBaseURL != "http://sub2api:8080" {
		t.Fatalf("Sub2APIGatewayBaseURL = %q", cfg.Sub2APIGatewayBaseURL)
	}
	if string(cfg.CredentialKeyBytes) != string(rawKey) {
		t.Fatalf("CredentialKeyBytes mismatch")
	}
}

func TestValidateRejectsMissingOrInvalidSub2APIConfig(t *testing.T) {
	validKey := strings.Repeat("a1", 32)
	cases := []struct {
		name string
		cfg  Config
	}{
		{
			name: "root basePath",
			cfg:  Config{BasePath: "/", Sub2APIBaseURL: "https://sub2api.example.com", Sub2APIGatewayBaseURL: "https://sub2api.example.com", Sub2APICredentialKey: validKey},
		},
		{
			name: "reserved basePath",
			cfg:  Config{BasePath: "/admin", Sub2APIBaseURL: "https://sub2api.example.com", Sub2APIGatewayBaseURL: "https://sub2api.example.com", Sub2APICredentialKey: validKey},
		},
		{
			name: "missing sub2api base URL",
			cfg:  Config{BasePath: "/studio", Sub2APIGatewayBaseURL: "https://sub2api.example.com", Sub2APICredentialKey: validKey},
		},
		{
			name: "query in gateway URL",
			cfg:  Config{BasePath: "/studio", Sub2APIBaseURL: "https://sub2api.example.com", Sub2APIGatewayBaseURL: "https://sub2api.example.com?token=1", Sub2APICredentialKey: validKey},
		},
		{
			name: "short credential key",
			cfg:  Config{BasePath: "/studio", Sub2APIBaseURL: "https://sub2api.example.com", Sub2APIGatewayBaseURL: "https://sub2api.example.com", Sub2APICredentialKey: "short"},
		},
		{
			name: "all zero credential key",
			cfg:  Config{BasePath: "/studio", Sub2APIBaseURL: "https://sub2api.example.com", Sub2APIGatewayBaseURL: "https://sub2api.example.com", Sub2APICredentialKey: strings.Repeat("00", 32)},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := tc.cfg
			if err := Validate(&cfg); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
