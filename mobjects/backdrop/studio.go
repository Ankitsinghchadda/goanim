// Package backdrop provides atmospheric studio canvas backgrounds with
// radial ambient lighting orbs and radially-faded dot/grid patterns.
package backdrop

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"sync"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// PatternKind selects the subtle structural texture rendered over the backdrop gradient.
type PatternKind uint8

const (
	PatternDots PatternKind = iota // subtle 48px studio dot matrix fading near corners
	PatternGrid                    // radially faded thin structural grid
	PatternNone
)

// LightOrb adds a soft radial ambient light wash onto the studio background.
type LightOrb struct {
	X, Y   float64
	Radius float64
	Color  color.Color
	Alpha  float64
}

// StudioBackdrop draws a layered atmospheric midnight canvas: smooth diagonal
// base gradient, soft colored lighting orbs, and radially-faded dots or lines.
// Frame-fixed (IgnoreCamera) on LayerBackground.
type StudioBackdrop struct {
	seed        int64
	width       float64
	height      float64
	pattern     PatternKind
	spacing     float64
	topLeftCol  color.Color
	botRightCol color.Color
	patternCol  color.Color
	orbs        []LightOrb
	style       style.Style
	cacheMu     sync.Mutex
	cachedImg   *image.RGBA
}

// NewStudio creates a studio backdrop sized to (w, h) with subtle cyan + indigo
// light orbs and a radially-faded 48px dot matrix.
func NewStudio(seed int64, w, h float64) *StudioBackdrop {
	return &StudioBackdrop{
		seed:        seed,
		width:       w,
		height:      h,
		pattern:     PatternDots,
		spacing:     48,
		topLeftCol:  color.RGBA{0x07, 0x0B, 0x14, 0xFF},
		botRightCol: color.RGBA{0x0E, 0x16, 0x2B, 0xFF},
		patternCol:  color.RGBA{0x94, 0xA3, 0xB8, 0xFF},
		orbs: []LightOrb{
			{X: -w * 0.34, Y: h * 0.32, Radius: math.Max(w, h) * 0.44, Color: color.RGBA{0x22, 0xD3, 0xEE, 0xFF}, Alpha: 0.11},
			{X: w * 0.36, Y: -h * 0.28, Radius: math.Max(w, h) * 0.48, Color: color.RGBA{0x63, 0x66, 0xF1, 0xFF}, Alpha: 0.12},
		},
	}
}

func (b *StudioBackdrop) WithPattern(p PatternKind) *StudioBackdrop {
	b.cacheMu.Lock()
	b.pattern = p
	b.cachedImg = nil
	b.cacheMu.Unlock()
	return b
}
func (b *StudioBackdrop) WithSpacing(px float64) *StudioBackdrop {
	if px > 4 {
		b.cacheMu.Lock()
		b.spacing = px
		b.cachedImg = nil
		b.cacheMu.Unlock()
	}
	return b
}
func (b *StudioBackdrop) ClearOrbs() *StudioBackdrop {
	b.cacheMu.Lock()
	b.orbs = b.orbs[:0]
	b.cachedImg = nil
	b.cacheMu.Unlock()
	return b
}
func (b *StudioBackdrop) WithOrb(x, y, radius float64, col color.Color, alpha float64) *StudioBackdrop {
	b.cacheMu.Lock()
	b.orbs = append(b.orbs, LightOrb{X: x, Y: y, Radius: radius, Color: col, Alpha: alpha})
	b.cachedImg = nil
	b.cacheMu.Unlock()
	return b
}
func (b *StudioBackdrop) ZIndex() int                 { return mobject.LayerBackground }
func (b *StudioBackdrop) Children() []mobject.Mobject { return nil }
func (b *StudioBackdrop) Seed() int64                 { return b.seed }
func (b *StudioBackdrop) Style() *style.Style         { return &b.style }
func (b *StudioBackdrop) SetStyle(s style.Style)      { b.style = s }
func (b *StudioBackdrop) Bounds() geometry.Rect {
	return geometry.RectFromCenter(geometry.Pt(0, 0), b.width, b.height)
}

