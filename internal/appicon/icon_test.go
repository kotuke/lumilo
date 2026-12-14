package appicon

import (
	"bytes"
	"crypto/sha256"
	"image/png"
	"testing"
)

func TestIcons(t *testing.T) {
	seen := map[[32]byte]bool{}
	for _, name := range []string{Moonlight, Lilac, Phosphor} {
		if Normalize(name) != name {
			t.Errorf("selection %q not preserved", name)
		}
		for _, dark := range []bool{false, true} {
			data := PNG(name, dark)
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			if img.Bounds().Dx() != 512 || img.Bounds().Dy() != 512 {
				t.Errorf("%s dark=%v: unexpected bounds %v", name, dark, img.Bounds())
			}
			hash := sha256.Sum256(data)
			if seen[hash] {
				t.Errorf("%s dark=%v: duplicate icon", name, dark)
			}
			seen[hash] = true
		}
	}
	for _, name := range []string{"", "unknown"} {
		if Normalize(name) != Moonlight || !bytes.Equal(PNG(name, false), PNG(Moonlight, false)) {
			t.Errorf("%q should use Moonlight", name)
		}
	}
}
