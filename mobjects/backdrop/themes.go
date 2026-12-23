package backdrop

import (
	"image/color"
	"math"
)

// ThemeOrb places a radial ambient light orb using fractional canvas
// coordinates relative to the canvas dimensions (w, h).
type ThemeOrb struct {
	XFrac      float64
	YFrac      float64
	RadiusFrac float64
	Color      color.Color
	Alpha      float64
}

// StudioTheme packages curated H.264-safe dark-mode canvas gradients, radial
// lighting orbs, surface elevation tokens, and semantic accent colors.
type StudioTheme struct {
	Name         string
	TopLeft      color.Color
	BotRight     color.Color
	Pattern      PatternKind
	Spacing      float64
	PatternColor color.Color
	Orbs         []ThemeOrb

	// Semantic card & UI palette tokens matching the canvas.
	SurfaceTop  color.Color
	SurfaceBot  color.Color
	BorderColor color.Color
	TextPrimary color.Color
	TextMuted   color.Color
	Hero        color.Color
	Good        color.Color
	Warn        color.Color
	Danger      color.Color
}

// ThemeMidnightStudio pairs a deep midnight diagonal gradient (#070B14 -> #0E162B)
// with soft Cyan + Indigo radial glow orbs and crisp H.264-safe accents.
var ThemeMidnightStudio = StudioTheme{
	Name:         "Midnight Studio",
	TopLeft:      color.RGBA{0x07, 0x0B, 0x14, 0xFF},
	BotRight:     color.RGBA{0x0E, 0x16, 0x2B, 0xFF},
	Pattern:      PatternDots,
	Spacing:      48,
	PatternColor: color.RGBA{0x94, 0xA3, 0xB8, 0xFF},
	Orbs: []ThemeOrb{
		{XFrac: -0.34, YFrac: 0.32, RadiusFrac: 0.48, Color: color.RGBA{0x22, 0xD3, 0xEE, 0xFF}, Alpha: 0.11},
		{XFrac: 0.36, YFrac: -0.28, RadiusFrac: 0.52, Color: color.RGBA{0x63, 0x66, 0xF1, 0xFF}, Alpha: 0.12},
	},
	SurfaceTop:  color.RGBA{0x14, 0x1E, 0x33, 0xFF},
	SurfaceBot:  color.RGBA{0x0C, 0x13, 0x24, 0xFF},
	BorderColor: color.RGBA{0x33, 0x41, 0x55, 0xFF},
	TextPrimary: color.RGBA{0xF8, 0xFA, 0xFC, 0xFF},
	TextMuted:   color.RGBA{0x94, 0xA3, 0xB8, 0xFF},
	Hero:        color.RGBA{0x22, 0xD3, 0xEE, 0xFF},
	Good:        color.RGBA{0x4A, 0xDE, 0x80, 0xFF},
	Warn:        color.RGBA{0xFB, 0xBF, 0x24, 0xFF},
	Danger:      color.RGBA{0xF8, 0x71, 0x71, 0xFF},
}

