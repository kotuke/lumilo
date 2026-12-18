package splash

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/kotuke/syntha/internal/engine"
)

// Text only is --language-only; Draft has no flag (Splash always runs its
// DFlash2 draft).
func TestServeOptions(t *testing.T) {
	e := New()
	on, _ := e.ServeCommand(engine.Config{Model: "o/r:Q4_K_M", Port: 1, Draft: engine.DraftOff})
	off, _ := e.ServeCommand(engine.Config{Model: "o/r:Q4_K_M", Port: 1, NoVision: true})
	if slices.Contains(on, "--language-only") || !slices.Contains(off, "--language-only") {
		t.Errorf("vision on %q, off %q", on, off)
	}
	for _, a := range on {
		if strings.Contains(a, "draft") {
			t.Errorf("draft flag in %q", on)
		}
	}
}

// TestEstimateOrcaCyber holds engine.Estimate with Splash's numbers to what
// Splash itself planned for OrcaCyber-Nano-1.0:Mix-15.7G at 256K
// (testdata/lifecycle/after_gen1.status.txt, memory_plan).
func TestEstimateOrcaCyber(t *testing.T) {
	data, err := os.ReadFile("testdata/lifecycle/after_gen1.status.txt")
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	body = body[strings.Index(body, "{"):]
	var st struct {
		Plan struct {
			Model struct {
				Layers   int   `json:"attention_layers"`
				KVHeads  int   `json:"kv_heads"`
				HeadDim  int   `json:"head_dimension"`
				MaxCtx   int   `json:"maximum_context_tokens"`
				PageTok  int64 `json:"kv_page_tokens"`
				PageByte int64 `json:"kv_page_bytes"`
			} `json:"model"`
			Budget struct {
				Fixed   int64 `json:"fixed_runtime_bytes"`
				Target  int64 `json:"target_weights_bytes"`
				Draft   int64 `json:"draft_weights_bytes"`
				Vision  int64 `json:"vision_weights_bytes"`
				Minimum int64 `json:"minimum_required_bytes"`
				Hard    int64 `json:"hard_budget_bytes"`
			} `json:"budget"`
		} `json:"memory_plan"`
	}
	if err := json.Unmarshal([]byte(body), &st); err != nil {
		t.Fatal(err)
	}
	pm, pb := st.Plan.Model, st.Plan.Budget

	// The model as Models lists it: the GGUF, the F16 mmproj and the BF16
	// draft as they are on disk, and the header's shape (gguf_test.go).
	m := engine.Model{
		SizeBytes:     15_695_148_832,
		ContextLength: 262144,
		KVElements:    16 * 4 * 2 * 256,
		Features: engine.Features{Vision: true, VisionBytes: 927_606_848, Drafts: []engine.Draft{{
			Kind: engine.DraftDFlash, Name: "incoai/Qwen3.8-27B-DFlash2", ID: "incoai/Qwen3.8-27B-DFlash2",
			SizeBytes: draftMemory(3_848_817_896), Always: true}}},
	}
	mc := New().Info().Caps.Memory

	// The KV cache of one token is Splash's page over its tokens: 33,280.
	if int64(pm.Layers*pm.KVHeads*2*pm.HeadDim) != m.KVElements {
		t.Fatalf("shape %+v", pm)
	}
	perToken := float64(m.KVElements) * mc.KVBytesPerElement
	if want := float64(pm.PageByte) / float64(pm.PageTok); perToken != want {
		t.Errorf("KV per token %v, Splash %v", perToken, want)
	}

	near := func(name string, got, want int64, tol float64) {
		t.Helper()
		if d := math.Abs(float64(got-want)) / float64(want); d > tol {
			t.Errorf("%s: %.2f GB, Splash %.2f GB (%.1f%% off)", name, float64(got)/1e9, float64(want)/1e9, d*100)
		}
	}
	// Weights and draft as Splash holds them.
	need := engine.Estimate(m, engine.Config{}, mc)
	near("draft", need.Draft, pb.Draft, 0.01)
	near("weights", need.Weights+need.Vision+need.Draft, pb.Target+pb.Draft+pb.Vision, 0.01)
	// Without the KV cache: Splash's fixed runtime, its start floor
	// (minimum_required_bytes 20.49e9) less the first KV extent.
	noKV := m
	noKV.KVElements = 0
	near("fixed", engine.Estimate(noKV, engine.Config{}, mc).Total(), pb.Fixed, 0.02)
	// The whole 256K context resident: the fixed runtime and 256K × 33,280.
	full := pb.Fixed + int64(pm.MaxCtx)*pm.PageByte/pm.PageTok
	near("256K", need.Total(), full, 0.02)
	if need.Context != 262144 || need.Total() < pb.Minimum {
		t.Errorf("need %+v below Splash's floor %d", need, pb.Minimum)
	}

	// It fits the 39.1 GB hard budget of the 48 GB Mac; at 1M tokens it
	// does not, and with Auto Splash shortens the context instead.
	if _, fit := engine.Judge(m, engine.Config{}, mc, pb.Hard); fit != engine.Fits {
		t.Errorf("256K: %v", fit)
	}
	if _, fit := engine.Judge(m, engine.Config{ContextTokens: 1 << 20}, mc, pb.Hard); fit != engine.FitsNot {
		t.Errorf("1M: %v", fit)
	}
	if _, fit := engine.Judge(m, engine.Config{}, mc, 24e9); fit != engine.FitsShorter {
		t.Errorf("auto on 24 GB: %v", fit)
	}
	// Text only drops the projector; the draft cannot be turned off.
	if n := engine.Estimate(m, engine.Config{NoVision: true, Draft: engine.DraftOff}, mc); n.Vision != 0 || n.Draft == 0 {
		t.Errorf("no vision: %+v", n)
	}
}

