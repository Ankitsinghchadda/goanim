package sysviz

import (
	"image/color"

	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/scene"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// The sysviz palette: charcoal surfaces, warm ink, and muted accents
// that stay distinguishable from each other on video.
var (
	Background = color.RGBA{0x1A, 0x1A, 0x1A, 0xFF}
	Panel      = color.RGBA{0x22, 0x26, 0x28, 0xFF}
	PanelDeep  = color.RGBA{0x16, 0x18, 0x1A, 0xFF}
	Border     = color.RGBA{0x55, 0x5A, 0x5C, 0xFF}
	Ink        = color.RGBA{0xE8, 0xE6, 0xE1, 0xFF}
	Muted      = color.RGBA{0x96, 0x96, 0x92, 0xFF}
	Amber      = color.RGBA{0xE2, 0xAE, 0x4A, 0xFF}
	Teal       = color.RGBA{0x5F, 0xAD, 0xA1, 0xFF}
	Green      = color.RGBA{0x7F, 0xC0, 0x7F, 0xFF}
	Blue       = color.RGBA{0x7F, 0xA6, 0xE6, 0xFF}
	Violet     = color.RGBA{0xA9, 0x95, 0xDE, 0xFF}
	Red        = color.RGBA{0xE0, 0x73, 0x66, 0xFF}
	Orange     = color.RGBA{0xD8, 0x8B, 0x58, 0xFF}
	Pink       = color.RGBA{0xCC, 0x96, 0xC8, 0xFF}
)

// ShardColors is a ready-made cycle for numbered partitions.
var ShardColors = []color.RGBA{Teal, Blue, Violet, Pink, Orange}

// SceneStyle is the default style Setup installs: clean strokes, solid
// panel fills, serif labels.
func SceneStyle() style.Style {
	return style.Style{
		Sloppiness:  style.SloppinessArchitect,
		Edges:       style.EdgesRound,
		StrokeWidth: style.StrokeNormal,
		StrokeStyle: style.StrokeSolid,
		StrokeColor: Ink,
		FillStyle:   style.FillSolid,
		FillColor:   Panel,
		FontFamily:  style.FontSerif,
		FontSize:    style.FontMedium,
		Opacity:     style.PFloat(1),
	}
}

// Setup applies the sysviz look to s: background, default style, and the
// serif, sans and mono fonts.
func Setup(s *scene.Scene) {
	s.BgColor = Background
	s.WithDefaultStyle(SceneStyle()).
		WithFont(style.FontSerif, render.DefaultSerif()).
		WithFont(style.FontSans, render.DefaultInter()).
		WithFont(style.FontMono, render.DefaultMono())
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	t = clamp01(t)
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), l(a.A, b.A)}
}

// tint is a dark surface carrying a hint of c, for chips and warnings.
func tint(c color.RGBA, amount float64) color.RGBA { return mix(Panel, c, amount) }

func clamp01(t float64) float64 {
	if t < 0 {
		return 0
	}
	if t > 1 {
		return 1
	}
	return t
}
