package sysviz

import (
	"image/color"
	"math"

	"github.com/ankitsinghchadda/goanim/core/geometry"
)

// Glyph names a small vector pictogram. Glyphs appear inside phones,
// panels and databases, or stand alone through NewIcon.
type Glyph uint8

const (
	GlyphNone Glyph = iota
	GlyphPizza
	GlyphSushi
	GlyphTaco
	GlyphRamen
	GlyphKey
	GlyphEnvelope
	GlyphTicket
	GlyphLock
	GlyphBolt
	GlyphGlobe
	GlyphCheck
	GlyphCross
	GlyphClock
	GlyphCrown
	GlyphLink
	GlyphPhoto
	GlyphCutlery
	GlyphBulb
	GlyphStar
	GlyphCamera
	GlyphBell
	GlyphUsers
	GlyphScales
	GlyphChart
	GlyphServer
	GlyphPhone
	glyphEnd
)

// Icon is a standalone Glyph with an optional caption.
type Icon struct {
	Base[Icon]
	glyph Glyph
	color color.RGBA
	label string
}

// NewIcon constructs a glyph drawn at size units across.
func NewIcon(seed int64, g Glyph, size float64) *Icon {
	i := &Icon{glyph: g, color: Ink}
	i.init(i, seed, size, size, func(p *pen) {
		drawGlyph(p, i.glyph, 0, 0, i.w, i.color)
		p.caption(i.label, -i.h/2-18)
	})
	return i
}

// WithColor sets the line color. Food glyphs keep their own colors.
func (i *Icon) WithColor(c color.RGBA) *Icon { i.color = c; return i }

// WithLabel puts a caption under the icon.
func (i *Icon) WithLabel(s string) *Icon { i.label = s; return i }

var (
	crust  = color.RGBA{0xC9, 0x86, 0x4A, 0xFF}
	cheese = color.RGBA{0xF0, 0xC4, 0x5E, 0xFF}
	sauce  = color.RGBA{0xC9, 0x4F, 0x3F, 0xFF}
	rice   = color.RGBA{0xF2, 0xEE, 0xE4, 0xFF}
	salmon = color.RGBA{0xEE, 0x8A, 0x63, 0xFF}
	leaf   = color.RGBA{0x7F, 0xB0, 0x5E, 0xFF}
)

