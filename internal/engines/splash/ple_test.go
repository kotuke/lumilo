package splash

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// ggufBytes builds a GGUF v3 file of uint32 keys and the named tensors, each
// taking size bytes, at 32-byte alignment.
func ggufBytes(keys []string, vals []uint32, tensors []string, size int) []byte {
	var b bytes.Buffer
	le := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	str := func(s string) { le(uint64(len(s))); b.WriteString(s) }
	b.WriteString("GGUF")
	le(uint32(3))
	le(uint64(len(tensors)))
	le(uint64(len(keys) + 1))
	str("general.architecture")
	le(uint32(8))
	str("qwen4exp")
	for i, k := range keys {
		str(k)
		le(uint32(4))
		le(vals[i])
	}
	for i, n := range tensors {
		str(n)
		le(uint32(1))
		le(uint64(size / 2))
		le(uint32(30))
		le(uint64(i * size))
	}
	b.Write(make([]byte, (b.Len()+31)/32*32-b.Len()+len(tensors)*size))
	return b.Bytes()
}

// A model whose split takes its PLE table as the last part, as Splash
// installs ISTA-DASLab's Qwen4-35B-A3B: SizeBytes holds both parts,
// StreamedBytes the table, and the header after the tokenizer the layers.
func TestModelStreamsPLETable(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "m-00001-of-00002.gguf")
	table := filepath.Join(dir, "ngram.gguf")
	write := func(p string, data []byte) {
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(first, ggufBytes([]string{"qwen4exp.context_length", "qwen4exp.attention.head_count_kv",
		"qwen4exp.attention.key_length", "qwen4exp.ple.ngram_size", "qwen4exp.full_attention_interval",
		"qwen4exp.block_count", "qwen4exp.nextn_predict_layers"},
		[]uint32{1 << 20, 2, 256, 3, 4, 41, 1}, []string{"output.weight"}, 4096))
	write(table, ggufBytes(nil, nil, []string{"per_layer_token_embd.weight"}, 8192))
	files := map[string]map[string]any{}
	for name, p := range map[string]string{"target/m-00001-of-00002.gguf": first, "target/m-00002-of-00002.gguf": table} {
		st, _ := os.Stat(p)
		files[name] = map[string]any{"bytes": st.Size(), "path": p}
	}
	data, _ := json.Marshal(map[string]any{"model": "o/r:Q", "files": files})
	write(filepath.Join(dir, "model.json"), data)

	m, ok := readModel(dir, "o/r:Q", nil)
	if !ok || m.StreamedBytes != 8192 || m.SizeBytes < 8192+4096 || m.KVElements != 10*2*512 {
		t.Errorf("%+v", m)
	}
	// Read again from the cache, it says the same.
	if again, _ := readModel(dir, "o/r:Q", nil); again.StreamedBytes != m.StreamedBytes || again.KVElements != m.KVElements {
		t.Errorf("again %+v", again)
	}
}

// An MLX target of a model with n-gram embeddings (ngram_size): its shards'
// headers measure the table Splash streams.
func TestMLXModelStreamsPLETable(t *testing.T) {
	dir := t.TempDir()
	write := func(p string, data []byte) {
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const table = "model.layers.1.ple.ple_embedding.ngram_embedding."
	st := func(names ...string) []byte {
		h := map[string]any{}
		for i, n := range names {
			h[n] = map[string]any{"dtype": "U32", "shape": []int{1}, "data_offsets": []int{i * 500, (i + 1) * 500}}
		}
		data, _ := json.Marshal(h)
		var b bytes.Buffer
		_ = binary.Write(&b, binary.LittleEndian, uint64(len(data)))
		b.Write(data)
		b.Write(make([]byte, len(names)*500))
		return b.Bytes()
	}
	one, two := filepath.Join(dir, "model-00001-of-00002.safetensors"), filepath.Join(dir, "model-00002-of-00002.safetensors")
	write(one, st(table+"0.weight", table+"0.scales", "model.embed_tokens.weight"))
	write(two, st("model.norm.weight"))
	write(filepath.Join(dir, "config.json"), []byte(`{"text_config":{"ngram_size":3}}`))
	files := map[string]map[string]any{}
	for name, p := range map[string]string{"target/model-00001-of-00002.safetensors": one, "target/model-00002-of-00002.safetensors": two} {
		info, _ := os.Stat(p)
		files[name] = map[string]any{"bytes": info.Size(), "path": p}
	}
	data, _ := json.Marshal(map[string]any{"model": "o/r", "files": files})
	write(filepath.Join(dir, "model.json"), data)
	if m, ok := readModel(dir, "o/r", nil); !ok || m.StreamedBytes != 1000 {
		t.Errorf("%+v", m)
	}
	// Without n-gram embeddings nothing is measured.
	write(filepath.Join(dir, "config.json"), []byte(`{"text_config":{}}`))
	if m, _ := readModel(dir, "o/r", nil); m.StreamedBytes != 0 || configPLE(dir) {
		t.Errorf("no ngram_size: %+v", m)
	}
}

// The families report of Splash 1.8.1's engine gives each model the most
// context its family serves.
func TestContextLimits(t *testing.T) {
	data, err := os.ReadFile("testdata/families.json")
	if err != nil {
		t.Fatal(err)
	}
	limits := parseLimits(data)
	for name, want := range map[string]int{"Qwen4-35B-A3B": 1 << 20, "Inkling-2-Mini": 1_010_000,
		"Qwen3.8-27B": 1_010_000, "Flint": 262144} {
		if limits[name] != want {
			t.Errorf("%s: %d, want %d", name, limits[name], want)
		}
	}
	if parseLimits([]byte("error: no")) != nil {
		t.Error("a refusal gives limits")
	}
	dir := t.TempDir()
	data, _ = json.Marshal(map[string]any{"model": "o/r:Q", "family": "Inkling-2-Mini", "files": map[string]any{}})
	if err := os.WriteFile(filepath.Join(dir, "model.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if m, ok := readModel(dir, "o/r:Q", limits); !ok || m.MaxContext != 1_010_000 {
		t.Errorf("%+v", m)
	}
	if arg := contextArg(1_010_000); arg != "1010000" {
		t.Errorf("--max-context %s", arg)
	}
}
