package panel

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kotuke/lumilo/internal/core"
	"github.com/kotuke/lumilo/internal/format"
)

// Speed card.
func (p *Panel) speedCard(c *ui.Context, f *frame, s *mainState) {
	t, m, v := f.pal, f.m, p.view
	sp := v.Speed
	// The point of the request in progress needs counters that grow while it
	// runs (Caps.LiveSpeed); without them the chart waits for its end.
	generating := v.Phase == core.PhaseGenerating && v.Caps.LiveSpeed
	// A foreign server may have answered before Lumilo saw it: its counters
	// say so, and "No requests yet" would be false.
	answered := v.Phase == core.PhaseExternal && v.Snapshot.Completed > 0
	if len(sp.History) == 0 && !generating && !answered {
		// No request has finished: there is nothing to average or draw. The
		// card is a title and one muted line until the first answer; the
		// first generation brings the full card with its live point.
		p.hoverBar, p.barSel = -1, -1
		card(c, f, 4).Children(func() {
			txt(c, m.SpeedTitle(), 12.5).FontWeight(600)
			txt(c, m.SpeedEmpty(), 11.5).TextColor(t.muted).LineHeight(1.4)
			if v.Phase == core.PhaseReleased || (v.Phase == core.PhaseExternal && v.Snapshot.Released) {
				txt(c, m.LoadsOnFirst(), 11.5).TextColor(t.muted)
			}
		})
		return
	}
	series := append([]float64(nil), sp.History...)
	current := -1
	if generating {
		// Between the probes that time it (a long prompt read, a burst of a
		// draft model) the request has no speed: the point and the number keep
		// the last one, as the menu-bar icon does.
		cur := sp.Current
		if cur > 0 {
			p.liveLast = cur
		} else if v.Snapshot.Active > 0 {
			cur = p.liveLast
		}
		series = append(series, cur)
		current = len(series) - 1
	}
	if len(series) > 20 {
		current -= len(series) - 20
		series = series[len(series)-20:]
	}
	// Between two requests of an agent the server is ready for a moment:
	// the live speed keeps the request that just ended, its point now the
	// last of the history, until the next one starts or liveHold passes,
	// instead of falling back to the average and coming back.
	switch {
	case generating:
		p.liveUntil = f.now.Add(liveHold)
	case v.Caps.LiveSpeed && v.Phase == core.PhaseReady && len(series) > 0 && f.now.Before(p.liveUntil):
		current = len(series) - 1
		c.After(p.liveUntil.Sub(f.now))
	case v.Phase != core.PhaseReady:
		p.liveUntil = time.Time{} // stopped, unloaded: the next start shows no old request
	}
	dim := v.Phase == core.PhaseReleased || (v.Phase == core.PhaseExternal && v.Snapshot.Released)
	n := len(series)
	if p.barSel >= n {
		p.barSel = -1
	}
	if p.hoverBar >= n {
		p.hoverBar = -1
	}
	isCur := func(i int) bool { return i == current }
	tps := func(x float64) string { return format.TokPerSec(f.loc, x) }
	// The card is clipped to its corners: the chart runs under its edges
	// and is its bottom.
	el := card(c, f, 6).Key("speed-card").Clip()
	// While a request runs, the card leads with its live speed and the
	// average beside it. The speed and its point follow the probes with a
	// slow spring (liveSpring), so they glide through the second between
	// two probes rather than step at each; at once with Reduce Motion. The
	// live speed is a whole number, as in the menu bar: its tenths only
	// flicker.
	live := 0.0
	if current >= 0 {
		series[current] = float64(el.Spring("live", float32(series[current]), liveSpring))
		live = series[current]
	}
	tpsLive := func(x float64) string { return m.SpeedTps(format.Number(f.loc, x, 0)) }
	barText := func(i int) string {
		if isCur(i) {
			return m.HoverCur() + " " + tpsLive(series[i])
		}
		return m.HoverReq() + " " + tps(series[i])
	}

	el.Children(func() {
		ui.Row(c).Gap(6).Children(func() {
			txt(c, m.SpeedTitle(), 12.5).FontWeight(600).Grow(1)
			if generating && v.Snapshot.Queued > 0 {
				txt(c, m.Queue(v.Snapshot.Queued), 11).FontWeight(600).TextColor(t.warnText).Background(t.warnBg).
					Radius(999).Padding(3, 8).NoWrap()
			}
		})
		// The speed on the start side, what it is made of on the end side:
		// the time to the first token and the reading of the prompt, or,
		// while the model sleeps, when the last request was. Under the
		// pointer, the end side tells the request it points at.
		ui.Row(c).Wrap().AlignItems(ui.End).GapX(8).GapY(2).Children(func() {
			ui.Column(c).Gap(1).Grow(1).Children(func() {
				if live > 0 {
					txt(c, tpsLive(live), 20).FontWeight(650).TextColor(t.okText).FontFeatures("tnum").NoWrap()
					note := m.LiveNote()
					if sp.Average > 0 {
						note = m.LiveAvg(format.Number(f.loc, sp.Average, 0))
					}
					txt(c, note, 11.5).TextColor(t.muted).NoWrap()
				} else {
					avg := "—"
					if sp.Average > 0 {
						avg = tps(sp.Average)
					}
					txt(c, avg, 20).FontWeight(650).FontFeatures("tnum").NoWrap()
					txt(c, m.AvgNote(), 11.5).TextColor(t.muted).NoWrap()
				}
			})
			ui.Column(c).Gap(1).AlignItems(ui.End).Children(func() {
				if h := p.hoverBar; h >= 0 && h < n {
					col := t.focus
					if isCur(h) {
						col = t.okText
					}
					txt(c, barText(h), 11.5).FontWeight(600).TextColor(col).FontFeatures("tnum").NoWrap()
					return
				}
				if dim {
					if !sp.LastRequest.IsZero() {
						txt(c, m.LastReq(format.Duration(f.loc, f.now.Sub(sp.LastRequest))), 11.5).TextColor(t.muted).NoWrap()
					}
					txt(c, m.LoadsOnFirst(), 11.5).TextColor(t.muted).NoWrap()
					return
				}
				metric := func(label, value string) {
					ui.Row(c).AlignItems(ui.Baseline).Gap(4).Children(func() {
						txt(c, label, 11.5).TextColor(t.muted).NoWrap()
						txt(c, value, 11.5).FontWeight(600).FontFeatures("tnum").NoWrap()
					})
				}
				if sp.FirstToken > 0 {
					metric(m.FirstTokenLabel(), m.SecondsShort(format.Seconds(sp.FirstToken)))
				}
				if sp.Read > 0 {
					metric(m.ReadLabel(), tps(sp.Read))
				}
			})
		})
		p.chart(c, f, series, current, dim, sp.Average, barText)
	})
}

