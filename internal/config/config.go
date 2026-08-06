package config

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	c "stackbridge/internal/constants"
	u "stackbridge/internal/utils"

	yml "gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
}

type ServerConfig struct {
	Host           string `yaml:"host"`
	Port           string `yaml:"port"`
	TimeoutSeconds int    `yaml:"timeout_seconds"`
}

type DatabaseConfig struct {
	Host              string `yaml:"host"`
	Port              int    `yaml:"port"`
	User              string `yaml:"user"`
	Password          string `yaml:"password"`
	Name              string `yaml:"name"`
	SSLMode           string `yaml:"ssl_mode"`
	MaxConns          int32  `yaml:"max_conns"`
	MinConns          int32  `yaml:"min_conns"`
	MaxConnsLifetime  int    `yaml:"max_conns_lifetime"`
	MaxConnsIdletime  int    `yaml:"max_conns_idletime"`
	HealthcheckPeriod int    `yaml:"healthcheck_period"`
	MigrationsDir     string `yaml:"migrations_dir"`
}

func (dc *DatabaseConfig) ConnectionUrl() string {
	url := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		dc.User, dc.Password, dc.Host, dc.Port, dc.Name, dc.SSLMode,
	)
	return url
}

func Get(ctx context.Context) (*Config, error) {
	r, err := u.FindProjectRoot(ctx)
	if err != nil {
		return nil, err
	}

	configPath := filepath.Join(r, c.ConfigFile)
	content, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err = yml.Unmarshal(content, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
