package main

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/kotuke/lumilo/internal/appicon"
	"github.com/kotuke/lumilo/internal/settings"
)

func TestAppIconPreference(t *testing.T) {
	a := &app{st: settings.Defaults(""), path: filepath.Join(t.TempDir(), "settings.json")}
	if got := a.prefs().AppIcon; got != appicon.Moonlight {
		t.Fatal(got)
	}
	calls := 0
	apply := func(name string, dark bool) error {
		calls++
		if name != appicon.Lilac || !dark {
			t.Fatalf("unexpected icon %q, dark %v", name, dark)
		}
		return nil
	}
	a.selectAppIcon(appicon.Lilac, true, apply)
	a.selectAppIcon(appicon.Lilac, true, apply)
	if calls != 1 {
		t.Fatalf("applied %d times", calls)
	}
	a.persist()
	st, err := settings.Load(a.path, settings.Defaults(""))
	if err != nil || st.AppIcon != appicon.Lilac {
		t.Fatalf("reloaded %q: %v", st.AppIcon, err)
	}
	a.selectAppIcon(appicon.Phosphor, true, func(string, bool) error { return errors.ErrUnsupported })
	if pr := a.prefs(); !pr.AppIconFailed || pr.AppIcon != appicon.Lilac {
		t.Fatal("failed selection replaced the active icon or did not report an error")
	}
	a.selectAppIcon(appicon.Moonlight, true, func(string, bool) error { return nil })
	if pr := a.prefs(); pr.AppIconFailed || pr.AppIcon != appicon.Moonlight {
		t.Fatal("default icon was not restored")
	}
}
