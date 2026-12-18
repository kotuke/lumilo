package splash

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kotuke/syntha/internal/engine"
)

func TestCachedLoRA(t *testing.T) {
	root := t.TempDir()
	repo := filepath.Join(root, "models--AtomicChat--Pi-LoRA")
	write(t, filepath.Join(repo, "refs/main"), "mainrev\n", 0600)
	config := func(rev, data string) string {
		dir := filepath.Join(repo, "snapshots", rev)
		write(t, filepath.Join(dir, "adapter_config.json"), data, 0600)
		return dir
	}
	const good = `{"peft_type":"LORA"}`
	const weights = "adapter_model.safetensors"
	latest := config("mainrev", good)
	older := config("abcdef1234", good)
	write(t, filepath.Join(older, weights), "weights", 0600)
	if err := os.Symlink(filepath.Join(older, weights), filepath.Join(latest, weights)); err != nil {
		t.Fatal(err)
	}
	config("partial", good)
	write(t, filepath.Join(config("empty", good), weights), "", 0600)
	write(t, filepath.Join(config("invalid", "{"), weights), "weights", 0600)
	write(t, filepath.Join(config("other", `{"peft_type":"IA3"}`), weights), "weights", 0600)
	s := &Splash{hubDirs: []string{root, root}}
	want := []engine.Adapter{
		{ID: latest, Name: "AtomicChat/Pi-LoRA"},
		{ID: older, Name: "AtomicChat/Pi-LoRA @abcdef12"},
	}
	if got := s.adapters(); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if err := os.Remove(filepath.Join(older, weights)); err != nil {
		t.Fatal(err)
	}
	if got := s.adapters(); len(got) != 0 {
		t.Fatalf("broken adapter links still listed: %v", got)
	}
}
