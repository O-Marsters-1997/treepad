package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
)

var ErrUnknownKey = errors.New("unknown config key")

func Get(repoRoot, key string) (string, error) {
	if key != "guard.protect_main" {
		return "", fmt.Errorf("%w %q", ErrUnknownKey, key)
	}
	protect, err := resolveProtectMain(repoRoot)
	if err != nil {
		return "", err
	}
	return strconv.FormatBool(protect), nil
}

func resolveProtectMain(repoRoot string) (bool, error) {
	globalPath, err := GlobalConfigPath()
	if err != nil {
		return false, err
	}
	for _, path := range []string{filepath.Join(repoRoot, configFileName), globalPath} {
		cfg, found, err := loadFile(path)
		if err != nil {
			return false, err
		}
		if found && cfg.Guard.ProtectMain != nil {
			return *cfg.Guard.ProtectMain, nil
		}
	}
	return *defaults().Guard.ProtectMain, nil
}
