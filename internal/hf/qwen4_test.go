package hf

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Recorded on 2026-12-14: tree-ista-daslab-qwen4-35b-a3b-gsq-rco.json and
// tree-unsloth-qwen4-35b-a3b-mlx-4bit.json, /api/models/<repo>/tree/main.

// rangedHub serves files by path, the bytes a Range asks for.
func rangedHub(t *testing.T, files map[string][]byte) (*Client, *[]string) {
	t.Helper()
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Path+" "+r.Header.Get("Range"))
		data, ok := files[r.URL.Path]
		if !ok {
			http.Error(w, "no route", http.StatusNotFound)
			return
		}
		if rg := r.Header.Get("Range"); rg != "" {
			var from, to int
			fmt.Sscanf(rg, "bytes=%d-%d", &from, &to)
			data = data[min(from, len(data)):min(to+1, len(data))]
			w.WriteHeader(http.StatusPartialContent)
		}
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return &Client{BaseURL: srv.URL}, &asked
}

func testdata(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// qwen4Header is a GGUF header laid out as ISTA-DASLab's Qwen4-35B-A3B:
// the attention's shape before a tokenizer of more than headerBytes, the
// layers after it.
func qwen4Header() []byte {
	var b bytes.Buffer
	le := func(v any) { _ = binary.Write(&b, binary.LittleEndian, v) }
	str := func(s string) { le(uint64(len(s))); b.WriteString(s) }
	u32 := func(k string, v uint32) { str(k); le(uint32(4)); le(v) }
	recurrent := make([]bool, 41)
	for i := range recurrent {
		recurrent[i] = i%4 != 3 && i != 40
	}
	b.WriteString("GGUF")
	le(uint32(3))
	le(uint64(0))
	le(uint64(10))
	str("general.architecture")
	le(uint32(8))
	str("qwen4exp")
	u32("qwen4exp.context_length", 1<<20)
	u32("qwen4exp.attention.head_count", 16)
	u32("qwen4exp.attention.head_count_kv", 2)
	u32("qwen4exp.attention.key_length", 256)
	u32("qwen4exp.attention.value_length", 256)
	str("tokenizer.ggml.tokens")
	le(uint32(9))
	le(uint32(8))
	le(uint64(100_000))
	for i := range 100_000 {
		str(fmt.Sprintf("token-%06d", i))
	}
	u32("qwen4exp.block_count", 41)
	u32("qwen4exp.nextn_predict_layers", 1)
	str("qwen4exp.attention.recurrent_layers")
	le(uint32(9))
	le(uint32(7))
	le(uint64(len(recurrent)))
	for _, r := range recurrent {
		le(r)
	}
	return b.Bytes()
}

// ISTA-DASLab's Qwen4-35B-A3B: four root splits that lack their last part,
// which Splash takes from ngram/ (BF16 of BF16 and Q8_0). Their header has
// its layers past the tokenizer: Repo reads it again, longer.
func TestRepoSharedTable(t *testing.T) {
	const repo = "ISTA-DASLab/Qwen4-35B-A3B-GSQ-RCO-GGUF"
	header := qwen4Header()
	if len(header) <= headerBytes {
		t.Fatalf("header of %d bytes", len(header))
	}
	c, asked := rangedHub(t, map[string][]byte{
		"/api/models/" + repo + "/tree/main":                                         testdata(t, "tree-ista-daslab-qwen4-35b-a3b-gsq-rco.json"),
		"/" + repo + "/resolve/main/Qwen4-35B-A3B-GSQ-RCO-IQ2_S-00001-of-00002.gguf": header,
	})
	info, err := c.Repo(context.Background(), repo, Rules{SharedTables: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(info.Variants) != 4 || info.Variants[0].Tag != "IQ2_S" || info.KVElements != 10*2*512 || info.Context != 1<<20 {
		t.Fatalf("%+v", info)
	}
	for _, v := range info.Variants {
		if v.Table != 40_960_917_696 || v.Parts != 2 {
			t.Errorf("%+v", v)
		}
		if v.Tag == "IQ3_XXS" && v.Bytes != 15_537_914_144+40_960_917_696 {
			t.Errorf("IQ3_XXS: %d bytes", v.Bytes)
		}
	}
	if len(*asked) != 3 || !strings.HasSuffix((*asked)[2], fmt.Sprintf("bytes=0-%d", lateHeaderBytes-1)) {
		t.Errorf("requests %q", *asked)
	}
	// An engine that does not take the table (llama.cpp) sees no variant:
	// every split lacks a part.
	if info, err := c.Repo(context.Background(), repo, Rules{}); err != nil || len(info.Variants) != 0 {
		t.Errorf("without shared tables: %+v, %v", info, err)
	}
}

// shard is a safetensors file of the named tensors, n bytes each.
func shard(n int64, names ...string) []byte {
	h := map[string]any{"__metadata__": map[string]string{"format": "mlx"}}
	for i, name := range names {
		h[name] = map[string]any{"dtype": "U32", "shape": []int{1}, "data_offsets": []int64{int64(i) * n, int64(i+1) * n}}
	}
	data, _ := json.Marshal(h)
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, uint64(len(data)))
	b.Write(data)
	return b.Bytes()
}

// unsloth's Qwen4-35B-A3B-MLX-4bit keeps its PLE n-gram table in its
// shards; the index names which, their headers measure it.
func TestRepoMLXTable(t *testing.T) {
	const repo = "unsloth/Qwen4-35B-A3B-MLX-4bit"
	const table = "model.layers.1.ple.ple_embedding.ngram_embedding."
	layers := make([]string, 40)
	for i := range layers {
		layers[i] = "linear_attention"
		if i%4 == 3 {
			layers[i] = "full_attention"
		}
	}
	config, _ := json.Marshal(map[string]any{"model_type": "qwen4_moe",
		"quantization": map[string]any{"group_size": 64, "bits": 4, "mode": "affine"},
		"text_config": map[string]any{"max_position_embeddings": 1 << 20, "num_hidden_layers": 40, "num_key_value_heads": 2,
			"num_attention_heads": 16, "head_dim": 256, "layer_types": layers, "ngram_size": 3}})
	index, _ := json.Marshal(map[string]any{"weight_map": map[string]string{
		table + "0.weight": "model-00001-of-00007.safetensors", table + "0.scales": "model-00001-of-00007.safetensors",
		table + "15.weight": "model-00003-of-00007.safetensors", "model.norm.weight": "model-00007-of-00007.safetensors"}})
	base := "/" + repo + "/resolve/main/"
	c, _ := rangedHub(t, map[string][]byte{
		"/api/models/" + repo + "/tree/main":      testdata(t, "tree-unsloth-qwen4-35b-a3b-mlx-4bit.json"),
		base + "config.json":                      config,
		base + "model.safetensors.index.json":     index,
		base + "model-00001-of-00007.safetensors": shard(1000, table+"0.weight", table+"0.scales", "model.embed_tokens.weight"),
		base + "model-00003-of-00007.safetensors": shard(700, table+"15.weight", "model.layers.2.mlp.gate.weight"),
	})
	info, err := c.Repo(context.Background(), repo, splashRules)
	if err != nil {
		t.Fatal(err)
	}
	if info.GGUF || info.Table != 2700 || info.KVElements != 10*2*512 || info.Weights != 35_442_349_312 || info.Unsupported {
		t.Errorf("%+v", info)
	}
}

// WithSharedTable lends each root split of ISTA-DASLab's Qwen4-35B-A3B its
// BF16 table as part 2, so that VariantFiles and SplitParts take it whole,
// as llama.cpp's Download does.
func TestWithSharedTable(t *testing.T) {
	var tree []struct {
		Path string `json:"path"`
		Size int64  `json:"size"`
	}
	if err := json.Unmarshal(testdata(t, "tree-ista-daslab-qwen4-35b-a3b-gsq-rco.json"), &tree); err != nil {
		t.Fatal(err)
	}
	var files []File
	for _, f := range tree {
		files = append(files, File{Path: f.Path, Size: f.Size})
	}
	all, tables := WithSharedTable(files)
	if len(tables) != 4 || len(all) != len(files)+4 {
		t.Fatalf("tables %v", tables)
	}
	const table = "ngram/Qwen4-35B-A3B-ngram-BF16.gguf"
	parts := SplitParts(all, VariantFiles(all, "IQ3_XXS")[0])
	if len(parts) != 2 || parts[0] != "Qwen4-35B-A3B-GSQ-RCO-IQ3_XXS-00001-of-00002.gguf" || tables[parts[1]] != table {
		t.Errorf("IQ3_XXS: %q, %v", parts, tables)
	}
	if SplitParts(files, parts[0]) != nil {
		t.Error("the files passed in changed")
	}
	// Without a table, or with whole splits, nothing is added.
	plain := []File{{Path: "M-Q4-00001-of-00002.gguf"}, {Path: "M-Q4-00002-of-00002.gguf"}, {Path: table}}
	if got, tables := WithSharedTable(plain); len(got) != 3 || tables != nil {
		t.Errorf("whole split: %v, %v", got, tables)
	}
	if got, tables := WithSharedTable(files[:1]); len(got) != 1 || tables != nil {
		t.Errorf("no table: %v, %v", got, tables)
	}
}
