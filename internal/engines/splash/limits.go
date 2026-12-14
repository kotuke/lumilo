package splash

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// contextLimits is the most context each family serves, by family name:
// max_context_tokens of "engine/splash families", the report install/
// families.py reads (Splash 1.8.1: Qwen4-35B-A3B 1048576, Inkling-2-Mini
// 1010000, Qwen3.8-27B 1010000 with YaRN past its 256K, Flint 262144).
// --max-context past it is refused at start ("The engine refuses more than
// the model's own", server/serve_options.py). The report is read once per
// engine binary (it answers in milliseconds, but the models are read again
// every few seconds); nil when the engine cannot say.
func (s *Splash) contextLimits(ctx context.Context) map[string]int {
	lib, err := s.libexec()
	if err != nil {
		return nil
	}
	bin := filepath.Join(lib, "engine", "splash")
	st, err := os.Stat(bin)
	if err != nil {
		return nil
	}
	limits.Lock()
	defer limits.Unlock()
	if limits.bin == bin && limits.mod.Equal(st.ModTime()) {
		return limits.m
	}
	limits.bin, limits.mod, limits.m = bin, st.ModTime(), nil
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "families").Output()
	if err != nil {
		if ctx.Err() != nil {
			limits.bin = "" // cut short, not refused: ask again next time
		}
		return nil
	}
	limits.m = parseLimits(out)
	return limits.m
}

var limits struct {
	sync.Mutex
	bin string
	mod time.Time
	m   map[string]int
}

// parseLimits reads max_context_tokens of each family of the report.
func parseLimits(data []byte) map[string]int {
	var report map[string]struct {
		Max int `json:"max_context_tokens"`
	}
	if json.Unmarshal(data, &report) != nil {
		return nil
	}
	m := map[string]int{}
	for name, f := range report {
		if f.Max > 0 {
			m[name] = f.Max
		}
	}
	return m
}
