package mobject

import (
	"image/color"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// Outliner is a mobject whose clean geometric outline can be captured
// for morphing. Rectangle, Ellipse and Line implement it; domain
// mobjects can opt in by exposing their silhouette.
type Outliner interface {
	Mobject
	OutlinePath() *geometry.Path
	SetReveal(t float64)
}

// MorphShape renders the in-between state of a shape-to-shape morph:
// the source outline interpolated toward the target outline, with
// stroke/fill colors and stroke width cross-fading. It renders the
// CLEAN geometric outline during the transition (a hand-sketchy
// wobble that re-randomizes every frame would shimmer; the brief
// clean pass-through reads as intentional motion).
//
// Driven by animation.Morph — at progress 0 and 1 it renders nothing
// (the real source/target mobjects own those frames).
type MorphShape struct {
	seed     int64
	from, to Outliner
	fromPath *geometry.Path
	toPath   *geometry.Path
	t        float64
	style    style.Style
}

// NewMorphShape builds the in-between mobject for from → to.
func NewMorphShape(from, to Outliner) *MorphShape {
	return &MorphShape{seed: from.Seed(), from: from, to: to}
}

// Capture snapshots both outlines. Called by animation.Morph at its
// first Apply so the morph starts from wherever the shapes ARE, not
// where they were when the animation was constructed.
func (m *MorphShape) Capture() {
	m.fromPath = m.from.OutlinePath()
	m.toPath = m.to.OutlinePath()
}

// SetProgress sets the morph parameter t ∈ [0, 1].
func (m *MorphShape) SetProgress(t float64) { m.t = clampMobject(t) }

func (m *MorphShape) Bounds() geometry.Rect {
	return m.from.Bounds().Union(m.to.Bounds())
}
func (m *MorphShape) Children() []Mobject    { return nil }
func (m *MorphShape) Seed() int64            { return m.seed }
func (m *MorphShape) Style() *style.Style    { return &m.style }
func (m *MorphShape) SetStyle(s style.Style) { m.style = s }

func (m *MorphShape) Render(rd render.Renderer, ctx style.Context) {
	if m.t <= 0 || m.t >= 1 || m.fromPath == nil || m.toPath == nil {
		return
	}
	effA := ctx.Resolve(*m.from.Style())
	effB := ctx.Resolve(*m.to.Style())
	tokA := style.TokensFor(effA)
	tokB := style.TokensFor(effB)

	morphed := geometry.MorphPaths(m.fromPath, m.toPath, m.t)
	op := lerpF(tokA.OpacityScale, tokB.OpacityScale, m.t)

	// Fill cross-fade. Pattern fills (hatch etc.) blend as solid for
	// the duration of the morph — patterns aren't interpolable.
	fillA := fillColorOf(effA)
	fillB := fillColorOf(effB)
	if fillA != nil || fillB != nil {
		fill := lerpRGBA(fillA, fillB, m.t)
		rd.DrawPath(morphed, render.PathStyle{Fill: style.ApplyOpacity(fill, op)})
	}

	stroke := lerpRGBA(effA.StrokeColor, effB.StrokeColor, m.t)
	if stroke != nil {
		rd.DrawPath(morphed, render.PathStyle{
			Stroke:      style.ApplyOpacity(stroke, op),
			StrokeWidth: lerpF(tokA.StrokeWidthPx, tokB.StrokeWidthPx, m.t),
			StrokeCap:   render.CapRound,
			StrokeJoin:  render.JoinRound,
		})
	}
}

// fillColorOf returns the style's fill color, or nil when it doesn't
// fill at all.
func fillColorOf(s style.Style) color.Color {
	if s.FillStyle == style.FillNone || s.FillStyle == style.FillStyleUnset {
		return nil
	}
	return s.FillColor
}

// lerpRGBA interpolates two (possibly nil) colors in premultiplied
// RGBA space; nil acts as fully transparent.
func lerpRGBA(a, b color.Color, t float64) color.Color {
	if a == nil && b == nil {
		return nil
	}
	var ar, ag, ab2, aa, br, bg, bb, ba uint32
	if a != nil {
		ar, ag, ab2, aa = a.RGBA()
	}
	if b != nil {
		br, bg, bb, ba = b.RGBA()
	}
	l := func(x, y uint32) uint8 {
		return uint8((float64(x>>8)*(1-t) + float64(y>>8)*t) + 0.5)
	}
	return color.RGBA{R: l(ar, br), G: l(ag, bg), B: l(ab2, bb), A: l(aa, ba)}
}

func lerpF(a, b, t float64) float64 { return a + (b-a)*t }

// OutlinePath implementations for the primitive shapes ----------------

// OutlinePath returns the rectangle's clean outline at its current
// position and scale (corner radius from its own style merged with
// the library default).
func (r *Rectangle) OutlinePath() *geometry.Path {
	tok := style.TokensFor(r.style.Merge(style.PresetExcalidraw))
	w, h := r.w*r.scale, r.h*r.scale
	return geometry.RectanglePath(r.cx-w/2, r.cy-h/2, w, h, tok.CornerRadius*r.scale)
}

// OutlinePath returns the ellipse's clean outline at its current
// position and scale.
func (e *Ellipse) OutlinePath() *geometry.Path {
	return geometry.EllipsePath(e.cx, e.cy, e.rx*e.scale, e.ry*e.scale)
}

// OutlinePath returns the line as a two-point open path.
func (l *Line) OutlinePath() *geometry.Path {
	p := geometry.NewPath()
	p.MoveTo(l.p1.X, l.p1.Y)
	p.LineTo(l.p2.X, l.p2.Y)
	return p
}

// Interface checks: the primitive shapes are morphable.
var (
	_ Outliner = (*Rectangle)(nil)
	_ Outliner = (*Ellipse)(nil)
	_ Outliner = (*Line)(nil)
)
