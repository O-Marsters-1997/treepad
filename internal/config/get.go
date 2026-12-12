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
	globalPath, err := GlobalConfigPath()
	if err != nil {
		return "", err
	}
	for _, path := range []string{filepath.Join(repoRoot, configFileName), globalPath} {
		cfg, found, err := loadFile(path)
		if err != nil {
			return "", err
		}
		if found && cfg.Guard.ProtectMain != nil {
			return strconv.FormatBool(*cfg.Guard.ProtectMain), nil
		}
	}
	return strconv.FormatBool(*defaults().Guard.ProtectMain), nil
}
