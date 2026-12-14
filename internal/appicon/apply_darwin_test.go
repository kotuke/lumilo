package appicon

import "testing"

func TestBundlePath(t *testing.T) {
	for exe, want := range map[string]string{
		"/Applications/Lumilo.app/Contents/MacOS/Lumilo": "/Applications/Lumilo.app",
		"/tmp/Lumilo":                               "",
		"/tmp/Lumilo.app/Lumilo":                    "",
		"/tmp/Contents/MacOS/Lumilo":                "",
		"/tmp/Lumilo.app/Contents/Resources/Lumilo": "",
	} {
		if got := bundlePath(exe); got != want {
			t.Errorf("bundlePath(%q) = %q, want %q", exe, got, want)
		}
	}
}
