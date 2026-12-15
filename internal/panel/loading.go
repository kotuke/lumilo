package panel

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kotuke/syntha/internal/core"
)

type loadKey struct {
	engine, model string
}

func loadOf(v core.View) loadKey {
	return loadKey{v.EngineID, v.Model.ID}
}

// Neither engine reports the fraction loaded. The first run shows a wave;
// later runs compare elapsed time with the last successful load. Leave the
// end unfilled even if that time has passed. Only the engine can say Ready.
func loadBar(c *ui.Context, f *frame, label string, elapsed, estimate time.Duration) {
	t, rtl, still, start := f.pal, f.rtl, f.still, c.Now()
	ui.Box(c).Height(8).Role(ui.RoleProgress).Label(label).Draw(func(pt *ui.Painter, r ui.Rect) {
		at := elapsed
		if !still {
			at += pt.Now().Sub(start)
			pt.AnimationFrame()
		}
		paintSegments(pt, r, rtl, 2, loadColors(t, at, estimate, still))
	})
}

func loadColors(t palette, at, estimate time.Duration, still bool) func(int) ui.Color {
	if estimate <= 0 {
		center := 14.5
		if !still {
			center = math.Mod(4+30*float64(at%sweepPeriod)/float64(sweepPeriod), 30)
		}
		return func(i int) ui.Color {
			distance := math.Abs(float64(i) - center)
			distance = min(distance, 30-distance)
			return t.segEmpty.Mix(t.warnBar, ui.EaseInOut(max(0, 1-float32(distance)/7)))
		}
	}
	front := 28 * min(1, float64(at)/float64(estimate))
	pulse := float32(0.6)
	if !still {
		pulse += 0.3 * float32(math.Sin(math.Pi*at.Seconds()))
	}
	return func(i int) ui.Color {
		switch {
		case i < int(front):
			return t.warnBar
		case i == int(front):
			return t.segEmpty.Mix(t.warnBar, pulse)
		default:
			return t.segEmpty
		}
	}
}
