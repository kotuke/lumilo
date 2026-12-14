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

	m, ok := readModel(dir, "o/r:Q")
	if !ok || m.StreamedBytes != 8192 || m.SizeBytes < 8192+4096 || m.KVElements != 10*2*512 {
		t.Errorf("%+v", m)
	}
	// Read again from the cache, it says the same.
	if again, _ := readModel(dir, "o/r:Q"); again.StreamedBytes != m.StreamedBytes || again.KVElements != m.KVElements {
		t.Errorf("again %+v", again)
	}
}
