package panel

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/kotuke/syntha/internal/core"
	"github.com/kotuke/syntha/internal/engine"
)

func TestLoadingClock(t *testing.T) {
	b := newBench(t, "ru")
	v := withPhase(core.PhaseLoading)
	v.Downloading, v.Download = true, v.Model.ID
	b.show(v, 2*time.Minute)
	b.want(b.m.PillDownloading())
	v.Downloading = false
	b.show(v, 0)
	b.want("Загрузка · 0 с")
	b.p.Reset()
	b.clock = b.clock.Add(61250 * time.Millisecond)
	b.tt.Advance(time.Second)
	b.want("Загрузка · 61 с")
	b.clock = b.clock.Add(time.Second)
	b.tt.Advance(time.Second)
	b.want("Загрузка · 62 с")
	b.show(withPhase(core.PhaseReady), 0)
	b.show(v, 0)
	b.want(b.m.LoadingText())
}

func TestLoadingStages(t *testing.T) {
	for _, reduce := range []bool{false, true} {
		b := newBench(t, "en")
		b.tt.SetPreferences(ui.Preferences{ReduceMotion: reduce})
		v := withPhase(core.PhaseLoading)
		v.LastLine = "private engine output"
		b.show(v, 24*time.Second)
		b.settle()
		h := b.p.height
		b.none(v.LastLine)
		for _, step := range []struct {
			stage engine.LoadStage
			want  string
		}{
			{engine.LoadStage{Kind: engine.LoadWeights, Seconds: 2.33}, "Weights loaded in 2.3 s"},
			{engine.LoadStage{Kind: engine.LoadExperts, MiB: 12869}, "Experts in memory · 13.5 GB"},
			{engine.LoadStage{Kind: engine.LoadWarmup, Done: 9, Total: 15}, "Warming up · 9/15"},
			{engine.LoadStage{Kind: engine.LoadTensors}, "Loading model tensors…"},
			{engine.LoadStage{Kind: engine.LoadOffload, Done: 49, Total: 49}, "Layers on GPU · 49/49"},
			{engine.LoadStage{Kind: engine.LoadKV}, "Preparing the KV cache…"},
			{engine.LoadStage{Kind: engine.LoadWarmup}, "Warming up the model…"},
			{engine.LoadStage{Kind: engine.LoadSlots, Total: 4}, "Initializing slots · 4"},
		} {
			v.LoadStage = step.stage
			b.show(v, 0)
			if reduce {
				b.want(step.want)
			}
			b.tt.Advance(stageSlide + 20*time.Millisecond)
			b.want(step.want, "Loading · 24 s")
			b.none(v.LastLine, b.m.LoadingText())
			if b.p.height != h {
				t.Fatalf("height changed from %d to %d at %s", h, b.p.height, step.want)
			}
		}
	}
}

func TestLoadingBurst(t *testing.T) {
	b := newBench(t, "en")
	v := withPhase(core.PhaseLoading)
	b.show(v, time.Second)
	for _, kind := range []engine.LoadStageKind{engine.LoadTensors, engine.LoadKV, engine.LoadWarmup} {
		v.LoadStage = engine.LoadStage{Kind: kind}
		b.show(v, 0)
	}
	b.tt.Advance(stageSlide + 20*time.Millisecond)
	b.want(b.m.LoadWarmup())
	b.none(b.m.LoadKV())
	b.show(withPhase(core.PhaseReady), 0)
	b.want("Ready")
	b.none(b.m.LoadWarmup())
}
