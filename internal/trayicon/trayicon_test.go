package trayicon

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kotuke/lumilo/internal/core"
	"github.com/kotuke/lumilo/internal/engine"
	"github.com/kotuke/lumilo/internal/engines/llamacpp"
	"github.com/kotuke/lumilo/internal/engines/splash"
	"github.com/kotuke/lumilo/internal/engines/tensorfold"
)

var phases = []core.Phase{
	core.PhaseStopped, core.PhaseLoading, core.PhaseReady, core.PhaseGenerating,
	core.PhaseReleased, core.PhaseRestoring, core.PhaseError, core.PhaseExternal, core.PhaseUnresponsive,
	core.PhaseStopping, core.PhaseNotInstalled, core.PhaseNoInstaller, core.PhaseInstalling,
	core.PhaseInstallFailed,
}

func view(p core.Phase) core.View {
	return core.View{
		Engine: "Splash", Phase: p,
		Snapshot: engine.Snapshot{MemoryUsed: 17_200_000_000, MemoryLimit: 38_000_000_000},
		Speed:    core.Speed{Current: 41.3},
	}
}

// Every state of every engine draws: right height, sane width,
// transparent corner, and only black ink, as a template image must.
func TestEveryState(t *testing.T) {
	dir := os.Getenv("LUMILO_ICON_DIR")
	for _, name := range []string{"Splash", "llama.cpp"} {
		for _, p := range phases {
			v := view(p)
			v.Engine = name
			data := PNG(For(v))
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			w, h := img.Bounds().Dx(), img.Bounds().Dy()
			if h != height*scale || w < 16*scale || w > maxWidth*scale {
				t.Errorf("%s phase %d: size %dx%d", name, p, w, h)
			}
			if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
				t.Errorf("%s phase %d: corner alpha %d", name, p, a)
			}
			if !blackOnly(img) {
				t.Errorf("%s phase %d: not a template image", name, p)
			}
			if dir != "" {
				file := fmt.Sprintf("%s-%02d.png", strings.ToLower(name), p)
				_ = os.WriteFile(filepath.Join(dir, file), data, 0o644)
			}
		}
	}
}

func blackOnly(img image.Image) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); c.A > 0 && (c.R|c.G|c.B) != 0 {
				return false
			}
		}
	}
	return true
}

func TestStates(t *testing.T) {
	want := func(name string, got, want Icon) {
		t.Helper()
		if got != want {
			t.Errorf("%s: %+v, want %+v", name, got, want)
		}
	}
	v := view(core.PhaseReady)
	want("ready", For(v), Icon{Mark: MarkSpark, Engine: "Splash"})
	want("external", For(view(core.PhaseExternal)), Icon{Mark: MarkSpark, Engine: "Splash"})
	g := view(core.PhaseGenerating)
	want("generating", For(g), Icon{Mark: MarkSpark, Engine: "Splash"})
	g.Speed.Current = 0
	want("generating without speed", For(g), Icon{Mark: MarkSpark, Engine: "Splash"})
	want("loading", For(view(core.PhaseLoading)), Icon{Mark: MarkLoader, Faded: true, Engine: "Splash"})
	want("error", For(view(core.PhaseError)), Icon{Mark: MarkAlert, Engine: "Splash"})
	want("unresponsive", For(view(core.PhaseUnresponsive)), Icon{Mark: MarkAlert, Engine: "Splash"})
	// Weights on their way back look like loading, not like ready or released.
	want("restoring", For(view(core.PhaseRestoring)), Icon{Mark: MarkLoader, Faded: true, Engine: "Splash"})
	if got, want := ToolTip(view(core.PhaseRestoring), "en"), ToolTip(view(core.PhaseLoading), "en"); got != want {
		t.Errorf("restoring tooltip %q, loading %q", got, want)
	}
	want("released", For(view(core.PhaseReleased)), Icon{Mark: MarkPause, Faded: true, Engine: "Splash"})
	want("stopped", For(view(core.PhaseStopped)), Icon{Mark: MarkSpark, Engine: "Splash", Faded: true})
	want("no brew", For(view(core.PhaseNoInstaller)), Icon{Mark: MarkDownload, Faded: true, Engine: "Splash"})
	// A running update overrides any state.
	u := view(core.PhaseReady)
	u.Update = core.UpdateUpdating
	want("updating", For(u), Icon{Mark: MarkLoader, Faded: true, Engine: "Splash"})
	// An available update changes nothing.
	u.Update = core.UpdateAvailable
	want("update available", For(u), Icon{Mark: MarkSpark, Engine: "Splash"})
}

