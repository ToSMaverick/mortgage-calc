package main

import (
	"image/color"
	"math"
	"os/exec"
	"runtime"
	"strings"
)

// Palette holds the exact Light Mode or Dark Mode color tokens from
// docs/design-reference.md.
type Palette struct {
	Canvas       color.NRGBA
	Panel        color.NRGBA
	Ink          color.NRGBA
	Muted        color.NRGBA
	Line         color.NRGBA
	Tint         color.NRGBA
	Accent       color.NRGBA
	Hover        color.NRGBA
	OnAccent     color.NRGBA
	Track        color.NRGBA
	Hero         color.NRGBA
	HeroText     color.NRGBA
	HouseOutline color.NRGBA
	Blue         color.NRGBA
	Gold         color.NRGBA
	Purple       color.NRGBA
	Rose         color.NRGBA
	Shadow       color.NRGBA
	ThumbShadow  color.NRGBA
}

func lightPalette() Palette {
	return Palette{
		Canvas:       color.NRGBA{R: 0xF2, G: 0xF6, B: 0xF8, A: 0xFF},
		Panel:        color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF},
		Ink:          color.NRGBA{R: 0x16, G: 0x2C, B: 0x38, A: 0xFF},
		Muted:        color.NRGBA{R: 0x50, G: 0x64, B: 0x71, A: 0xFF},
		Line:         color.NRGBA{R: 0xDB, G: 0xE4, B: 0xE9, A: 0xFF},
		Tint:         color.NRGBA{R: 0xE6, G: 0xF4, B: 0xF1, A: 0xFF},
		Accent:       color.NRGBA{R: 0x00, G: 0x6D, B: 0x62, A: 0xFF},
		Hover:        color.NRGBA{R: 0x00, G: 0x56, B: 0x4F, A: 0xFF},
		OnAccent:     color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF},
		Track:        color.NRGBA{R: 0x84, G: 0x93, B: 0x9F, A: 0xFF},
		Hero:         color.NRGBA{R: 0x07, G: 0x4E, B: 0x4B, A: 0xFF},
		HeroText:     color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF},
		HouseOutline: color.NRGBA{R: 0x90, G: 0xE5, B: 0xD1, A: 0xFF},
		Blue:         color.NRGBA{R: 0x39, G: 0x6A, B: 0xC5, A: 0xFF},
		Gold:         color.NRGBA{R: 0xAE, G: 0x67, B: 0x0C, A: 0xFF},
		Purple:       color.NRGBA{R: 0x84, G: 0x53, B: 0xB6, A: 0xFF},
		Rose:         color.NRGBA{R: 0xBC, G: 0x48, B: 0x63, A: 0xFF},
		Shadow:       color.NRGBA{R: 0x08, G: 0x1E, B: 0x32, A: 0x0E},
		ThumbShadow:  color.NRGBA{R: 0x08, G: 0x1E, B: 0x32, A: 0x33},
	}
}

func darkPalette() Palette {
	return Palette{
		Canvas:       color.NRGBA{R: 0x0F, G: 0x18, B: 0x21, A: 0xFF},
		Panel:        color.NRGBA{R: 0x19, G: 0x26, B: 0x31, A: 0xFF},
		Ink:          color.NRGBA{R: 0xF0, G: 0xF6, B: 0xFA, A: 0xFF},
		Muted:        color.NRGBA{R: 0xB6, G: 0xC7, B: 0xD2, A: 0xFF},
		Line:         color.NRGBA{R: 0x33, G: 0x45, B: 0x51, A: 0xFF},
		Tint:         color.NRGBA{R: 0x21, G: 0x3E, B: 0x42, A: 0xFF},
		Accent:       color.NRGBA{R: 0x62, G: 0xE0, B: 0xC6, A: 0xFF},
		Hover:        color.NRGBA{R: 0x91, G: 0xEF, B: 0xDA, A: 0xFF},
		OnAccent:     color.NRGBA{R: 0x09, G: 0x2E, B: 0x2C, A: 0xFF},
		Track:        color.NRGBA{R: 0x72, G: 0x87, B: 0x98, A: 0xFF},
		Hero:         color.NRGBA{R: 0x10, G: 0x59, B: 0x55, A: 0xFF},
		HeroText:     color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF},
		HouseOutline: color.NRGBA{R: 0x90, G: 0xE5, B: 0xD1, A: 0xFF},
		Blue:         color.NRGBA{R: 0x86, G: 0xAF, B: 0xFF, A: 0xFF},
		Gold:         color.NRGBA{R: 0xF3, G: 0xB8, B: 0x5E, A: 0xFF},
		Purple:       color.NRGBA{R: 0xC8, G: 0x9A, B: 0xFA, A: 0xFF},
		Rose:         color.NRGBA{R: 0xFA, G: 0x91, B: 0xAA, A: 0xFF},
		Shadow:       color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x28},
		ThumbShadow:  color.NRGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x55},
	}
}

func paletteForMode(dark bool) Palette {
	if dark {
		return darkPalette()
	}
	return lightPalette()
}

// detectSystemDark checks macOS system appearance via `defaults` without
// external dependencies. Returns false on unsupported platforms or Light Mode.
func detectSystemDark() bool {
	if runtime.GOOS != "darwin" {
		return false
	}
	out, err := exec.Command("defaults", "read", "-g", "AppleInterfaceStyle").Output()
	if err != nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(string(out)), "Dark")
}

func relativeLuminance(c color.NRGBA) float64 {
	linearize := func(v uint8) float64 {
		s := float64(v) / 255.0
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linearize(c.R) + 0.7152*linearize(c.G) + 0.0722*linearize(c.B)
}

func contrastRatio(fg, bg color.NRGBA) float64 {
	l1 := relativeLuminance(fg)
	l2 := relativeLuminance(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}