// TestEstimateQwen4 holds engine.Estimate to what Splash 1.8.1 planned for
// ISTA-DASLab/Qwen4-35B-A3B-GSQ-RCO-GGUF:IQ3_XXS on a 48 GB Mac with Auto
// (testdata/qwen4/status.json, memory_plan): the whole 1024K window, with
// its 41 GB PLE table streamed from the SSD through a 0.62 GB row cache.
// Counting the table as weights, Syntha put 256K at 70.8 GB.
func TestEstimateQwen4(t *testing.T) {
	data, err := os.ReadFile("testdata/qwen4/status.json")
	if err != nil {
		t.Fatal(err)
	}
	var st struct {
		Plan struct {
			Max   int `json:"maximum_context_tokens"`
			Model struct {
				Layers   int   `json:"attention_layers"`
				KVHeads  int   `json:"kv_heads"`
				HeadDim  int   `json:"head_dimension"`
				PageTok  int64 `json:"kv_page_tokens"`
				PageByte int64 `json:"kv_page_bytes"`
			} `json:"model"`
			Budget struct {
				Fixed    int64 `json:"fixed_runtime_bytes"`
				Streamed int64 `json:"streamed_table_bytes"`
				Hard     int64 `json:"hard_budget_bytes"`
			} `json:"budget"`
		} `json:"memory_plan"`
	}
	if err := json.Unmarshal(data, &st); err != nil {
		t.Fatal(err)
	}
	pm, pb := st.Plan.Model, st.Plan.Budget
	// As Models lists it: both target parts (the IQ3_XXS GGUF and the BF16
	// table Splash links as its second part) and the header's shape
	// (gguf.TestReadPastTokenizer).
	m := engine.Model{
		SizeBytes:     15_537_914_144 + 40_960_917_696,
		StreamedBytes: 40_960_917_504,
		ContextLength: 1 << 20,
		KVElements:    10 * 2 * 2 * 256,
		Features: engine.Features{Vision: true, VisionBytes: 902_822_048, Drafts: []engine.Draft{{
			Kind: engine.DraftDFlash, Name: "incoai/Qwen4-35B-A3B-DFlash2", ID: "incoai/Qwen4-35B-A3B-DFlash2",
			SizeBytes: draftMemory(790_326_328), Always: true}}},
	}
	mc := New().Info().Caps.Memory
	if int64(pm.Layers*pm.KVHeads*2*pm.HeadDim) != m.KVElements || st.Plan.Max != maxContext {
		t.Fatalf("shape %+v, context %d", pm, st.Plan.Max)
	}
	if d := mc.StreamCache - pb.Streamed; d < 0 || d > 1e6 {
		t.Errorf("row cache %d, Splash %d", mc.StreamCache, pb.Streamed)
	}
	// Splash's page also holds the sparse attention's index keys (640 of
	// its 11,040 bytes a token), and its weights 0.87 GB more than the
	// GGUF: the estimate stays within 8 %.
	need, fit := engine.Judge(m, engine.Config{}, mc, pb.Hard)
	want := pb.Fixed + int64(st.Plan.Max)*pm.PageByte/pm.PageTok
	if d := math.Abs(float64(need.Total()-want)) / float64(want); d > 0.08 || fit != engine.Fits {
		t.Errorf("1024K: %.2f GB (%v), Splash %.2f GB", float64(need.Total())/1e9, fit, float64(want)/1e9)
	}
	if n := engine.Estimate(m, engine.Config{ContextTokens: 256 << 10}, mc).Total(); n > 25e9 {
		t.Errorf("256K: %.2f GB", float64(n)/1e9)
	}
}

