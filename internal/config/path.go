package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const databaseEnv = "KAIZEN_DB"

// DatabasePath returns the explicit override or the user-global data path.
func DatabasePath() (string, error) {
	if path := strings.TrimSpace(os.Getenv(databaseEnv)); path != "" {
		return filepath.Abs(path)
	}

	if dataHome := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); dataHome != "" {
		return filepath.Join(dataHome, "kaizen", "kaizen.db"), nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}

	return filepath.Join(home, ".local", "share", "kaizen", "kaizen.db"), nil
}