// drawGlyph draws g centered at (x, y), size units across.
func drawGlyph(p *pen, g Glyph, x, y, size float64, c color.RGBA) {
	u := size / 100
	w := math.Max(1.4, 6*u)
	X := func(v float64) float64 { return x + v*u }
	Y := func(v float64) float64 { return y + v*u }
	line := func(col color.RGBA, xy ...float64) {
		pts := make([]float64, len(xy))
		for i := range xy {
			if i%2 == 0 {
				pts[i] = X(xy[i])
			} else {
				pts[i] = Y(xy[i])
			}
		}
		p.poly(ink{stroke: col, w: w}, false, pts...)
	}
	shape := func(k ink, xy ...float64) {
		pts := make([]float64, len(xy))
		for i := range xy {
			if i%2 == 0 {
				pts[i] = X(xy[i])
			} else {
				pts[i] = Y(xy[i])
			}
		}
		p.poly(k, true, pts...)
	}
	dot := func(cx, cy, r float64, k ink) { p.circle(X(cx), Y(cy), r*u, k) }
	box := func(cx, cy, bw, bh, r float64, k ink) { p.rect(X(cx), Y(cy), bw*u, bh*u, r*u, k) }
	outline := ink{stroke: c, w: w}
	half := func(cx, cy, r, from, to float64, k ink) {
		g := arcPath(X(cx), Y(cy), r*u, from, to)
		p.path(g.Close(), k)
	}
	switch g {
	case GlyphPizza:
		shape(ink{fill: cheese}, -40, 28, 40, 28, 0, -46)
		box(0, 32, 92, 16, 8, ink{fill: crust})
		dot(-14, 12, 8, ink{fill: sauce})
		dot(15, 8, 8, ink{fill: sauce})
		dot(0, -14, 7, ink{fill: sauce})
	case GlyphSushi:
		box(0, -14, 84, 34, 17, ink{fill: rice})
		p.path(geometry.NewPath().MoveTo(X(-46), Y(4)).
			CurveTo(X(-36), Y(40), X(36), Y(40), X(46), Y(4)).
			CurveTo(X(20), Y(12), X(-20), Y(12), X(-46), Y(4)).Close(), ink{fill: salmon})
		for _, dx := range []float64{-18, 2, 22} {
			p.line(X(dx), Y(12), X(dx+8), Y(27), rice, w*.6)
		}
	case GlyphTaco:
		for i, dx := range []float64{-28, -10, 9, 27} {
			col := leaf
			if i%2 == 1 {
				col = sauce
			}
			dot(dx, 20-math.Abs(dx)*.35, 13, ink{fill: col})
		}
		half(0, -26, 45, 0, 180, ink{fill: cheese, stroke: crust, w: w * .7})
	case GlyphRamen:
		half(0, 0, 44, 180, 360, ink{fill: sauce})
		p.ellipse(X(0), Y(0), 44*u, 11*u, ink{fill: cheese, stroke: crust, w: w * .6})
		line(crust, 8, 4, 40, 44)
		line(crust, 18, 2, 50, 38)
	case GlyphKey:
		dot(-24, 0, 18, outline)
		line(c, -6, 0, 44, 0, 44, -16)
		line(c, 28, 0, 28, -13)
	case GlyphEnvelope:
		box(0, 0, 88, 58, 6, ink{fill: Panel, stroke: c, w: w})
		line(c, -40, 25, 0, -4, 40, 25)
	case GlyphTicket:
		box(0, 0, 88, 50, 8, ink{fill: tint(c, .15), stroke: c, w: w})
		p.path(geometry.LinePath(geometry.Pt(X(16), Y(20)), geometry.Pt(X(16), Y(-20))), ink{stroke: c, w: w * .7, dash: []float64{1.5, 1.5}, butt: true})
		line(c, -28, 6, 2, 6)
		line(c, -28, -8, -8, -8)
	case GlyphLock:
		p.path(arcPath(X(0), Y(12), 20*u, 0, 180), outline)
		box(0, -14, 62, 50, 7, ink{fill: Panel, stroke: c, w: w})
		dot(0, -14, 6, ink{fill: c})
	case GlyphBolt:
		shape(ink{fill: c}, 10, 46, -28, -6, -2, -6, -10, -46, 28, 8, 3, 8)
	case GlyphGlobe:
		dot(0, 0, 42, outline)
		p.ellipse(X(0), Y(0), 18*u, 42*u, ink{stroke: c, w: w * .8})
		line(c, -42, 0, 42, 0)
		line(c, -36, 21, 36, 21)
		line(c, -36, -21, 36, -21)
	case GlyphCheck:
		line(c, -34, 0, -10, -24, 36, 28)
	case GlyphCross:
		line(c, -28, -28, 28, 28)
		line(c, -28, 28, 28, -28)
	case GlyphClock:
		dot(0, -4, 38, outline)
		line(c, 0, 20, 0, -4, 16, -12)
		box(0, 42, 18, 8, 2, ink{fill: c})
	case GlyphCrown:
		shape(ink{fill: tint(c, .35), stroke: c, w: w}, -40, -24, -44, 22, -18, 0, 0, 32, 18, 0, 44, 22, 40, -24)
	case GlyphLink:
		for _, s := range []float64{-1, 1} {
			g := geometry.RectanglePath(-26*u, -13*u, 52*u, 26*u, 13*u).
				Transform(geometry.Translate(X(s*16), Y(s*16)).Compose(geometry.Rotate(math.Pi / 4)))
			p.path(g, outline)
		}
	case GlyphPhoto:
		box(0, 0, 88, 66, 7, ink{fill: tint(Blue, .25), stroke: c, w: w})
		dot(22, 14, 8, ink{fill: Amber})
		shape(ink{fill: Teal}, -38, -27, -12, 8, 8, -16, 18, -6, 38, -27)
	case GlyphCutlery:
		dot(0, 0, 24, outline)
		line(c, -40, -40, -40, 40)
		line(c, -48, 40, -48, 16, -32, 16, -32, 40)
		line(c, 40, -40, 40, 40, 50, 22, 50, 0, 40, 0)
	case GlyphBulb:
		p.path(arcPath(X(0), Y(10), 30*u, -55, 235), outline)
		line(c, -17, -15, -13, -30, 13, -30, 17, -15)
		line(c, -9, -42, 9, -42)
	case GlyphStar:
		xy := []float64{}
		for i := 0; i < 10; i++ {
			r := 44.0
			if i%2 == 1 {
				r = 19
			}
			s, k := math.Sincos(math.Pi/2 + float64(i)*math.Pi/5)
			xy = append(xy, r*k, r*s)
		}
		shape(outline, xy...)
	case GlyphCamera:
		box(-10, 0, 60, 48, 7, outline)
		shape(outline, 26, 0, 46, 18, 46, -18)
	case GlyphBell:
		shape(ink{fill: tint(c, .25), stroke: c, w: w}, -36, -22, -24, -8, -22, 18, 0, 38, 22, 18, 24, -8, 36, -22)
		p.path(arcPath(X(0), Y(-28), 9*u, 180, 360), outline)
	case GlyphUsers:
		for _, dx := range []float64{-22, 22} {
			dot(dx, 18, 14, outline)
			p.path(arcPath(X(dx), Y(-28), 21*u, 0, 180), outline)
		}
	case GlyphScales:
		line(c, 0, 40, 0, -38)
		line(c, -20, -38, 20, -38)
		line(c, -38, 26, 38, 26)
		for _, dx := range []float64{-38, 38} {
			line(c, dx-13, -6, dx, 26, dx+13, -6)
			p.path(arcPath(X(dx), Y(-6), 13*u, 180, 360).Close(), outline)
		}
	case GlyphChart:
		for i, bh := range []float64{26, 44, 62, 84} {
			box(-33+float64(i)*22, -42+bh/2, 14, bh, 2, ink{fill: c})
		}
	case GlyphServer:
		for i := -1; i <= 1; i++ {
			box(0, float64(i)*28, 72, 22, 4, outline)
			dot(-24, float64(i)*28, 4, ink{fill: c})
		}
	case GlyphPhone:
		box(0, 0, 50, 90, 9, outline)
		line(c, -8, -34, 8, -34)
	}
}
