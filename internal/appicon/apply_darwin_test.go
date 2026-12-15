package appicon

import "testing"

func TestBundlePath(t *testing.T) {
	for exe, want := range map[string]string{
		"/Applications/Syntha.app/Contents/MacOS/Syntha": "/Applications/Syntha.app",
		"/tmp/Syntha":                               "",
		"/tmp/Syntha.app/Syntha":                    "",
		"/tmp/Contents/MacOS/Syntha":                "",
		"/tmp/Syntha.app/Contents/Resources/Syntha": "",
	} {
		if got := bundlePath(exe); got != want {
			t.Errorf("bundlePath(%q) = %q, want %q", exe, got, want)
		}
	}
}
