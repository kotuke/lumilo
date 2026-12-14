package appicon

import (
	"bytes"
	"image/png"
	"testing"
)

func TestBundlePath(t *testing.T) {
	for exe, want := range map[string]string{
		"/Applications/Lumilo.app/Contents/MacOS/Lumilo": "/Applications/Lumilo.app",
		"/tmp/Lumilo":                               "",
		"/tmp/Lumilo.app/Lumilo":                    "",
		"/tmp/Contents/MacOS/Lumilo":                "",
		"/tmp/Lumilo.app/Contents/Resources/Lumilo": "",
	} {
		if got := bundlePath(exe); got != want {
			t.Errorf("bundlePath(%q) = %q, want %q", exe, got, want)
		}
	}
}

func TestFinderPadding(t *testing.T) {
	data, err := paddedPNG(PNG(Lilac, true))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	n := img.Bounds().Dx()
	for x := range n {
		_, _, _, a := img.At(x, n/2).RGBA()
		if x < n*9/100 || x >= n*91/100 {
			if a != 0 {
				t.Fatalf("expected transparent margin at x=%d", x)
			}
		} else if x > n*11/100 && x < n*89/100 && a == 0 {
			t.Fatalf("missing icon at x=%d", x)
		}
	}
}
