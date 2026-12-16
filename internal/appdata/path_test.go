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

func TestPrepareMovesWholeProfile(t *testing.T) {
	for _, suffix := range []string{"", " Dev"} {
		for _, empty := range []bool{false, true} {
			root := t.TempDir()
			name := "Syntha" + suffix
			old, current := filepath.Join(root, "Lumilo"+suffix), filepath.Join(root, name)
			if got, err := Prepare(root, name); err != nil || got != current {
				t.Fatalf("fresh: %s %v", got, err)
			}
			if empty {
				mustMkdir(t, current)
			}
			mustMkdir(t, filepath.Join(old, "agents", "codex"))
			files := map[string]string{"settings.json": `{"port":8123,"language":"ru","manual_updates":true}`, "downloads.json": `{"jobs":[{"id":"q"}]}`, "resume.json": `{"engine":"splash","serve":true}`, "agents/codex/config.toml": "model = 'test'", ".unknown": "keep"}
			for path, body := range files {
				mustWrite(t, filepath.Join(old, path), body)
			}
			before, err := os.Stat(old)
			if err != nil {
				t.Fatal(err)
			}
			for range 2 {
				got, err := Prepare(root, name)
				if err != nil || got != current || Dir(root, name) != current {
					t.Fatalf("prepare: %s %v", got, err)
				}
				after, err := os.Stat(got)
				if err != nil || !os.SameFile(before, after) {
					t.Fatal("original directory not preserved", err)
				}
				if _, err := os.Lstat(old); !os.IsNotExist(err) {
					t.Fatal("old path remains", err)
				}
				for path, body := range files {
					assertContents(t, filepath.Join(current, path), body)
				}
			}
		}
	}
}

func TestPrepareConflictAndRetry(t *testing.T) {
	root := t.TempDir()
	old, current := filepath.Join(root, "Lumilo"), filepath.Join(root, "Syntha")
	mustMkdir(t, old)
	mustMkdir(t, current)
	mustWrite(t, filepath.Join(old, "settings.json"), "original")
	mustWrite(t, filepath.Join(current, "settings.json"), "other")
	if got, err := Prepare(root, "Syntha"); err == nil || got != old || Dir(root, "Syntha") != old {
		t.Fatalf("conflict: %s %v", got, err)
	}
	assertContents(t, filepath.Join(old, "settings.json"), "original")
	assertContents(t, filepath.Join(current, "settings.json"), "other")
	if err := os.Rename(current, current+".saved"); err != nil {
		t.Fatal(err)
	}
	if got, err := Prepare(root, "Syntha"); err != nil || got != current {
		t.Fatalf("retry: %s %v", got, err)
	}
	assertContents(t, filepath.Join(current, "settings.json"), "original")
}

func TestPrepareLeavesLinksAlone(t *testing.T) {
	for _, linked := range []string{"Lumilo", "Syntha"} {
		root := t.TempDir()
		old := filepath.Join(root, "Lumilo")
		if linked == "Syntha" {
			mustMkdir(t, old)
		}
		target := t.TempDir()
		link := filepath.Join(root, linked)
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		mustWrite(t, filepath.Join(old, "settings.json"), "keep")
		got, _ := Prepare(root, "Syntha")
		if got != old {
			t.Fatal(got)
		}
		if path, err := os.Readlink(link); err != nil || path != target {
			t.Fatal("link changed", err)
		}
		assertContents(t, filepath.Join(old, "settings.json"), "keep")
	}
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
}
func mustWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}
func assertContents(t *testing.T, path, body string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != body {
		t.Fatalf("changed %s: %v", path, err)
	}
}
