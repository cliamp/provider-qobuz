package appdir

import (
	"os"
	"path/filepath"
)

func Dir() (string, error) {
	if d := os.Getenv("CLIAMP_CONFIG_DIR"); d != "" {
		return d, nil
	}
	h, err := os.UserHomeDir()
	return filepath.Join(h, ".config", "cliamp"), err
}