// TestEstimateInkling holds engine.Estimate to what Splash 1.8.1 planned
// for ISTA-DASLab/Inkling-2-Mini-GSQ-RCO-GGUF:IQ3_XXS on a 48 GB Mac
// (testdata/inkling/status.json): its whole 1,010,000-token window, of
// which only the full layers' passes take a cache that grows (the sliding
// ones keep 1024 tokens). Counting every layer, Syntha said about 66 GB.
func TestEstimateInkling(t *testing.T) {
	data, err := os.ReadFile("testdata/inkling/status.json")
	if err != nil {
		t.Fatal(err)
	}
	var st struct {
		Plan struct {
			Max   int `json:"maximum_context_tokens"`
			Model struct {
				PageTok  int64 `json:"kv_page_tokens"`
				PageByte int64 `json:"kv_page_bytes"`
			} `json:"model"`
			Budget struct {
				Fixed int64 `json:"fixed_runtime_bytes"`
				Hard  int64 `json:"hard_budget_bytes"`
			} `json:"budget"`
		} `json:"memory_plan"`
	}
	if err := json.Unmarshal(data, &st); err != nil {
		t.Fatal(err)
	}
	pm, pb := st.Plan.Model, st.Plan.Budget
	// As Models lists it: the header's 1,048,576 tokens, the family's
	// 1,010,000 (engine/splash families) and the cache of its full layers
	// (gguf.TestKVElementsSlidingLoop).
	m := engine.Model{
		SizeBytes:     10_608_205_952,
		ContextLength: 1 << 20,
		MaxContext:    1_010_000,
		KVElements:    16384,
		Features: engine.Features{Vision: true, VisionBytes: 641_806_176, Drafts: []engine.Draft{{
			Kind: engine.DraftDFlash, Name: "incoai/Inkling-2-Mini-DFlash2", ID: "incoai/Inkling-2-Mini-DFlash2",
			SizeBytes: 428_015_616, Always: true}}},
	}
	mc := New().Info().Caps.Memory
	need, fit := engine.Judge(m, engine.Config{}, mc, pb.Hard)
	want := pb.Fixed + int64(st.Plan.Max)*pm.PageByte/pm.PageTok
	if d := math.Abs(float64(need.Total()-want)) / float64(want); d > 0.03 || fit != engine.Fits || need.Context != st.Plan.Max {
		t.Errorf("full window: %.2f GB at %d (%v), Splash %.2f GB", float64(need.Total())/1e9, need.Context, fit, float64(want)/1e9)
	}
}

func TestServeLoRA(t *testing.T) {
	e := New()
	cfg := engine.Config{Model: "o/r:Q4", Port: 8000, LoRA: "/Cache With Spaces/adapter", NoVision: true}
	argv, _ := e.ServeCommand(cfg)
	i := slices.Index(argv, "--lora")
	if i < 0 || i+1 >= len(argv) || argv[i+1] != cfg.LoRA || !slices.Contains(argv, "--offline") || !slices.Contains(argv, "--language-only") {
		t.Fatal(argv)
	}
	cfg.LoRA = ""
	argv, _ = e.ServeCommand(cfg)
	if slices.Contains(argv, "--lora") {
		t.Fatal(argv)
	}
}
