//go:build !darwin

package appicon

// Reset does nothing: only macOS kept a custom icon.
func Reset() error { return nil }
