package config

import (
	"Unbewohnte/SkilLab/internal/domain"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// placeholder values shipped in config.example.yaml. They must never reach a
// running instance, so they are rejected during validation.
const placeholderValue = "CHANGE_ME"

// ParseMemoryLimit converts human friendly sandbox limits such as "512m",
// "1g" or "1048576" (bytes) into a megabyte count. An empty value yields 0.
func ParseMemoryLimit(value string) (int, error) {
	original := value
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return 0, nil
	}

	multiplier := 1.0
	switch {
	case strings.HasSuffix(value, "g"):
		multiplier = 1024
	case strings.HasSuffix(value, "m"):
		multiplier = 1
	case strings.HasSuffix(value, "k"):
		multiplier = 1.0 / 1024
	case strings.HasSuffix(value, "b"):
		multiplier = 1.0 / (1024 * 1024)
	}

	amount, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimRight(value, "gmkb")), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid sandbox.memory_limit %q: %w", original, err)
	}
	return int(amount * multiplier), nil
}

// LoadConfig reads and parses the YAML configuration file into a Config struct.
func LoadConfig(filename string) (*domain.Config, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config domain.Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if _, err := ParseMemoryLimit(config.Sandbox.MemoryLimit); err != nil {
		return nil, err
	}

	if err := validate(&config); err != nil {
		return nil, err
	}
	return &config, nil
}

// validate rejects configurations that would leave the instance insecure or
// non-functional.
func validate(c *domain.Config) error {
	var problems []string

	for field, value := range map[string]string{
		"database.password":   c.Database.Password,
		"auth.access_secret":  c.Auth.AccessSecret,
		"auth.refresh_secret": c.Auth.RefreshSecret,
	} {
		if strings.TrimSpace(value) == "" {
			problems = append(problems, fmt.Sprintf("%s is empty", field))
		}
	}

	if c.Auth.AccessSecret != "" && len(c.Auth.AccessSecret) < 32 {
		problems = append(problems, "auth.access_secret is too short (minimum 32 characters)")
	}
	if c.Auth.RefreshSecret != "" && len(c.Auth.RefreshSecret) < 32 {
		problems = append(problems, "auth.refresh_secret is too short (minimum 32 characters)")
	}
	if c.Auth.AccessSecret != "" && c.Auth.AccessSecret == c.Auth.RefreshSecret {
		problems = append(problems, "auth.access_secret and auth.refresh_secret must differ")
	}
	if c.Database.Password == placeholderValue || c.Auth.AccessSecret == placeholderValue {
		problems = append(problems, "config still contains "+placeholderValue+" placeholders")
	}

	if c.Server.Port == 0 {
		problems = append(problems, "server.port is not set")
	}
	if c.Database.Host == "" || c.Database.Name == "" {
		problems = append(problems, "database.host and database.name must be set")
	}

	if len(problems) > 0 {
		return fmt.Errorf("invalid configuration:\n  - %s", strings.Join(problems, "\n  - "))
	}
	return nil
}
