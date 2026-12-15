// Package appdata keeps existing installations on their original data paths.
package appdata

import (
	"os"
	"path/filepath"
)

// LegacyName also identifies the single-instance lock shared with Lumilo.
func LegacyName(name string) string {
	switch name {
	case "Syntha":
		return "Lumilo"
	case "Syntha Dev":
		return "Lumilo Dev"
	}
	return name
}

// Dir prefers an existing profile so upgrades and rollbacks share state.
func Dir(root, name string) string {
	old := filepath.Join(root, LegacyName(name))
	if info, err := os.Stat(old); err == nil && info.IsDir() {
		return old
	}
	return filepath.Join(root, name)
}