// liveHold keeps the live speed visible while an agent runs tools between answers.
const liveHold = 15 * time.Second

// liveSpring covers most of a speed change in the second until the next probe.
var liveSpring = ui.SpringOptions{Duration: 2 * time.Second}

// chartRange is the speeds the chart's bottom and top stand for. The
// chart starts below the slowest request, not at zero, so that requests
// of close speeds differ at a glance: of requests from 30 to 45 tok/s, the
// slowest stands at a third of the height. The range spans at least half
// the top speed, so that requests of about one speed do not read as wild
// swings; both ends are multiples of 5 tok/s, so they hold still while
// the speeds change a little.
func chartRange(series []float64) (lo, hi float64) {
	if len(series) == 0 {
		return 0, 50
	}
	lo, hi = series[0], series[0]
	for _, x := range series {
		lo, hi = min(lo, x), max(hi, x)
	}
	hi = max(5, math.Ceil(hi*1.05/5)*5)
	lo = min(lo-(hi-lo)/2, hi/2)
	return max(0, math.Floor(lo/5)*5), hi
}

// chartHeight is the height of the chart, which is the card's bottom.
const chartHeight = 52

// chart is the speed chart: the last 20 requests as a smoothed line over
// a light fill, with a dashed line at avg (none when 0) and a point at
// the request in progress. It runs under the card's sides and bottom,
// which clip it. It reads left to right in every language, and so do its
// keys. Each request has a cell of the chart's width under the line: the
// pointer or the focus on it marks its point and says its speed.
func (p *Panel) chart(c *ui.Context, f *frame, series []float64, current int, dim bool, avg float64, barText func(int) string) {
	t, m := f.pal, f.m
	n := len(series)
	hover := -1
	group := ui.Row(c).Key("speed-chart").Direction(ui.LeftToRight).Height(chartHeight).
		Margin(2, -12, -10, -12).Role(ui.RoleGroup)
	// The range glides as the live point does, so a new slowest or fastest
	// request rescales the line smoothly.
	lo, hi := chartRange(series)
	lo = float64(group.Spring("lo", float32(lo), liveSpring))
	hi = float64(group.Spring("hi", float32(hi), liveSpring))
	if n > 0 {
		lo, hi := series[0], series[0]
		for _, x := range series {
			lo, hi = min(lo, x), max(hi, x)
		}
		group.Label(m.ChartLabel(n, format.Number(f.loc, lo, 1), format.TokPerSec(f.loc, hi)))
	}
	line := t.barHi
	if dim {
		line = t.barLo
	}
	group.Draw(func(pt *ui.Painter, r ui.Rect) {
		drawSpeedLine(pt, r, speedLine{
			series: series, current: current, hover: hover, lo: lo, hi: hi, avg: avg,
			line: line, dash: t.dash, live: t.ok, mark: t.focus, ring: t.card,
		})
	})
	sel := p.barSel
	if sel < 0 {
		sel = n - 1
	}
	group.Children(func() {
		for i := range 20 - n {
			ui.Box(c).Key(-1 - i).Grow(1).Basis(0).Height(chartHeight)
		}
		for i := range series {
			cell := ui.Box(c).Key(i).Grow(1).Basis(0).Height(chartHeight).Bind(&p.bars[i]).Label(barText(i)).FocusRing(false)
			if i == sel {
				cell.Focusable()
				move := func(to int) func() {
					return func() {
						to = max(0, min(n-1, to))
						p.barSel, p.hoverBar, p.barFocus = to, to, true
					}
				}
				cell.OnShortcut(0, ui.KeyLeft, move(i-1)).OnShortcut(0, ui.KeyRight, move(i+1)).
					OnShortcut(0, ui.KeyHome, move(0)).OnShortcut(0, ui.KeyEnd, move(n-1))
			}
			if cell.Hovered() || cell.Focused() {
				hover = i
			}
		}
	})
	if p.barFocus && !p.measured && sel >= 0 && sel < n {
		p.barFocus = false
		p.bars[sel].Focus(c)
	}
	if hover != p.hoverBar && !p.measured {
		p.hoverBar = hover
		c.AnimationFrame()
	}
}

