package panel

import (
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kotuke/syntha/internal/engine"
	"github.com/kotuke/syntha/internal/format"
)

const stageSlide = 180 * time.Millisecond

// An engine can report several stages in one frame. Finish the current
// slide, then take the newest stage directly. Counts change in place.
type stageLine struct {
	shown engine.LoadStage
	until time.Time
}

func (p *Panel) loadingStage(c *ui.Context, f *frame) engine.LoadStage {
	next := p.view.LoadStage
	if p.measured {
		return next
	}
	line := &p.loadLine
	if f.still {
		*line = stageLine{shown: next}
	} else if line.shown.Kind != next.Kind {
		if wait := line.until.Sub(c.Now()); wait > 0 {
			c.After(wait)
			return line.shown
		}
		line.until = c.Now().Add(stageSlide)
	}
	line.shown = next
	return next
}

func stageText(f *frame, s engine.LoadStage) string {
	m := f.m
	count := func() string { return strconv.Itoa(s.Done) + "/" + strconv.Itoa(s.Total) }
	switch s.Kind {
	case engine.LoadWeights:
		return m.LoadWeights(m.SecondsShort(s.Seconds))
	case engine.LoadExperts:
		return m.LoadExperts(format.GB(f.loc, int64(s.MiB)<<20))
	case engine.LoadWarmup:
		if s.Total > 0 {
			return m.LoadWarmupSteps(count())
		}
		return m.LoadWarmup()
	case engine.LoadTensors:
		return m.LoadTensors()
	case engine.LoadOffload:
		return m.LoadOffload(count())
	case engine.LoadKV:
		return m.LoadKV()
	case engine.LoadSlots:
		return m.LoadSlots(strconv.Itoa(s.Total))
	default:
		return m.LoadingText()
	}
}

func stageCaption(c *ui.Context, f *frame, kind engine.LoadStageKind, text string) {
	const height = 18
	ui.Column(c).Key("load-stage").Height(height).Clip().Children(func() {
		line := txt(c, text, 11.5).Key(kind).SingleLine().FixedLineHeight(height).TextColor(f.pal.muted)
		if !f.still {
			line.Transition(ui.ElementTransition{
				Duration: stageSlide, Ease: ui.EaseInOut,
				Enter: &ui.Motion{Y: height, Opacity: 1},
				Exit:  &ui.Motion{Y: -height, Opacity: 1},
			})
		}
	})
}

// Only warm-up steps measure progress. The GPU layer count describes
// placement, not how much of the model has loaded.
func loadBar(c *ui.Context, f *frame, label string, elapsed time.Duration, stage engine.LoadStage) {
	t, rtl, still, start := f.pal, f.rtl, f.still, c.Now()
	if stage.Kind == engine.LoadWarmup && stage.Total > 0 {
		pct := 100 * float64(stage.Done) / float64(stage.Total)
		segments(c, f, 8, 2, func(i int) ui.Color {
			if filled(i, 30, pct) {
				return t.warnBar
			}
			return t.segEmpty
		}).Role(ui.RoleProgress).Label(label).Range(0, float64(stage.Total), float64(stage.Done))
		return
	}
	ui.Box(c).Height(8).Role(ui.RoleProgress).Label(label).Draw(func(pt *ui.Painter, r ui.Rect) {
		center := 14.5
		if !still {
			at := elapsed + pt.Now().Sub(start)
			center = math.Mod(4+30*float64(at%sweepPeriod)/float64(sweepPeriod), 30)
			pt.AnimationFrame()
		}
		paintSegments(pt, r, rtl, 2, func(i int) ui.Color {
			distance := math.Abs(float64(i) - center)
			distance = min(distance, 30-distance)
			return t.segEmpty.Mix(t.warnBar, ui.EaseInOut(max(0, 1-float32(distance)/7)))
		})
	})
}
