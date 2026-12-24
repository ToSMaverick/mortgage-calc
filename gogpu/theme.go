package main

import (
	"os/exec"
	"runtime"
	"strings"

	"github.com/gogpu/ui/theme"
	"github.com/gogpu/ui/widget"
)

// Palette holds the exact Light Mode or Dark Mode color tokens from
// docs/design-reference.md.
type Palette struct {
	Canvas       widget.Color
	Panel        widget.Color
	Ink          widget.Color
	Muted        widget.Color
	Line         widget.Color
	Tint         widget.Color
	Accent       widget.Color
	Hover        widget.Color
	OnAccent     widget.Color
	Track        widget.Color
	Hero         widget.Color
	HeroText     widget.Color
	HouseOutline widget.Color
	Blue         widget.Color
	Gold         widget.Color
	Purple       widget.Color
	Rose         widget.Color
	Shadow       widget.Color
	ThumbShadow  widget.Color
}

func lightPalette() Palette {
	return Palette{
		Canvas:       widget.Hex(0xF2F6F8),
		Panel:        widget.Hex(0xFFFFFF),
		Ink:          widget.Hex(0x162C38),
		Muted:        widget.Hex(0x506471),
		Line:         widget.Hex(0xDBE4E9),
		Tint:         widget.Hex(0xE6F4F1),
		Accent:       widget.Hex(0x006D62),
		Hover:        widget.Hex(0x00564F),
		OnAccent:     widget.Hex(0xFFFFFF),
		Track:        widget.Hex(0x84939F),
		Hero:         widget.Hex(0x074E4B),
		HeroText:     widget.Hex(0xFFFFFF),
		HouseOutline: widget.Hex(0x90E5D1),
		Blue:         widget.Hex(0x396AC5),
		Gold:         widget.Hex(0xAE670C),
		Purple:       widget.Hex(0x8453B6),
		Rose:         widget.Hex(0xBC4863),
		Shadow:       widget.HexA(0x081E3208),
		ThumbShadow:  widget.HexA(0x081E3233),
	}
}

func darkPalette() Palette {
	return Palette{
		Canvas:       widget.Hex(0x0F1821),
		Panel:        widget.Hex(0x192631),
		Ink:          widget.Hex(0xF0F6FA),
		Muted:        widget.Hex(0xB6C7D2),
		Line:         widget.Hex(0x334551),
		Tint:         widget.Hex(0x213E42),
		Accent:       widget.Hex(0x62E0C6),
		Hover:        widget.Hex(0x91EFDA),
		OnAccent:     widget.Hex(0x092E2C),
		Track:        widget.Hex(0x728798),
		Hero:         widget.Hex(0x105955),
		HeroText:     widget.Hex(0xFFFFFF),
		HouseOutline: widget.Hex(0x90E5D1),
		Blue:         widget.Hex(0x86AFFF),
		Gold:         widget.Hex(0xF3B85E),
		Purple:       widget.Hex(0xC89AFA),
		Rose:         widget.Hex(0xFA91AA),
		Shadow:       widget.HexA(0x00000022),
		ThumbShadow:  widget.HexA(0x00000055),
	}
}

func paletteForMode(dark bool) Palette {
	if dark {
		return darkPalette()
	}
	return lightPalette()
}

func uiThemeForMode(dark bool) *theme.Theme {
	pal := paletteForMode(dark)
	var th *theme.Theme
	if dark {
		th = theme.DefaultDark()
	} else {
		th = theme.DefaultLight()
	}
	th.Colors.Primary = pal.Accent
	th.Colors.PrimaryLight = pal.Hover
	th.Colors.PrimaryDark = pal.Hover
	th.Colors.OnPrimary = pal.OnAccent
	th.Colors.Background = pal.Canvas
	th.Colors.Surface = pal.Panel
	th.Colors.SurfaceVariant = pal.Tint
	th.Colors.OnSurface = pal.Ink
	th.Colors.OnBackground = pal.Ink
	th.Colors.Outline = pal.Line
	th.Colors.Divider = pal.Line
	th.Colors.Shadow = pal.Shadow
	return th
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