// ThemeObsidianEditorial offers a calm GitHub-Dark / 3Blue1Brown-inspired
// matte obsidian wash (#0D1117 -> #161B22) suited for long deep dives.
var ThemeObsidianEditorial = StudioTheme{
	Name:         "Obsidian Editorial",
	TopLeft:      color.RGBA{0x0D, 0x11, 0x17, 0xFF},
	BotRight:     color.RGBA{0x16, 0x1B, 0x22, 0xFF},
	Pattern:      PatternDots,
	Spacing:      56,
	PatternColor: color.RGBA{0x8B, 0x94, 0x9E, 0xFF},
	Orbs: []ThemeOrb{
		{XFrac: -0.32, YFrac: 0.28, RadiusFrac: 0.50, Color: color.RGBA{0x3B, 0x82, 0xF6, 0xFF}, Alpha: 0.09},
		{XFrac: 0.34, YFrac: -0.30, RadiusFrac: 0.46, Color: color.RGBA{0xF5, 0x9E, 0x0B, 0xFF}, Alpha: 0.07},
	},
	SurfaceTop:  color.RGBA{0x1B, 0x21, 0x2B, 0xFF},
	SurfaceBot:  color.RGBA{0x12, 0x17, 0x1F, 0xFF},
	BorderColor: color.RGBA{0x30, 0x36, 0x3D, 0xFF},
	TextPrimary: color.RGBA{0xE6, 0xED, 0xF3, 0xFF},
	TextMuted:   color.RGBA{0x8B, 0x94, 0x9E, 0xFF},
	Hero:        color.RGBA{0x58, 0xA6, 0xFF, 0xFF},
	Good:        color.RGBA{0x3F, 0xB9, 0x50, 0xFF},
	Warn:        color.RGBA{0xD2, 0x99, 0x22, 0xFF},
	Danger:      color.RGBA{0xF8, 0x51, 0x49, 0xFF},
}

// ThemeBlueprintSlate provides an architectural dark-slate blueprint canvas
// (#0F172A -> #1E293B) with a radially faded structural grid.
var ThemeBlueprintSlate = StudioTheme{
	Name:         "Blueprint Slate",
	TopLeft:      color.RGBA{0x0F, 0x17, 0x2A, 0xFF},
	BotRight:     color.RGBA{0x1E, 0x29, 0x3B, 0xFF},
	Pattern:      PatternGrid,
	Spacing:      48,
	PatternColor: color.RGBA{0x94, 0xA3, 0xB8, 0xFF},
	Orbs: []ThemeOrb{
		{XFrac: 0.0, YFrac: 0.25, RadiusFrac: 0.58, Color: color.RGBA{0x38, 0xBD, 0xF8, 0xFF}, Alpha: 0.10},
	},
	SurfaceTop:  color.RGBA{0x1E, 0x29, 0x3B, 0xFF},
	SurfaceBot:  color.RGBA{0x13, 0x1C, 0x2E, 0xFF},
	BorderColor: color.RGBA{0x47, 0x55, 0x69, 0xFF},
	TextPrimary: color.RGBA{0xF8, 0xFA, 0xFC, 0xFF},
	TextMuted:   color.RGBA{0x94, 0xA3, 0xB8, 0xFF},
	Hero:        color.RGBA{0x38, 0xBD, 0xF8, 0xFF},
	Good:        color.RGBA{0x34, 0xD3, 0x99, 0xFF},
	Warn:        color.RGBA{0xFB, 0xBF, 0x24, 0xFF},
	Danger:      color.RGBA{0xFB, 0x71, 0x85, 0xFF},
}

// BuildOrbs materializes the theme's fractional light orbs for canvas size (w, h).
func (t StudioTheme) BuildOrbs(w, h float64) []LightOrb {
	maxDim := math.Max(w, h)
	out := make([]LightOrb, 0, len(t.Orbs))
	for _, o := range t.Orbs {
		out = append(out, LightOrb{
			X:      o.XFrac * w,
			Y:      o.YFrac * h,
			Radius: o.RadiusFrac * maxDim,
			Color:  o.Color,
			Alpha:  o.Alpha,
		})
	}
	return out
}

// NewStudioWithTheme creates a StudioBackdrop configured from th and sized to (w, h).
func NewStudioWithTheme(seed int64, w, h float64, th StudioTheme) *StudioBackdrop {
	b := NewStudio(seed, w, h)
	if th.TopLeft != nil {
		b.topLeftCol = th.TopLeft
	}
	if th.BotRight != nil {
		b.botRightCol = th.BotRight
	}
	if th.PatternColor != nil {
		b.patternCol = th.PatternColor
	}
	b.pattern = th.Pattern
	if th.Spacing > 4 {
		b.spacing = th.Spacing
	}
	b.orbs = th.BuildOrbs(w, h)
	return b
}
