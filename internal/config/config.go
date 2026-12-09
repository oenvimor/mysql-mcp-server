package config

import (
	"bytes"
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
	Mode     Mode   `yaml:"-"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
}

type Config struct {
	Databases map[string]Database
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

	var fileConfig struct {
		Databases map[Mode]map[string]Database `yaml:"databases"`
	}
	decoder := yaml.NewDecoder(bytes.NewReader(contents))
	decoder.KnownFields(true)
	if err := decoder.Decode(&fileConfig); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", path, err)
	}

	cfg := Config{Databases: make(map[string]Database)}
	for mode, connections := range fileConfig.Databases {
		if mode != ReadOnly && mode != ReadWrite {
			return Config{}, fmt.Errorf("unknown database mode %q: use read_only or read_write", mode)
		}
		for name, db := range connections {
			if strings.TrimSpace(name) == "" {
				return Config{}, fmt.Errorf("connection name must not be empty")
			}
			if _, exists := cfg.Databases[name]; exists {
				return Config{}, fmt.Errorf("database connection %q is configured in both modes", name)
			}
			if db.Host == "" || db.Port <= 0 || db.User == "" || db.Password == "" {
				return Config{}, fmt.Errorf("database configuration %q is incomplete", name)
			}
			db.Mode = mode
			cfg.Databases[name] = db
		}
	}
	if len(cfg.Databases) == 0 {
		return Config{}, fmt.Errorf("configure at least one database connection")
	}
	return cfg, nil
}
