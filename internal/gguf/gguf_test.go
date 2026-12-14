package gguf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"testing"
)

type kv struct {
	key string
	val any
}

// header builds a GGUF v3 header with the given metadata and no tensors.
func header(kvs []kv) []byte {
	var b bytes.Buffer
	le := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	str := func(s string) { le(uint64(len(s))); b.WriteString(s) }
	b.WriteString("GGUF")
	le(uint32(3))
	le(uint64(0))
	le(uint64(len(kvs)))
	for _, e := range kvs {
		str(e.key)
		switch v := e.val.(type) {
		case string:
			le(uint32(typeString))
			str(v)
		case uint32:
			le(uint32(typeUint32))
			le(v)
		case []bool:
			le(uint32(typeArray))
			le(uint32(typeBool))
			le(uint64(len(v)))
			for _, x := range v {
				le(x)
			}
		case []int32:
			le(uint32(typeArray))
			le(uint32(typeInt32))
			le(uint64(len(v)))
			for _, x := range v {
				le(x)
			}
		case []string:
			le(uint32(typeArray))
			le(uint32(typeString))
			le(uint64(len(v)))
			for _, s := range v {
				str(s)
			}
		default:
			panic(fmt.Sprintf("kv %s: %T", e.key, v))
		}
	}
	return b.Bytes()
}

// orca is the header of OrcaCyber-Nano-1.0-AI-Defense-Mix-15.7G.gguf as far
// as Meta reads it (values read from the file on 2026-10-27).
func orca(extra ...kv) []byte {
	kvs := []kv{
		{"general.architecture", "qwen35"},
		{"general.type", "model"},
		{"general.name", "OrcaCyber Nano 1.0 AI Defense"},
		{"general.tags", []string{"multimodal", "vision"}},
		{"qwen35.block_count", uint32(65)},
		{"qwen35.context_length", uint32(262144)},
		{"qwen35.embedding_length", uint32(5120)},
		{"qwen35.attention.head_count", uint32(24)},
		{"qwen35.attention.head_count_kv", uint32(4)},
		{"qwen35.attention.key_length", uint32(256)},
		{"qwen35.attention.value_length", uint32(256)},
		{"qwen35.nextn_predict_layers", uint32(1)},
	}
	kvs = append(kvs, extra...)
	kvs = append(kvs, kv{"tokenizer.ggml.model", "gpt2"})
	return header(kvs)
}

