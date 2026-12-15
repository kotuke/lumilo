package appdata

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProfilePaths(t *testing.T) {
	root := t.TempDir()
	for _, suffix := range []string{"", " Dev"} {
		name := "Syntha" + suffix
		if got := Dir(root, name); got != filepath.Join(root, name) {
			t.Fatalf("fresh profile: %s", got)
		}
		old := filepath.Join(root, "Lumilo"+suffix)
		if err := os.Mkdir(old, 0o700); err != nil {
			t.Fatal(err)
		}
		if got := Dir(root, name); got != old {
			t.Fatalf("existing profile: %s", got)
		}
	}
}
