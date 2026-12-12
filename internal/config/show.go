package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Show returns a human-readable summary of the resolved config and which
// source contributed (local .treepad.toml, global config, or built-in defaults).
func Show(repoRoot string) (string, error) {
	globalPath, err := GlobalConfigPath()
	if err != nil {
		return "", err
	}

	localPath := filepath.Join(repoRoot, configFileName)
	localCfg, localFound, err := loadFile(localPath)
	if err != nil {
		return "", err
	}

	globalCfg, globalFound, err := loadFile(globalPath)
	if err != nil {
		return "", err
	}

	var source string
	var cfg Config
	switch {
	case localFound:
		cfg = localCfg
		source = fmt.Sprintf("local:  %s", localPath)
	case globalFound:
		cfg = globalCfg
		source = fmt.Sprintf("global: %s", globalPath)
	default:
		cfg = defaults()
		source = "built-in defaults"
	}

	protect, err := resolveProtectMain(repoRoot)
	if err != nil {
		return "", err
	}
	cfg.Guard.ProtectMain = &protect

	var sb strings.Builder
	sb.WriteString("Sources:\n  ")
	sb.WriteString(source)
	sb.WriteString("\n\nConfig:\n")
	if err := toml.NewEncoder(&sb).Encode(cfg); err != nil {
		return "", fmt.Errorf("encode config: %w", err)
	}

	return sb.String(), nil
}

// loadFile reads and parses a single .treepad.toml file.
// Returns (cfg, true, nil) if found with at least one non-default section set.
// Returns (zero, false, nil) if missing or every section is unset.
// Returns (zero, false, err) if the file exists but cannot be read or parsed.
func loadFile(path string) (Config, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, false, nil
	}
	if err != nil {
		return Config{}, false, fmt.Errorf("reading %s: %w", path, err)
	}
	var cfg Config
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return Config{}, false, fmt.Errorf("parsing %s: %w", path, err)
	}
	if isZero(cfg) {
		return Config{}, false, nil
	}
	return cfg, true, nil
}

// isZero reports whether every section of cfg is unset — the same signal
// Load uses per-section to decide whether the file contributed anything.
func isZero(cfg Config) bool {
	return len(cfg.Sync.Include) == 0 &&
		len(cfg.Sync.Link) == 0 &&
		cfg.Artifact.IsZero() &&
		cfg.Open.IsZero() &&
		cfg.Hooks.IsZero() &&
		cfg.Exec.IsZero() &&
		cfg.FromSpec.IsZero() &&
		cfg.Diff.IsZero() &&
		cfg.Guard.IsZero()
}
