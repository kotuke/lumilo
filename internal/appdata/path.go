// Package appdata locates and upgrades Syntha profiles.
package appdata

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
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

// Dir is also used by agent launchers. Only startup may move a profile.
// Keep the pre-migration choice if two profiles coexist.
func Dir(root, name string) string {
	old := filepath.Join(root, LegacyName(name))
	if info, err := os.Stat(old); err == nil && info.IsDir() {
		return old
	}
	return filepath.Join(root, name)
}

// Prepare runs under the single-instance lock, before any profile files
// are opened. One rename keeps settings, resume state and agent data together.
// If a move fails the caller can still use the returned legacy path.
func Prepare(root, name string) (string, error) {
	current := filepath.Join(root, name)
	old := filepath.Join(root, LegacyName(name))
	if old == current {
		return current, nil
	}
	info, err := os.Lstat(old)
	if errors.Is(err, os.ErrNotExist) {
		return current, nil
	}
	if err != nil {
		return old, err
	}
	if !info.IsDir() {
		// Do not relocate symlinks, including profiles on external volumes.
		return Dir(root, name), nil
	}
	// Unlike os.Rename, Darwin rename(2) can replace an empty directory.
	// The kernel rejects nonempty directories, files and destination links
	// atomically, so no check-then-remove window can lose profile data.
	if err := syscall.Rename(old, current); err != nil {
		return old, &os.LinkError{Op: "rename", Old: old, New: current, Err: err}
	}
	return current, nil
}