func (b *StudioBackdrop) Render(r render.Renderer, ctx style.Context) {
	eff := ctx.Resolve(b.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale
	if op <= 0 || b.width <= 0 || b.height <= 0 {
		return
	}
	img := b.ensureCached()
	if img == nil {
		b.renderDirect(r, op)
		return
	}
	r.DrawImage(img, render.ImageOptions{
		X:            0,
		Y:            0,
		Width:        b.width,
		Height:       b.height,
		Opacity:      op,
		IgnoreCamera: true,
	})
}

func (b *StudioBackdrop) ensureCached() *image.RGBA {
	b.cacheMu.Lock()
	defer b.cacheMu.Unlock()
	if b.cachedImg != nil {
		return b.cachedImg
	}
	cw, ch := int(math.Round(b.width)), int(math.Round(b.height))
	if cw <= 0 || ch <= 0 {
		return nil
	}
	tmp := render.NewCanvasRenderer(render.Options{Supersample: 1})
	tmp.BeginFrame(cw, ch, b.topLeftCol)
	b.renderDirect(tmp, 1.0)
	src := tmp.Image()
	if src == nil {
		return nil
	}
	if rgba, ok := src.(*image.RGBA); ok {
		b.cachedImg = rgba
		return rgba
	}
	bounds := src.Bounds()
	rgba := image.NewRGBA(bounds)
	draw.Draw(rgba, bounds, src, bounds.Min, draw.Src)
	b.cachedImg = rgba
	return rgba
}

func (b *StudioBackdrop) renderDirect(r render.Renderer, op float64) {
	hw, hh := b.width/2, b.height/2
	bgPath := geometry.RectanglePath(-hw, -hh, b.width, b.height, 0)

	// 1. Diagonal dark studio gradient.
	r.DrawPath(bgPath, render.PathStyle{
		FillGradient: &render.Gradient{
			Start: geometry.Pt(-hw, hh),
			End:   geometry.Pt(hw, -hh),
			Stops: []render.GradientStop{
				{Offset: 0, Color: style.ApplyOpacity(b.topLeftCol, op)},
				{Offset: 1, Color: style.ApplyOpacity(b.botRightCol, op)},
			},
		},
		IgnoreCamera: true,
	})

	// 2. Radial ambient light orbs.
	for _, orb := range b.orbs {
		if orb.Color == nil || orb.Alpha <= 0 || orb.Radius <= 0 {
			continue
		}
		c := geometry.Pt(orb.X, orb.Y)
		r.DrawPath(bgPath, render.PathStyle{
			FillGradient: &render.Gradient{
				Radial:      true,
				Start:       c,
				StartRadius: 0,
				End:         c,
				EndRadius:   orb.Radius,
				Stops: []render.GradientStop{
					{Offset: 0, Color: style.ApplyOpacity(orb.Color, op*orb.Alpha)},
					{Offset: 0.55, Color: style.ApplyOpacity(orb.Color, op*orb.Alpha*0.30)},
					{Offset: 1, Color: color.RGBA{0, 0, 0, 0}},
				},
			},
			IgnoreCamera: true,
		})
	}

	// 3. Subtle center-weighted dot or grid texture fading toward frame edges.
	switch b.pattern {
	case PatternDots:
		sp := b.spacing
		maxDist := math.Hypot(hw, hh)
		for x := -hw + sp/2; x <= hw-sp/2; x += sp {
			for y := -hh + sp/2; y <= hh-sp/2; y += sp {
				dist := math.Hypot(x, y) / maxDist
				fade := math.Max(0.08, 1.0-dist*1.15)
				alpha := op * 0.24 * fade
				if alpha <= 0.015 {
					continue
				}
				r.DrawPath(geometry.EllipsePath(x, y, 1.6, 1.6), render.PathStyle{
					Fill:         style.ApplyOpacity(b.patternCol, alpha),
					IgnoreCamera: true,
				})
			}
		}
	case PatternGrid:
		sp := b.spacing
		for x := -hw; x <= hw+0.1; x += sp {
			edge := math.Abs(x) / hw
			alpha := op * 0.14 * math.Max(0.15, 1.0-edge)
			r.DrawPath(geometry.LinePath(geometry.Pt(x, -hh), geometry.Pt(x, hh)), render.PathStyle{
				Stroke:       style.ApplyOpacity(b.patternCol, alpha),
				StrokeWidth:  1,
				IgnoreCamera: true,
			})
		}
		for y := -hh; y <= hh+0.1; y += sp {
			edge := math.Abs(y) / hh
			alpha := op * 0.14 * math.Max(0.15, 1.0-edge)
			r.DrawPath(geometry.LinePath(geometry.Pt(-hw, y), geometry.Pt(hw, y)), render.PathStyle{
				Stroke:       style.ApplyOpacity(b.patternCol, alpha),
				StrokeWidth:  1,
				IgnoreCamera: true,
			})
		}
	}
}
