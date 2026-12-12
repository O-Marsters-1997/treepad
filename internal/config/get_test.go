package config

import (
	"errors"
	"strings"
	"testing"
)

func TestGet(t *testing.T) {
	t.Run("guard.protect_main resolution", func(t *testing.T) {
		tests := []struct {
			name   string
			local  string
			global string
			want   string
		}{
			{"no config is false", "", "", "false"},
			{"global true inherited with no local file", "", "[guard]\nprotect_main = true\n", "true"},
			{"local false overrides global true", "[guard]\nprotect_main = false\n", "[guard]\nprotect_main = true\n", "false"},
			{"local without guard inherits global", "[diff]\nbase = \"origin/dev\"\n", "[guard]\nprotect_main = true\n", "true"},
			{"local true", "[guard]\nprotect_main = true\n", "", "true"},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				globalDir := t.TempDir()
				t.Setenv("TREEPAD_CONFIG", globalDir+"/config.toml")
				if tt.global != "" {
					writeFile(t, globalDir+"/config.toml", tt.global)
				}
				dir := t.TempDir()
				if tt.local != "" {
					writeFile(t, dir+"/"+configFileName, tt.local)
				}

				got, err := Get(dir, "guard.protect_main")
				if err != nil {
					t.Fatalf("Get() error: %v", err)
				}
				if got != tt.want {
					t.Errorf("Get(guard.protect_main) = %q, want %q", got, tt.want)
				}
			})
		}
	})

	t.Run("unknown key", func(t *testing.T) {
		t.Setenv("TREEPAD_CONFIG", t.TempDir()+"/config.toml")
		_, err := Get(t.TempDir(), "guard.nope")
		if !errors.Is(err, ErrUnknownKey) {
			t.Errorf("Get(guard.nope) error = %v, want ErrUnknownKey", err)
		}
	})
}

func TestShow_guard(t *testing.T) {
	t.Setenv("TREEPAD_CONFIG", t.TempDir()+"/config.toml")
	out, err := Show(t.TempDir())
	if err != nil {
		t.Fatalf("Show() error: %v", err)
	}
	if !strings.Contains(out, "[guard]\n  protect_main = false") {
		t.Errorf("Show() missing resolved [guard]:\n%s", out)
	}
}