func TestReadOrca(t *testing.T) {
	rec := make([]bool, 65)
	for i := range rec {
		rec[i] = (i+1)%4 != 0
	}
	for name, data := range map[string][]byte{
		"interval":  orca(kv{"qwen35.full_attention_interval", uint32(4)}),
		"recurrent": orca(kv{"qwen35.attention.recurrent_layers", rec}),
	} {
		m, err := Read(bytes.NewReader(data))
		if err != nil {
			t.Fatal(name, err)
		}
		if !m.TextModel() || m.Context != 262144 || m.DisplayName() != "OrcaCyber-Nano-1.0-AI-Defense" {
			t.Errorf("%s: %+v", name, m)
		}
		// Splash's /status: attention_layers 16, kv_heads 4, head_dimension 256.
		if got := m.AttentionLayers(); got != 16 {
			t.Errorf("%s: attention layers %d, want 16", name, got)
		}
		if got := m.KVElements(); got != 16*4*512 {
			t.Errorf("%s: KV elements %d, want 32768", name, got)
		}
	}

	// A per-layer head count: layers with 0 heads keep no cache.
	m, err := Read(bytes.NewReader(header([]kv{
		{"general.architecture", "lfm2"},
		{"lfm2.block_count", uint32(4)},
		{"lfm2.context_length", uint32(1000)},
		{"lfm2.attention.head_count", uint32(8)},
		{"lfm2.embedding_length", uint32(512)},
		{"lfm2.attention.head_count_kv", []int32{0, 2, 0, 2}},
	})))
	if err != nil || m.AttentionLayers() != 2 || m.KVElements() != 4*128 {
		t.Errorf("per layer: %+v %d %d %v", m, m.AttentionLayers(), m.KVElements(), err)
	}

	// A truncated vocabulary is never read; a tokenizer key ends the read.
	cut := orca()
	if _, err := Read(bytes.NewReader(cut[:len(cut)-2])); err != nil {
		t.Error("cut:", err)
	}
	for name, data := range map[string][]byte{
		"empty": nil,
		"v1":    append([]byte("GGUF\x01\x00\x00\x00"), make([]byte, 16)...),
	} {
		if _, err := Read(bytes.NewReader(data)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestTagAndSidecar(t *testing.T) {
	for _, c := range []struct {
		file  string
		names []string
		want  string
	}{
		{"OrcaCyber-Nano-1.0-AI-Defense-Mix-15.7G.gguf", []string{"OrcaCyber-Nano-1.0", "OrcaCyber-Nano-1.0-AI-Defense"}, "Mix-15.7G"},
		{"Q8_0/Qwen3-0.6B-Q8_0-00001-of-00002.gguf", []string{"Qwen3-0.6B"}, "Q8_0"},
		{"model.gguf", []string{"Other"}, "model"},
		{"Qwen3.8-27B-GSQ-RCO-IQ2_S-mtp.gguf", []string{"Qwen3.8-27B"}, "GSQ-RCO-IQ2_S-mtp"},
	} {
		if got := Tag(c.file, c.names...); got != c.want {
			t.Errorf("Tag(%q) = %q, want %q", c.file, got, c.want)
		}
	}
	for name, want := range map[string]string{
		"mmproj-Qwen3.8-27B-BF16.gguf":       "mmproj",
		"MTP/mtp-Qwen3.8-27B-Q4_0.gguf":      "mtp",
		"dflash-Qwen3.8-27B-Q8_0.gguf":       "dflash",
		"eagle3-x.gguf":                      "eagle3",
		"imatrix-qwen3.8-27b.gguf":           "imatrix",
		"Qwen3.8-27B-GSQ-RCO-IQ2_S-mtp.gguf": "",
		"Qwen3.8-27B-Q4_K_M.gguf":            "",
	} {
		if got := Sidecar(name); got != want {
			t.Errorf("Sidecar(%q) = %q, want %q", name, got, want)
		}
	}
	if RepoBase("unsloth/Qwen3.8-27B-GGUF") != "Qwen3.8-27B" {
		t.Error("RepoBase")
	}
}

// ISTA-DASLab's Qwen4-35B-A3B GGUFs write block_count, the MTP layer and
// recurrent_layers after the tokenizer: Read goes on for them, and a stream
// cut inside the tokenizer still gives what came before.
func TestReadPastTokenizer(t *testing.T) {
	recurrent := make([]bool, 41)
	for i := range recurrent {
		recurrent[i] = i%4 != 3 && i != 40
	}
	data := header([]kv{
		{"general.architecture", "qwen4exp"},
		{"qwen4exp.context_length", uint32(1 << 20)},
		{"qwen4exp.attention.head_count", uint32(16)},
		{"qwen4exp.attention.head_count_kv", uint32(2)},
		{"qwen4exp.attention.key_length", uint32(256)},
		{"qwen4exp.attention.value_length", uint32(256)},
		{"qwen4exp.full_attention_interval", uint32(4)},
		{"tokenizer.ggml.tokens", []string{"a", "b", "c"}},
		{"qwen4exp.block_count", uint32(41)},
		{"qwen4exp.nextn_predict_layers", uint32(1)},
		{"qwen4exp.attention.recurrent_layers", recurrent},
	})
	m, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	// 10 attention layers of the 40 loaded × 2 heads × (256 + 256), as
	// Splash 1.8.1's memory_plan says (attention_layers 10).
	if m.Blocks != 41 || m.NextN != 1 || m.AttentionLayers() != 10 || m.KVElements() != 10240 {
		t.Errorf("meta %+v: %d layers, %d elements", m, m.AttentionLayers(), m.KVElements())
	}
	cut, err := Read(bytes.NewReader(data[:bytes.Index(data, []byte("tokenizer."))+30]))
	if err != nil || cut.Context != 1<<20 || cut.Blocks != 0 {
		t.Errorf("cut: %+v, %v", cut, err)
	}
	// With block_count before the tokenizer, the read stops there.
	early := header([]kv{{"general.architecture", "qwen35"}, {"qwen35.block_count", uint32(65)},
		{"tokenizer.ggml.tokens", []string{"a"}}, {"qwen35.context_length", uint32(9)}})
	if m, err := Read(bytes.NewReader(early)); err != nil || m.Blocks != 65 || m.Context != 0 {
		t.Errorf("early: %+v, %v", m, err)
	}
}

// TensorBytes measures a tensor between its offset and the next one's, or
// the end of the file, past the aligned start of the data.
func TestTensorBytes(t *testing.T) {
	var b bytes.Buffer
	le := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	str := func(s string) { le(uint64(len(s))); b.WriteString(s) }
	b.WriteString("GGUF")
	le(uint32(3))
	le(uint64(2))
	le(uint64(1))
	str("general.alignment")
	le(uint32(typeUint32))
	le(uint32(64))
	for _, tn := range []struct {
		name string
		off  uint64
	}{{"per_layer_token_embd.weight", 128}, {"output.weight", 0}} {
		str(tn.name)
		le(uint32(2))
		le(uint64(4))
		le(uint64(8))
		le(uint32(30))
		le(tn.off)
	}
	data := (b.Len() + 63) / 64 * 64
	b.Write(make([]byte, data-b.Len()+128+300))
	path := t.TempDir() + "/m.gguf"
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int64{"per_layer_token_embd.weight": 300, "output.weight": 128, "none": 0} {
		if n, err := TensorBytes(path, name); err != nil || n != want {
			t.Errorf("%s: %d, %v; want %d", name, n, err, want)
		}
	}
}

// Inkling 2 Mini (llama.cpp's inkling2_loop layout): of its 24 layers, every
// sixth attends to the whole context and the rest slide over 1024 tokens;
// layers 6–17 run three times. The cache of a token is the full layers'
// passes only: 5, 11 (×3), 17 (×3), 23 = 8 × 8 heads × 256 = 16384, Splash
// 1.8.1's kv_page_bytes over 1 + 4/128 bytes an element.
func TestKVElementsSlidingLoop(t *testing.T) {
	sliding := make([]bool, 24)
	heads := make([]int32, 24)
	for i := range sliding {
		sliding[i] = i%6 != 5
		heads[i] = 8
	}
	m, err := Read(bytes.NewReader(header([]kv{
		{"general.architecture", "inkling2_loop"},
		{"inkling2_loop.block_count", uint32(24)},
		{"inkling2_loop.context_length", uint32(1 << 20)},
		{"inkling2_loop.attention.head_count_kv", heads},
		{"inkling2_loop.attention.key_length", uint32(128)},
		{"inkling2_loop.attention.value_length", uint32(128)},
		{"inkling2_loop.attention.sliding_window", uint32(1024)},
		{"inkling2_loop.attention.sliding_window_pattern", sliding},
		{"inkling2_loop.loop.start", uint32(6)},
		{"inkling2_loop.loop.end", uint32(18)},
		{"inkling2_loop.loop.count", uint32(3)},
	})))
	if err != nil {
		t.Fatal(err)
	}
	if got := m.KVElements(); got != 16384 {
		t.Errorf("KV elements %d, want 16384 (%+v)", got, m)
	}
}
