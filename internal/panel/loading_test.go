package panel

import (
	"testing"
	"time"

	"github.com/kotuke/syntha/internal/core"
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
	b.want(b.m.LastLoad("62 с"))
}

func TestLoadingHistory(t *testing.T) {
	b := newBench(t, "en")
	v := withPhase(core.PhaseLoading)
	b.show(v, 14*time.Second)
	b.show(withPhase(core.PhaseReady), 0)
	for _, end := range []core.Phase{core.PhaseStopped, core.PhaseError, core.PhaseExternal} {
		b.show(v, 3*time.Second)
		b.show(withPhase(end), 0)
		b.show(v, 0)
		b.want("Loading · 0 s", b.m.LastLoad("14 s"))
	}
	other := v
	other.Model.ID += "-other"
	b.show(other, time.Second)
	b.want("Loading · 1 s", b.m.LoadingText())
	other = v
	other.EngineID = "llama.cpp"
	b.show(other, 2*time.Second)
	b.want("Loading · 2 s", b.m.LoadingText())
}

func TestLoadingOverrun(t *testing.T) {
	pal := paletteFor(false, false)
	for _, still := range []bool{false, true} {
		color := loadColors(pal, time.Minute, 23*time.Second, still)
		if color(0) != pal.warnBar || color(29) != pal.segEmpty {
			t.Error("past the estimate the bar must stay in progress")
		}
	}
}