// Changing metrics must leave the icon and the tooltip alone.
func TestPanelMetricsStayOutOfTray(t *testing.T) {
	for _, phase := range []core.Phase{core.PhaseReady, core.PhaseExternal, core.PhaseGenerating} {
		v := view(phase)
		before, tip := PNG(For(v)), ToolTip(v, "en")
		v.Speed.Current, v.Snapshot.MemoryUsed = 0, 0
		if !bytes.Equal(before, PNG(For(v))) || tip != ToolTip(v, "en") {
			t.Errorf("phase %d: metrics changed the menu-bar item", phase)
		}
	}
}

func TestToolTip(t *testing.T) {
	if got := ToolTip(view(core.PhaseGenerating), "en"); got != "Lumilo — Splash Responding" && !strings.HasPrefix(got, "Lumilo — Splash ") {
		t.Errorf("tooltip %q", got)
	}
	tips := map[string]bool{}
	for _, p := range phases {
		tip := ToolTip(view(p), "en")
		if !strings.HasPrefix(tip, "Lumilo — Splash ") || len(tip) <= len("Lumilo — Splash ") {
			t.Errorf("phase %d: %q", p, tip)
		}
		tips[tip] = true
	}
	if len(tips) < 11 {
		t.Errorf("too few distinct tooltips: %d", len(tips))
	}
	u := view(core.PhaseReady)
	u.Update = core.UpdateUpdating
	if ToolTip(u, "en") == ToolTip(view(core.PhaseReady), "en") {
		t.Error("updating must change the tooltip")
	}
}

// Each state has its own look, and identical icons come from the cache.
func TestCacheAndLooks(t *testing.T) {
	ic := For(view(core.PhaseReady))
	a, b := PNG(ic), PNG(ic)
	if &a[0] != &b[0] {
		t.Error("identical icons must come from the cache")
	}
	seen := map[string]Icon{}
	for _, ic := range []Icon{{}, {Faded: true}, {Mark: MarkLoader, Faded: true}, {Mark: MarkPause, Faded: true}, {Mark: MarkAlert}, {Mark: MarkDownload, Faded: true}} {
		if prev, ok := seen[string(PNG(ic))]; ok {
			t.Errorf("%+v looks like %+v", ic, prev)
		}
		seen[string(PNG(ic))] = ic
	}
	if bytes.Equal(Shot(ic, false), Shot(ic, true)) {
		t.Error("shots must differ by theme")
	}
}

func TestBreathing(t *testing.T) {
	ic := For(view(core.PhaseGenerating))
	seen := map[uint8]bool{}
	for i := range BreathSteps {
		seen[Frame(ic, i).Dim] = true
	}
	if Frame(ic, 0).Dim != 0 || Frame(ic, BreathSteps/2).Dim != breathDepth || len(seen) < 4 {
		t.Errorf("frames: %v", seen)
	}
	if Frame(ic, BreathSteps).Dim != Frame(ic, 0).Dim {
		t.Error("cycle must wrap")
	}
	if bytes.Equal(PNG(Frame(ic, 0)), PNG(Frame(ic, BreathSteps/2))) {
		t.Error("a dimmed spark must look different")
	}
	if !Breathing(view(core.PhaseGenerating)) || !Breathing(view(core.PhaseLoading)) || Breathing(view(core.PhaseReady)) {
		t.Error("Breathing must follow the generating and loading phases")
	}
	// A loading mark is faded when still and pulses from full.
	if l := For(view(core.PhaseLoading)); Frame(l, 0).Faded || Frame(l, 0).Dim != 0 {
		t.Errorf("loading frame: %+v", Frame(l, 0))
	}
	if BreathSteps*BreathInterval != 2*time.Second {
		t.Error("cycle must take 2 s")
	}
}

// The mark is centred in the 18 pt height: 1 pt clear above and below.
func TestMarkCentred(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(PNG(Icon{})))
	if err != nil {
		t.Fatal(err)
	}
	first, last := -1, -1
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0x4000 {
				if first < 0 {
					first = y
				}
				last = y
				break
			}
		}
	}
	h := img.Bounds().Dy()
	if top, bottom := first, h-1-last; top < scale || bottom < scale || top-bottom > 1 || bottom-top > 1 {
		t.Errorf("mark rows %d..%d of %d", first, last, h)
	}
}

