package llamacpp

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kotuke/lumilo/internal/engine"
)

// A repository laid out as ISTA-DASLab publishes Qwen4-35B-A3B: root split
// GGUFs that lack their last part, and the n-gram table in ngram/, in BF16
// and Q8_0. Each split is listed whole, with the BF16 table as its last
// part, which stays on the disk; llama-server gets it by --ple; removing a
// variant keeps the table while another takes it.
func TestSharedTable(t *testing.T) {
	hub := t.TempDir()
	repo := filepath.Join(hub, "models--acme--Qwen4-GGUF")
	snap := filepath.Join(repo, "snapshots", "r")
	link := func(name, blob string, content []byte) string {
		b := filepath.Join(repo, "blobs", blob)
		write(t, b, content, 0o644)
		p := filepath.Join(snap, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(strings.Repeat("../", 2+strings.Count(name, "/"))+"blobs/"+blob, p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write(t, filepath.Join(repo, "refs", "main"), []byte("r"), 0o644)
	iq3 := link("Qwen4-IQ3_XXS-00001-of-00002.gguf", "iq3", textModel("qwen4"))
	q4 := link("Qwen4-Q4_K_M-00001-of-00002.gguf", "q4", append(textModel("qwen4"), 0, 0))
	// Two of three parts missing: no table stands for more than one.
	link("Qwen4-Q8_0-00001-of-00003.gguf", "q8", textModel("qwen4"))
	table := link("ngram/Qwen4-ngram-BF16.gguf", "bf16", make([]byte, 7000))
	link("ngram/Qwen4-ngram-Q8_0.gguf", "q8t", make([]byte, 3500))

	e := New()
	e.hubDirs, e.flatDirs = []string{hub}, nil
	ctx := context.Background()
	models, err := e.Models(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, m := range models {
		ids = append(ids, m.ID)
		var want int64
		switch m.ID {
		case iq3:
			want = int64(len(textModel("qwen4")))
		case q4:
			want = int64(len(textModel("qwen4")) + 2)
		}
		if m.SizeBytes != want+7000 || m.StreamedBytes != 7000 {
			t.Errorf("%s: %d bytes, %d streamed; want %d and 7000", filepath.Base(m.ID), m.SizeBytes, m.StreamedBytes, want+7000)
		}
	}
	if !slices.Equal(ids, []string{iq3, q4}) {
		t.Fatalf("models %q", ids)
	}

	argv, _ := e.ServeCommand(engine.Config{Model: iq3, Port: 8080})
	if i := slices.Index(argv, "--ple"); i < 0 || i+1 >= len(argv) || argv[i+1] != table {
		t.Errorf("argv %q: no --ple %s", argv, table)
	}
	plain := filepath.Join(t.TempDir(), "Tiny-00001-of-00002.gguf")
	write(t, plain, textModel("llama"), 0o644)
	write(t, filepath.Join(filepath.Dir(plain), "Tiny-00002-of-00002.gguf"), []byte("x"), 0o644)
	if argv, _ := e.ServeCommand(engine.Config{Model: plain, Port: 8080}); slices.Contains(argv, "--ple") {
		t.Errorf("a whole split got --ple: %q", argv)
	}

	gone := func(p string) bool { _, err := os.Lstat(p); return os.IsNotExist(err) }
	plan, err := e.PlanRemove(ctx, iq3)
	if err != nil || plan.Bytes != int64(len(textModel("qwen4"))) {
		t.Errorf("plan of IQ3_XXS = %+v, %v; the table is Q4_K_M's too", plan, err)
	}
	if err := e.Remove(ctx, iq3); err != nil {
		t.Fatal(err)
	}
	if !gone(iq3) || gone(table) {
		t.Error("IQ3_XXS: its part stayed, or the shared table went")
	}
	if err := e.Remove(ctx, q4); err != nil {
		t.Fatal(err)
	}
	if !gone(q4) || !gone(table) || !gone(filepath.Join(repo, "blobs", "bf16")) {
		t.Error("Q4_K_M, the last to take it, left the table")
	}
	if gone(filepath.Join(snap, "ngram", "Qwen4-ngram-Q8_0.gguf")) {
		t.Error("the Q8_0 table, which no split took, went")
	}
}

// "Add model…" offers such a split, and Download fetches its part and the
// table into ngram/, where Models finds them.
func TestDownloadSharedTable(t *testing.T) {
	h := &fakeHub{files: map[string][]byte{
		"Tiny-1B-IQ3_XXS-00001-of-00002.gguf": textModel("llama"),
		"ngram/Tiny-1B-ngram-BF16.gguf":       []byte("the n-gram table"),
	}}
	l, cache := dlEngine(t, h)
	if !l.Info().ModelSearch.SharedTables {
		t.Error("the model search does not offer splits that take the shared table")
	}
	id, err := l.Download(context.Background(), engine.DownloadRequest{Model: "acme/Tiny-1B-GGUF:IQ3_XXS"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(id) != "Tiny-1B-IQ3_XXS-00001-of-00002.gguf" {
		t.Errorf("id = %s", id)
	}
	table := filepath.Join(filepath.Dir(id), "ngram", "Tiny-1B-ngram-BF16.gguf")
	if data, err := os.ReadFile(table); err != nil || string(data) != "the n-gram table" {
		t.Fatalf("table %s: %q, %v", table, data, err)
	}
	if _, err := os.Lstat(filepath.Join(filepath.Dir(id), "Tiny-1B-IQ3_XXS-00002-of-00002.gguf")); err == nil {
		t.Error("the table was also stored as part 2")
	}
	models, err := l.Models(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 1 || models[0].ID != id || models[0].StreamedBytes != int64(len("the n-gram table")) {
		t.Fatalf("models in %s = %+v", cache, models)
	}
}
