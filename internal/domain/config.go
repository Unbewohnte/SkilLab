package domain

import (
	"fmt"
	"time"
)

type Duration time.Duration

// UnmarshalYAML implements the yaml.Unmarshaler interface for the custom Duration type,
// allowing custom parsing of duration strings from YAML.
func (d *Duration) UnmarshalYAML(unmarshal func(interface{}) error) error {
	var s string
	if err := unmarshal(&s); err != nil {
		return err
	}
	parsedDuration, err := time.ParseDuration(s)
	if err != nil {
		return fmt.Errorf("failed to parse duration: %w", err)
	}
	*d = Duration(parsedDuration)
	return nil
}

type Config struct {
	Server      `yaml:"server" json:"server"`
	Database    `yaml:"database" json:"database"`
	Sandbox     `yaml:"sandbox" json:"sandbox"`
	Auth        `yaml:"auth" json:"auth"`
	Roles       `yaml:"roles" json:"roles"`
	Web         `yaml:"web" json:"web"`
	Locales     `yaml:"i18n" json:"i18n"`
	EmailConfig `yaml:"email" json:"email"`

	PublicURL string `yaml:"public_url" json:"public_url"`
}

type EmailConfig struct {
	SMTPHost                string   `yaml:"smtp_host" json:"smtp_host"`
	SMTPPort                int      `yaml:"smtp_port" json:"smtp_port"`
	SMTPUser                string   `yaml:"smtp_user" json:"smtp_user"`
	SMTPPassword            string   `yaml:"smtp_password" json:"smtp_password"`
	FromName                string   `yaml:"from_name" json:"from_name"`
	FromAddress             string   `yaml:"from_address" json:"from_address"`
	VerificationTokenExpiry Duration `yaml:"verification_token_expiry" json:"verification_token_expiry"`
}

type Web struct {
	Path string `yaml:"path" json:"path"`
}

type Locales struct {
	Path string `yaml:"path" json:"path"`
}

type Server struct {
	Port    int      `yaml:"port" json:"port"`
	Timeout Duration `yaml:"timeout" json:"timeout"`
	// AllowedOrigins enables CORS for the listed origins. The frontend is
	// served by this same binary, so it stays empty by default.
	AllowedOrigins []string `yaml:"allowed_origins" json:"allowed_origins"`
}

type Database struct {
	Host     string `yaml:"host" json:"host"`
	Port     int    `yaml:"port" json:"port"`
	User     string `yaml:"user" json:"user"`
	Password string `yaml:"password" json:"password"`
	Name     string `yaml:"name" json:"name"`
}

type Sandbox struct {
	MemoryLimit   string   `yaml:"memory_limit" json:"memory_limit"`
	Timeout       Duration `yaml:"timeout" json:"timeout"`
	MaxConcurrent int      `yaml:"max_concurrent" json:"max_concurrent"`
}

type Auth struct {
	AccessSecret  string   `yaml:"access_secret" json:"access_secret"`
	RefreshSecret string   `yaml:"refresh_secret" json:"refresh_secret"`
	AccessExpiry  Duration `yaml:"access_expiry" json:"access_expiry"`
	RefreshExpiry Duration `yaml:"refresh_expiry" json:"refresh_expiry"`
}

type Roles map[string]Role
