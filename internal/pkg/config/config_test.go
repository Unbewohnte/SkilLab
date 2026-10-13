package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"Unbewohnte/SkilLab/internal/pkg/config"
)

const validConfig = `
server:
  port: 8000
database:
  host: "localhost"
  port: 5432
  user: "skillab"
  password: "a-real-password"
  name: "skillab"
auth:
  access_secret: "0123456789abcdef0123456789abcdef-access"
  refresh_secret: "0123456789abcdef0123456789abcdef-refresh"
`

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}
	return path
}

func TestLoadConfigAcceptsValidConfig(t *testing.T) {
	cfg, err := config.LoadConfig(writeConfig(t, validConfig))
	if err != nil {
		t.Fatalf("expected valid config to load, got: %v", err)
	}
	if cfg.Database.Password != "a-real-password" {
		t.Errorf("unexpected database password: %q", cfg.Database.Password)
	}
}

// The shipped example config must never load successfully, otherwise a
// deployment could run with placeholder JWT secrets.
func TestLoadConfigRejectsExamplePlaceholders(t *testing.T) {
	example, err := os.ReadFile(filepath.Join("..", "..", "..", "configs", "config.example.yaml"))
	if err != nil {
		t.Fatalf("failed to read example config: %v", err)
	}
	if _, err := config.LoadConfig(writeConfig(t, string(example))); err == nil {
		t.Fatal("expected config.example.yaml to be rejected")
	} else if !strings.Contains(err.Error(), "CHANGE_ME") {
		t.Errorf("expected rejection to mention CHANGE_ME, got: %v", err)
	}
}

func TestLoadConfigRejectsWeakSecrets(t *testing.T) {
	cases := map[string]struct {
		secret string
		reason string
	}{
		"short access secret": {
			secret: "  access_secret: \"tooshort\"\n",
			reason: "access_secret is too short",
		},
		"identical secrets": {
			secret: "  access_secret: \"0123456789abcdef0123456789abcdef-same\"\n  refresh_secret: \"0123456789abcdef0123456789abcdef-same\"\n",
			reason: "must differ",
		},
		"empty database password": {
			secret: "  password: \"\"\n",
			reason: "database.password is empty",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			body := strings.Replace(validConfig, "  password: \"a-real-password\"", tc.secret, 1)
			if strings.Contains(tc.secret, "access_secret") {
				body = strings.Replace(
					validConfig,
					"  access_secret: \"0123456789abcdef0123456789abcdef-access\"\n  refresh_secret: \"0123456789abcdef0123456789abcdef-refresh\"\n",
					tc.secret, 1)
			}

			if _, err := config.LoadConfig(writeConfig(t, body)); err == nil {
				t.Fatal("expected config to be rejected")
			} else if !strings.Contains(err.Error(), tc.reason) {
				t.Errorf("expected error to mention %q, got: %v", tc.reason, err)
			}
		})
	}
}

func TestLoadConfigReportsMissingFile(t *testing.T) {
	if _, err := config.LoadConfig(filepath.Join(t.TempDir(), "absent.yaml")); err == nil {
		t.Fatal("expected an error for a missing config file")
	}
}

func TestParseMemoryLimit(t *testing.T) {
	cases := map[string]struct {
		in      string
		want    int
		wantErr bool
	}{
		"empty":      {"", 0, false},
		"megabytes":  {"512m", 512, false},
		"gigabytes":  {"1g", 1024, false},
		"uppercase":  {"512M", 512, false},
		"padded":     {"  256m  ", 256, false},
		"bare m":     {"1024", 1024, false},
		"fractional": {"1.5g", 1536, false},
		"invalid":    {"lots", 0, true},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := config.ParseMemoryLimit(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error for %q", tc.in)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("ParseMemoryLimit(%q) = %d, want %d", tc.in, got, tc.want)
			}
		})
	}
}
