package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConnectionModes(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode string
		want Mode
	}{
		{"read only", "    mode: read_only\n", ReadOnly},
		{"read write", "    mode: read_write\n", ReadWrite},
		{"missing mode", "", ""},
		{"invalid mode", "    mode: readwrite\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.yaml")
			t.Setenv("MYSQL_MCP_CONFIG", path)
			data := "databases:\n  analytics:\n" + tc.mode +
				"    host: db.example.com\n    port: 3306\n    user: reader\n    password: example\n"
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, err := Load()
			if tc.want == "" {
				if err == nil {
					t.Fatal("expected invalid mode to fail")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := cfg.Databases["analytics"].Mode; got != tc.want {
				t.Errorf("mode = %q, want %q", got, tc.want)
			}
		})
	}
}
