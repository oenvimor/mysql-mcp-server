package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Mode string

const (
	ReadOnly  Mode = "read_only"
	ReadWrite Mode = "read_write"
)

type Database struct {
	Mode     Mode   `yaml:"mode"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
}

type Config struct {
	Databases map[string]Database `yaml:"databases"`
}

func Load() (Config, error) {
	path := os.Getenv("MYSQL_MCP_CONFIG")
	if path == "" {
		path = os.Getenv("TALKIN_MCP_CONFIG")
	}
	if path == "" {
		path = filepath.Join("internal", "config", "config.yaml")
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(contents, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", path, err)
	}
	if len(cfg.Databases) == 0 {
		return Config{}, fmt.Errorf("configure at least one database connection")
	}
	for name, db := range cfg.Databases {
		if strings.TrimSpace(name) == "" {
			return Config{}, fmt.Errorf("connection name must not be empty")
		}
		if db.Mode != ReadOnly && db.Mode != ReadWrite {
			return Config{}, fmt.Errorf("database configuration %q must specify mode read_only or read_write", name)
		}
		if db.Host == "" || db.Port <= 0 || db.User == "" || db.Password == "" {
			return Config{}, fmt.Errorf("database configuration %q is incomplete", name)
		}
	}
	return cfg, nil
}
