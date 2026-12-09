package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConnectionModes(t *testing.T) {
	const fields = ":\n    host: db.example.com\n    port: 3306\n    user: reader\n    password: example\n"
	for _, tc := range []struct {
		name    string
		groups  string
		want    map[string]Mode
		wantErr string
	}{
		{"named connections", "  dev" + fields + "    mode: read_write\n" +
			"  prod" + fields + "    mode: read_only\n" +
			"  analytics" + fields + "    mode: read_only\n",
			map[string]Mode{"dev": ReadWrite, "prod": ReadOnly, "analytics": ReadOnly}, ""},
		{"explicit mode takes precedence", "  read_write" + fields + "    mode: read_only\n",
			map[string]Mode{"read_write": ReadOnly}, ""},
		{"invalid explicit mode", "  dev" + fields + "    mode: write\n", nil, "unknown database mode"},
		{"both legacy modes", "  read_only" + fields + "  read_write" + fields,
			map[string]Mode{"read_only": ReadOnly, "read_write": ReadWrite}, ""},
		{"one mode", "  read_write" + fields, map[string]Mode{"read_write": ReadWrite}, ""},
		{"missing mode for named connection", "  readwrite" + fields, nil, "unknown database mode"},
		{"incomplete connection", "  read_only: {}\n", nil, "is incomplete"},
		{"no connections", "  {}\n", nil, "configure at least one"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			t.Setenv("MYSQL_MCP_CONFIG", path)
			if err := os.WriteFile(path, []byte("databases:\n"+tc.groups), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := Load()
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("Load() error = %v, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Databases) != len(tc.want) {
				t.Fatalf("loaded %d connections, want %d", len(cfg.Databases), len(tc.want))
			}
			for name, mode := range tc.want {
				if got := cfg.Databases[name].Mode; got != mode {
					t.Errorf("%s mode = %q, want %q", name, got, mode)
				}
			}
		})
	}
}
