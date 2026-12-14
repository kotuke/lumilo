// Package trayicon draws the active engine’s logo in the menu bar,
// falling back to Lumilo’s spark.
//
// The icon is a template image: black with alpha, so macOS tints it for
// the menu bar's appearance, for a selected item and for Increase
// Contrast, as it does its own icons. States change the mark's shape, not
// its colour.
//
// The icon is drawn by the same package ui as the panel, without a window,
// through ui.Tester. The Tester frame is opaque, so the icon is drawn on
// black and on white and the alpha is recovered from the difference.
package trayicon

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/png"
	"sync"

	"github.com/egoist/mygo/ui"

	"github.com/kotuke/lumilo/internal/engine"
)

// Sizes in points (menu-bar icons are 18 pt tall).
const (
	height   = 18
	maxWidth = logoMaxWidth + 4 // badge and side padding
	faded    = 0.4              // the opacity of a faded mark
)

// scale is the render scale; the README images raise it.
var scale = 2

// Mark is the shape of the app's mark for a state.
type Mark uint8

const (
	MarkSpark Mark = iota
	MarkLoader
	MarkPause
	MarkAlert
	MarkDownload
)

// Icon is everything the icon shows. It is comparable and used as the
// cache key.
type Icon struct {
	Mark Mark
	// Faded dims the mark while the engine is idle or loading.
	Faded bool
	// Engine names the engine whose logo (SetLogo) is the mark; empty, or
	// a logo that cannot be read, draws Lumilo's spark.
	Engine string
	// Dim controls the breathing animation, in percent.
	Dim uint8
}

// The silhouette shared by the three App Icon variants, without their
// background, glow or gradients. Use the same badges as the engine logos.
//
//go:embed spark.svg
var sparkSVG []byte

var fallbackLogo = sync.OnceValue(func() *logoMark {
	return logoMask(engine.Logo{Kind: engine.LogoSVG, Light: sparkSVG})
})

// cache keeps encoded icons by content, so the same state is drawn once.
var cache = struct {
	sync.Mutex
	m map[Icon][]byte
}{m: map[Icon][]byte{}}

const cacheMax = 256

// PNG returns the icon as a template PNG at @2x: black with alpha, 36
// pixels tall, as wide as its content. Identical icons are drawn once.
func PNG(ic Icon) []byte {
	cache.Lock()
	b, ok := cache.m[ic]
	cache.Unlock()
	if ok {
		return b
	}
	b = encode(draw(ic))

	cache.Lock()
	if len(cache.m) >= cacheMax {
		clear(cache.m)
	}
	cache.m[ic] = b
	cache.Unlock()
	return b
}

// Shot returns the icon as macOS shows the template in a light or a dark
// menu bar: in the label colour, black or white at 85 %. For the README
// and the demo, which have no menu bar to tint it.
func Shot(ic Icon, dark bool) []byte {
	img := draw(ic)
	var v uint8
	if dark {
		v = 255
	}
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2] = v, v, v
		img.Pix[i+3] = uint8(int(img.Pix[i+3]) * 85 / 100)
	}
	return encode(img)
}

func draw(ic Icon) *image.NRGBA {
	img := unmatte(render(ic, ui.RGB(0, 0, 0)), render(ic, ui.RGB(255, 255, 255)))
	return img.SubImage(image.Rect(0, 0, contentWidth(img), img.Bounds().Dy())).(*image.NRGBA)
}

func encode(img *image.NRGBA) []byte {
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func render(ic Icon, bg ui.Color) *image.RGBA {
	logo := logoFor(ic.Engine)
	opacity := 1 - float32(ic.Dim)/100
	if ic.Faded {
		opacity = faded
	}
	if logo == nil {
		logo = fallbackLogo()
		// Keep a still loader distinct from the stopped spark with Reduce Motion.
		if ic.Mark == MarkLoader && ic.Faded {
			opacity = 0.63
		}
	}
	bm, w, h, fade := logo.image(ic.Mark, opacity)
	view := func(c *ui.Context) {
		ui.Row(c).Direction(ui.LeftToRight).Fill().Background(bg).
			AlignItems(ui.Center).PaddingX(1).Children(func() {
			img := ui.Image(c, bm).Size(w, h)
			if fade < 1 {
				img.Opacity(fade)
			}
		})
	}
	t := ui.NewTester(view, maxWidth, height)
	t.SetScale(float32(scale))
	t.Frame()
	return t.Image()
}

// unmatte recovers colour and alpha: where the frames on black and white
// agree a pixel is opaque, where they differ by 255 it is transparent.
func unmatte(b, w *image.RGBA) *image.NRGBA {
	r := b.Bounds()
	out := image.NewNRGBA(r)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			pb, pw := b.RGBAAt(x, y), w.RGBAAt(x, y)
			d := (int(pw.R) - int(pb.R) + int(pw.G) - int(pb.G) + int(pw.B) - int(pb.B)) / 3
			a := clamp(255 - d)
			if a == 0 {
				continue
			}
			c := func(v uint8) uint8 { return uint8(clamp(int(v) * 255 / a)) }
			out.SetNRGBA(x, y, color.NRGBA{R: c(pb.R), G: c(pb.G), B: c(pb.B), A: uint8(a)})
		}
	}
	return out
}

// contentWidth is the width up to the last opaque column plus one point,
// rounded up to a whole point.
func contentWidth(img *image.NRGBA) int {
	r := img.Bounds()
	w := 0
	for x := r.Min.X; x < r.Max.X; x++ {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			if img.NRGBAAt(x, y).A > 0 {
				w = x + 1
				break
			}
		}
	}
	w += scale
	if w%scale != 0 {
		w += scale - w%scale
	}
	return min(w, r.Dx())
}

func clamp(v int) int { return max(0, min(255, v)) }