// With an engine's logo every state still has its own look, the badges
// widen the icon, and the icon stays a template image.
func TestLogoStates(t *testing.T) {
	SetLogo("Square", engine.Logo{Kind: engine.LogoSVG,
		Light: []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect x="2" y="2" width="20" height="20" rx="4"/></svg>`)})
	seen := map[string]core.Phase{}
	plain := 0
	for _, p := range []core.Phase{core.PhaseReady, core.PhaseStopped, core.PhaseReleased, core.PhaseError, core.PhaseNotInstalled} {
		ic := For(view(p))
		ic.Engine = "Square"
		img, err := png.Decode(bytes.NewReader(PNG(ic)))
		if err != nil {
			t.Fatal(err)
		}
		if !blackOnly(img) {
			t.Errorf("phase %d: not a template image", p)
		}
		if prev, ok := seen[string(PNG(ic))]; ok {
			t.Errorf("phase %d looks like phase %d", p, prev)
		}
		seen[string(PNG(ic))] = p
		if p == core.PhaseReady {
			plain = img.Bounds().Dx()
		} else if ic.Mark != MarkSpark && img.Bounds().Dx() <= plain {
			t.Errorf("phase %d: a badge must widen the icon", p)
		}
	}
	l := For(view(core.PhaseLoading))
	l.Engine = "Square"
	if bytes.Equal(PNG(Frame(l, 0)), PNG(l)) {
		t.Error("a pulsing logo must start from full")
	}
}

// A pulsing logo keeps its place: every frame of the loading pulse and the
// full logo of Ready cover the same pixels, so the icon does not jump when
// the pulse comes back to full.
func TestLogoPulseKeepsPlace(t *testing.T) {
	for name, l := range map[string]engine.Logo{
		"Splash": splash.New().Info().Logo, "llama.cpp": llamacpp.New().Info().Logo, "TensorFold": tensorfold.New().Info().Logo,
	} {
		key := "pulse-" + name
		SetLogo(key, l)
		ink := func(ic Icon) image.Rectangle {
			img, err := png.Decode(bytes.NewReader(PNG(ic)))
			if err != nil {
				t.Fatal(err)
			}
			r := image.Rectangle{}
			b := img.Bounds()
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					if _, _, _, a := img.At(x, y).RGBA(); a > 0x0800 {
						r = r.Union(image.Rect(x, y, x+1, y+1))
					}
				}
			}
			return r
		}
		want := ink(Icon{Engine: key})
		loading := Icon{Engine: key, Mark: MarkLoader, Faded: true}
		if got := ink(loading); got != want {
			t.Errorf("%s still loading: ink %v, ready %v", name, got, want)
		}
		for i := range BreathSteps {
			if got := ink(Frame(loading, i)); got != want {
				t.Errorf("%s pulse frame %d: ink %v, ready %v", name, i, got, want)
			}
		}
	}
}

func TestFallbackSpark(t *testing.T) {
	SetLogo("broken", engine.Logo{Kind: engine.LogoSVG, Light: []byte("invalid")})
	plain := PNG(Icon{})
	if !bytes.Equal(plain, PNG(Icon{Engine: "broken"})) {
		t.Fatal("unreadable logo did not fall back to Lumilo")
	}
	img, err := png.Decode(bytes.NewReader(plain))
	if err != nil {
		t.Fatal(err)
	}
	// The new spark is solid across its centre, without the old ring's gap.
	b := img.Bounds()
	for x := b.Dx() / 4; x < 3*b.Dx()/4; x++ {
		if _, _, _, a := img.At(x, b.Dy()/2).RGBA(); a < 0x8000 {
			t.Fatalf("gap in spark at x=%d", x)
		}
	}
	for _, m := range []Mark{MarkPause, MarkAlert, MarkDownload} {
		badged, err := png.Decode(bytes.NewReader(PNG(Icon{Mark: m})))
		if err != nil {
			t.Fatal(err)
		}
		if badged.Bounds().Dx() <= b.Dx() || !blackOnly(badged) {
			t.Errorf("missing or non-template badge for %v", m)
		}
	}
}
