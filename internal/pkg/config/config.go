package config

import (
	"Unbewohnte/SkilLab/internal/domain"
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

// loadConfig reads and parses the YAML configuration file into a Config struct.
func LoadConfig(filename string) (*domain.Config, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}

	data, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config domain.Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}
	return &config, nil
}
