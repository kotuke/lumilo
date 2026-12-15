package trayicon

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/egoist/mygo/ui"
)

// logoSize is the side, in pixels, of the square the logo is read at;
// logoHeight and logoMaxWidth bound it in the icon, in points.
const (
	logoSize     = 256
	logoHeight   = 15.5
	logoMaxWidth = 26
)

// logoMark is the spark as a template mask and its aspect ratio.
type logoMark struct {
	bitmap *ui.Bitmap
	aspect float32 // width / height
}

// size is the mark's size in the icon: as tall as logoHeight, unless that
// makes it wider than logoMaxWidth.
func (l *logoMark) size() (w, h float32) {
	w, h = logoHeight*l.aspect, logoHeight
	if w > logoMaxWidth {
		w, h = logoMaxWidth, logoMaxWidth/l.aspect
	}
	return w, h
}

var spark = sync.OnceValue(func() *logoMark {
	svg := ui.MustParseSVG(sparkSVG)
	draw := func(bg ui.Color) *image.RGBA {
		t := ui.NewTester(func(c *ui.Context) {
			ui.Row(c).Fill().Background(bg).Children(func() {
				ui.Image(c, svg).Size(logoSize, logoSize)
			})
		}, logoSize, logoSize)
		t.Frame()
		return t.Image()
	}
	img := unmatte(draw(ui.RGB(0, 0, 0)), draw(ui.RGB(255, 255, 255)))

	// Crop to the visible shape before fitting it into the menu bar.
	b := image.Rectangle{}
	for y := 0; y < logoSize; y++ {
		for x := 0; x < logoSize; x++ {
			if img.NRGBAAt(x, y).A > 24 {
				b = b.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if b.Empty() {
		panic("empty Syntha spark")
	}
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			out.SetNRGBA(x, y, color.NRGBA{A: img.NRGBAAt(b.Min.X+x, b.Min.Y+y).A})
		}
	}
	return &logoMark{ui.NewBitmap(out), float32(b.Dx()) / float32(b.Dy())}
})

// The badge in the logo's bottom right corner, in points: a disc with the
// state's glyph cut out of it, and a gap cut out of the logo around it, as
// macOS draws badges on its own template icons.
const (
	badgeRadius = 4.0
	badgeGap    = 1.3
	badgeInset  = 2.5 // from the logo's right edge to the disc's centre
	badgeOut    = badgeRadius - badgeInset
	badgeK      = 12 // pixels per point of a composed mark
)

// badgeGlyph is the glyph cut out of the badge for a state, centred on 0, 0.
var badgeGlyph = map[Mark]string{
	MarkPause:    "M-1.1 -1.8v3.6M1.1 -1.8v3.6",        // pause: weights released
	MarkAlert:    "M0 -2.1v2.4M0 1.7v.01",              // !
	MarkDownload: "M0 -2.2v3.9M-1.7 0l1.7 1.8l1.7-1.8", // download
}

// composed keeps a logo with a state's badge and opacity, drawn once.
var composed = struct {
	sync.Mutex
	m map[composedKey]*ui.Bitmap
}{m: map[composedKey]*ui.Bitmap{}}

type composedKey struct {
	logo    *logoMark
	mark    Mark
	opacity uint8 // percent
}

// image is the logo for the mark m and its size in points. A mark
// without a badge is the logo itself, which the icon fades with the
// element's opacity: the same pixels at every step of a pulse, so the logo
// does not move when it comes back to full. A mark with a badge is the
// logo at opacity (0 to 1) with the badge, composed once.
func (l *logoMark) image(m Mark, opacity float32) (bm *ui.Bitmap, w, h float32, fade float32) {
	w, h = l.size()
	glyph, badged := badgeGlyph[m]
	if !badged {
		return l.bitmap, w, h, opacity
	}
	cw := w + badgeOut
	k := composedKey{l, m, uint8(math.Round(float64(opacity) * 100))}
	composed.Lock()
	defer composed.Unlock()
	if bm, ok := composed.m[k]; ok {
		return bm, cw, h, 1
	}
	px := func(pt float32) int { return int(math.Ceil(float64(pt * badgeK))) }
	W, H := px(cw), px(h)
	layer := func(view func(c *ui.Context)) *image.NRGBA {
		draw := func(bg ui.Color) *image.RGBA {
			t := ui.NewTester(func(c *ui.Context) {
				ui.Row(c).Fill().Background(bg).Children(func() { view(c) })
			}, W, H)
			t.Frame()
			return t.Image()
		}
		return unmatte(draw(ui.RGB(0, 0, 0)), draw(ui.RGB(255, 255, 255)))
	}
	logo := layer(func(c *ui.Context) {
		ui.Image(c, l.bitmap).Size(w*badgeK, h*badgeK).Opacity(opacity)
	})
	out := image.NewNRGBA(image.Rect(0, 0, W, H))
	copy(out.Pix, logo.Pix)
	cx, cy := w-badgeInset, h-badgeRadius
	svg := func(body string) *ui.SVG {
		return ui.MustParseSVG(fmt.Appendf(nil, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %g %g">%s</svg>`, cw, h, body))
	}
	disc := fmt.Sprintf(`<circle cx="%g" cy="%g" r="%g" fill="#000"/>`, cx, cy, badgeRadius)
	gap := fmt.Sprintf(`<circle cx="%g" cy="%g" r="%g" fill="#000"/>`, cx, cy, badgeRadius+badgeGap)
	cut := fmt.Sprintf(`<path transform="translate(%g %g)" d="%s" fill="none" stroke="#000" stroke-width="1.1" `+
		`stroke-linecap="round" stroke-linejoin="round"/>`, cx, cy, glyph)
	full := func(body string) *image.NRGBA {
		s := svg(body)
		return layer(func(c *ui.Context) { ui.Icon(c, s).Size(cw*badgeK, h*badgeK) })
	}
	gapA, discA, cutA := full(gap), full(disc), full(cut)
	for i := 3; i < len(out.Pix); i += 4 {
		a := int(out.Pix[i]) * (255 - int(gapA.Pix[i])) / 255
		b := int(discA.Pix[i]) * (255 - int(cutA.Pix[i])) / 255
		out.Pix[i] = uint8(max(a, b))
	}
	for i := 0; i < len(out.Pix); i += 4 {
		out.Pix[i], out.Pix[i+1], out.Pix[i+2] = 0, 0, 0
	}
	bm = ui.NewBitmap(out)
	composed.m[k] = bm
	return bm, cw, h, 1
}
