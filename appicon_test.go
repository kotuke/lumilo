package main

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/kotuke/lumilo/internal/settings"
)

// An icon an earlier version set is reset once and forgotten; a failed
// reset is kept for the next launch; Moonlight, which set no override, and
// no choice at all leave Finder alone.
func TestResetAppIcon(t *testing.T) {
	for _, tc := range []struct {
		stored    string
		err       error
		calls     int
		remaining string
	}{
		{stored: "", calls: 0, remaining: ""},
		{stored: "moonlight", calls: 0, remaining: ""},
		{stored: "lilac", calls: 1, remaining: ""},
		{stored: "phosphor", calls: 1, remaining: ""},
		{stored: "lilac", err: errors.ErrUnsupported, calls: 1, remaining: "lilac"},
	} {
		st := settings.Defaults("")
		st.AppIcon = tc.stored
		a := &app{st: st, path: filepath.Join(t.TempDir(), "settings.json")}
		calls := 0
		a.resetAppIcon(func() error { calls++; return tc.err })
		a.saves.Wait()
		if calls != tc.calls {
			t.Errorf("%q: reset %d times, want %d", tc.stored, calls, tc.calls)
		}
		got, err := settings.Load(a.path, settings.Defaults(""))
		if tc.remaining == "" && err == nil && got.AppIcon != "" {
			t.Errorf("%q: stored %q after the reset", tc.stored, got.AppIcon)
		}
		if a.st.AppIcon != tc.remaining {
			t.Errorf("%q: kept %q, want %q", tc.stored, a.st.AppIcon, tc.remaining)
		}
	}
}
