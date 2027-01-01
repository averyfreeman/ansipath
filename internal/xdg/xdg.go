// Package xdg resolves XDG Base Directory paths for ansipath.
package xdg

import (
	"fmt"
	"os"
	"path/filepath"
)

// HomeDir returns the cleaned user home directory from HOME or the OS account database.
func HomeDir() (string, error) {
	if home := os.Getenv("HOME"); home != "" {
		return filepath.Clean(home), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Clean(home), nil
}

// DataDirFor returns the ansipath data directory for an explicit home and XDG_DATA_HOME value.
func DataDirFor(home, dataHome string) string {
	base := dataHome
	if base == "" {
		base = filepath.Join(filepath.Clean(home), ".local", "share")
	}
	return filepath.Join(filepath.Clean(base), "ansipath")
}

// DataDir returns the current user's ansipath data directory.
func DataDir() (string, error) {
	home, err := HomeDir()
	if err != nil {
		return "", err
	}
	return DataDirFor(home, os.Getenv("XDG_DATA_HOME")), nil
}

// StateDir returns the current user's ansipath state directory.
func StateDir() (string, error) {
	home, err := HomeDir()
	if err != nil {
		return "", err
	}
	base := os.Getenv("XDG_STATE_HOME")
	if base == "" {
		base = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(filepath.Clean(base), "ansipath"), nil
}

// ConfigDir returns the current user's ansipath config directory.
func ConfigDir() (string, error) {
	home, err := HomeDir()
	if err != nil {
		return "", err
	}
	base := os.Getenv("XDG_CONFIG_HOME")
	if base == "" {
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(filepath.Clean(base), "ansipath"), nil
}
