package splash

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kotuke/syntha/internal/engine"
)

// Pin the exact snapshot even when refs/main moves. Older revisions
// stay selectable since the latest download may be incomplete.
func (s *Splash) adapters() []engine.Adapter {
	var out []engine.Adapter
	seen := map[string]bool{}
	for _, root := range s.hubDirs {
		root, err := filepath.Abs(root)
		if err != nil {
			continue
		}
		repos, _ := os.ReadDir(root)
		for _, repo := range repos {
			owner, name, ok := hubRepo(repo)
			if !ok {
				continue
			}
			dir := filepath.Join(root, repo.Name())
			main := latestSnapshot(dir)
			revs, _ := os.ReadDir(filepath.Join(dir, "snapshots"))
			for _, rev := range revs {
				snap := filepath.Join(dir, "snapshots", rev.Name())
				key := repo.Name() + "/" + rev.Name()
				if !rev.IsDir() || seen[key] || !isLoRA(snap) {
					continue
				}
				seen[key] = true
				label := owner + "/" + name
				if snap != main {
					label += " @" + rev.Name()[:min(8, len(rev.Name()))]
				}
				out = append(out, engine.Adapter{ID: snap, Name: label})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Follow the cache's blob links. Splash checks tensor compatibility.
func isLoRA(dir string) bool {
	config := filepath.Join(dir, "adapter_config.json")
	info, err := os.Stat(config)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return false
	}
	var cfg struct {
		Type string `json:"peft_type"`
	}
	data, err := os.ReadFile(config)
	if err != nil || json.Unmarshal(data, &cfg) != nil || !strings.EqualFold(cfg.Type, "LORA") {
		return false
	}
	weights, err := os.Stat(filepath.Join(dir, "adapter_model.safetensors"))
	return err == nil && weights.Mode().IsRegular() && weights.Size() > 0
}
