// Package appicon provides the three Lumilo icons in both appearances.
package appicon

import _ "embed"

const (
	Moonlight = "moonlight"
	Lilac     = "lilac"
	Phosphor  = "phosphor"
)

var (
	//go:embed assets/moonlight-light.png
	moonlightLight []byte
	//go:embed assets/moonlight-dark.png
	moonlightDark []byte
	//go:embed assets/lilac-light.png
	lilacLight []byte
	//go:embed assets/lilac-dark.png
	lilacDark []byte
	//go:embed assets/phosphor-light.png
	phosphorLight []byte
	//go:embed assets/phosphor-dark.png
	phosphorDark []byte
)

// Normalize defaults missing or unknown settings to the bundled icon.
func Normalize(name string) string {
	switch name {
	case Lilac, Phosphor:
		return name
	default:
		return Moonlight
	}
}

// PNG returns the shared, read-only Icon Composer export, without Dock margins.
func PNG(name string, dark bool) []byte {
	light, night := moonlightLight, moonlightDark
	switch name {
	case Lilac:
		light, night = lilacLight, lilacDark
	case Phosphor:
		light, night = phosphorLight, phosphorDark
	}
	if dark {
		return night
	}
	return light
}
