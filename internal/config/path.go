package config

import (
	"os"
	"path/filepath"
)

func BaseDir() string {
	home, _ := os.UserHomeDir()

	return filepath.Join(home, ".config", "mgit")
}