// speedLine is what drawSpeedLine draws: the speeds, the request in
// progress (-1: none) and the one under the pointer (-1: none), the
// speeds the chart's bottom and top stand for, the average (0: none) and
// the colours.
type speedLine struct {
	series                 []float64
	current, hover         int
	lo, hi, avg            float64
	line, dash, live, mark ui.Color
	ring                   ui.Color
}

// drawSpeedLine draws the chart in r. Request i of n stands at the middle
// of the (20-n+i)th of 20 cells, as its cell for the pointer does. A full
// chart starts at the left edge; the line ends at the right edge, except
// at a request in progress, whose point stops it a cell's half short.
func drawSpeedLine(pt *ui.Painter, r ui.Rect, s speedLine) {
	n := len(s.series)
	if n == 0 || s.hi <= s.lo {
		return
	}
	// 6 DIP above the line keep the point whole, 2 below it the fill.
	top, bottom := r.Y+6, r.Y+r.H-2
	y := func(v float64) float32 {
		f := float32((v - s.lo) / (s.hi - s.lo))
		return min(bottom, max(r.Y+2, bottom-f*(bottom-top)))
	}
	step := r.W / 20
	xs := make([]float32, n)
	ys := make([]float32, n)
	for i, v := range s.series {
		xs[i] = r.X + (float32(20-n+i)+0.5)*step
		ys[i] = y(v)
	}
	right := r.X + r.W
	first := xs[0]
	if n == 20 {
		first = r.X
	}
	// trace runs the line from its start to its end, through every
	// request, as a Catmull-Rom spline: smooth, and through each point.
	trace := func(path *ui.Path) {
		path.MoveTo(first, ys[0]).LineTo(xs[0], ys[0])
		for i := range n - 1 {
			p0, p3 := max(i-1, 0), min(i+2, n-1)
			c1x, c1y := xs[i]+(xs[i+1]-xs[p0])/6, ys[i]+(ys[i+1]-ys[p0])/6
			c2x, c2y := xs[i+1]-(xs[p3]-xs[i])/6, ys[i+1]-(ys[p3]-ys[i])/6
			path.CubeTo(c1x, min(bottom, max(r.Y+2, c1y)), c2x, min(bottom, max(r.Y+2, c2y)), xs[i+1], ys[i+1])
		}
	}
	var fill ui.Path
	trace(&fill)
	fill.LineTo(right, ys[n-1]).LineTo(right, r.Y+r.H).LineTo(first, r.Y+r.H).Close()
	pt.FillPath(&fill, s.line.Alpha(0.1))
	if s.avg > 0 {
		ay := float32(math.Round(float64(y(s.avg))))
		for x := r.X; x < right; x += 6 {
			pt.Fill(ui.Rect{X: x, Y: ay, W: min(3, right-x), H: 1}, s.dash, 0)
		}
	}
	var stroke ui.Path
	trace(&stroke)
	if s.current != n-1 {
		stroke.LineTo(right, ys[n-1])
	}
	pt.StrokePath(&stroke, 1.6, s.line)
	dot := func(i int, col ui.Color) {
		var ring, core ui.Path
		pt.FillPath(ring.Circle(xs[i], ys[i], 5.1), s.ring)
		pt.FillPath(core.Circle(xs[i], ys[i], 3.6), col)
	}
	if h := s.hover; h >= 0 && h < n {
		pt.Fill(ui.Rect{X: float32(math.Round(float64(xs[h]))) - 0.5, Y: r.Y, W: 1, H: r.H}, s.mark.Alpha(0.6), 0)
		if h != s.current {
			dot(h, s.mark)
		}
	}
	if s.current >= 0 && s.current < n {
		dot(s.current, s.live)
	}
}
