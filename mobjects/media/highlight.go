package media

import (
	"image/color"
	"math"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/rough"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// Preset translucent documentary marker colors for HighlightSweep.
// Stored as NRGBA (non-premultiplied alpha) so c.RGBA() converts cleanly to
// premultiplied RGBA without clamping/hue-shift artifacts.
var (
	MarkerYellow = color.NRGBA{0xFE, 0xF0, 0x8A, 0xA8}
	MarkerCyan   = color.NRGBA{0x67, 0xE8, 0xF9, 0x9C}
	MarkerRed    = color.NRGBA{0xFC, 0xA5, 0xA5, 0xA0}
	MarkerGreen  = color.NRGBA{0x86, 0xEF, 0xAC, 0x9C}
)

// HighlightSweep draws an animated documentary-style highlighter stroke
// sweeping left-to-right across a rectangular text line or proof region.
type HighlightSweep struct {
	seed         int64
	rect         geometry.Rect
	card         *ImageCard
	u0, v0       float64
	u1, v1       float64
	color        color.Color
	reveal       float64
	zIndex       int
	ignoreCamera bool
	style        style.Style
}

// NewHighlightSweep creates a marker sweep spanning rect in user space.
func NewHighlightSweep(seed int64, rect geometry.Rect, col color.Color) *HighlightSweep {
	if col == nil {
		col = MarkerYellow
	}
	return &HighlightSweep{
		seed:   seed,
		rect:   rect,
		color:  col,
		reveal: 1,
		zIndex: mobject.LayerAnnotation + 15,
	}
}

// NewCardHighlight creates a marker sweep anchored to normalized [0,1]x[0,1]
// coordinates on card so moving or scaling the card carries the highlight.
func NewCardHighlight(seed int64, card *ImageCard, u0, v0, u1, v1 float64, col color.Color) *HighlightSweep {
	if col == nil {
		col = MarkerYellow
	}
	return &HighlightSweep{
		seed:   seed,
		card:   card,
		u0:     u0,
		v0:     v0,
		u1:     u1,
		v1:     v1,
		color:  col,
		reveal: 1,
		zIndex: mobject.LayerAnnotation + 15,
	}
}

func (h *HighlightSweep) WithZIndex(z int) *HighlightSweep { h.zIndex = z; return h }
func (h *HighlightSweep) WithIgnoreCamera(ignore bool) *HighlightSweep {
	h.ignoreCamera = ignore
	return h
}
func (h *HighlightSweep) ZIndex() int                 { return h.zIndex }
func (h *HighlightSweep) Children() []mobject.Mobject { return nil }
func (h *HighlightSweep) Seed() int64                 { return h.seed }
func (h *HighlightSweep) Style() *style.Style         { return &h.style }
func (h *HighlightSweep) SetStyle(s style.Style)      { h.style = s }
func (h *HighlightSweep) SetReveal(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	h.reveal = v
}
func (h *HighlightSweep) Reveal() float64 { return h.reveal }

func (h *HighlightSweep) targetRect() geometry.Rect {
	if h.card != nil {
		return h.card.NormalizedRect(h.u0, h.v0, h.u1, h.v1)
	}
	return h.rect
}

func (h *HighlightSweep) Bounds() geometry.Rect { return h.targetRect() }

func (h *HighlightSweep) Render(r render.Renderer, ctx style.Context) {
	if h.reveal <= 0 {
		return
	}
	rect := h.targetRect()
	if rect.Empty() {
		return
	}
	eff := ctx.Resolve(h.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale
	if op <= 0 {
		return
	}
	ignCam := h.ignoreCamera || (h.card != nil && h.card.ignoreCamera)

	sweepW := rect.Width() * h.reveal
	if sweepW <= 0.5 {
		return
	}
	sweepH := rect.Height()
	rad := math.Min(sweepH*0.28, 8)
	fill := style.ApplyOpacity(h.color, op)

	// Main translucent highlighter band anchored at left edge (follows card tilt).
	band := geometry.RectanglePath(rect.Min.X, rect.Min.Y, sweepW, sweepH, rad)
	if h.card != nil {
		band = h.card.rotatePath(band)
	}
	r.DrawPath(band, render.PathStyle{
		Fill:         fill,
		IgnoreCamera: ignCam,
	})

	// Subtle organic edge stroke when scene style is sketchy.
	if tok.Roughness > 0 && sweepW > 12 {
		edgeY := rect.Min.Y + 2
		from := geometry.Pt(rect.Min.X+2, edgeY)
		to := geometry.Pt(rect.Min.X+sweepW-2, edgeY)
		if h.card != nil {
			from = h.card.rotatePoint(from)
			to = h.card.rotatePoint(to)
		}
		opts := style.RoughOptions(eff, tok, h.seed)
		opts.Roughness = tok.Roughness * 0.45
		opts.DisableMultiStroke = true
		r.DrawPath(rough.RoughLine(from, to, opts), render.PathStyle{
			Stroke:       style.ApplyOpacity(h.color, math.Min(1, op*1.1)),
			StrokeWidth:  math.Max(2, sweepH*0.10),
			StrokeCap:    render.CapRound,
			IgnoreCamera: ignCam,
		})
	}
}

// QuotePopout magnifies a normalized sub-region of a source ImageCard into an
// elevated hero cutout while dimming the background page and linking both with
// crisp callout lines — ideal for highlighting book/RFC excerpts on video.
type QuotePopout struct {
	seed        int64
	source      *ImageCard
	u0, v0      float64
	u1, v1      float64
	targetX     float64
	targetY     float64
	targetW     float64
	accentColor color.Color
	zIndex      int
	reveal      float64
	style       style.Style
}

// NewQuotePopout creates an animated magnified cutout originating from source's
// [u0,v0]-[u1,v1] normalized rectangle and expanding to (targetX, targetY) at width targetW.
func NewQuotePopout(seed int64, source *ImageCard, u0, v0, u1, v1 float64, targetX, targetY, targetW float64) *QuotePopout {
	if u0 > u1 {
		u0, u1 = u1, u0
	}
	if v0 > v1 {
		v0, v1 = v1, v0
	}
	return &QuotePopout{
		seed:        seed,
		source:      source,
		u0:          u0,
		v0:          v0,
		u1:          u1,
		v1:          v1,
		targetX:     targetX,
		targetY:     targetY,
		targetW:     targetW,
		accentColor: color.RGBA{0xF5, 0x9E, 0x0B, 0xFF},
		zIndex:      mobject.LayerAnnotation + 10,
		reveal:      1,
	}
}

func (q *QuotePopout) WithAccentColor(c color.Color) *QuotePopout { q.accentColor = c; return q }
func (q *QuotePopout) WithZIndex(z int) *QuotePopout              { q.zIndex = z; return q }
func (q *QuotePopout) ZIndex() int                                { return q.zIndex }
func (q *QuotePopout) Children() []mobject.Mobject                { return nil }
func (q *QuotePopout) Seed() int64                                { return q.seed }
func (q *QuotePopout) Style() *style.Style                        { return &q.style }
func (q *QuotePopout) SetStyle(s style.Style)                     { q.style = s }
func (q *QuotePopout) SetReveal(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	q.reveal = v
}
func (q *QuotePopout) Reveal() float64 { return q.reveal }

func (q *QuotePopout) targetDimensions() (float64, float64) {
	if q.source == nil || q.source.img == nil {
		return q.targetW, q.targetW * 0.4
	}
	crop := q.source.pixelCropForUV(q.u0, q.v0, q.u1, q.v1)
	if crop.Dx() > 0 && crop.Dy() > 0 {
		return q.targetW, q.targetW * float64(crop.Dy()) / float64(crop.Dx())
	}
	srcRect := q.source.NormalizedRect(q.u0, q.v0, q.u1, q.v1)
	if srcRect.Width() > 0 {
		return q.targetW, q.targetW * srcRect.Height() / srcRect.Width()
	}
	return q.targetW, q.targetW * 0.4
}

func (q *QuotePopout) Bounds() geometry.Rect {
	tw, th := q.targetDimensions()
	tRect := geometry.RectFromCenter(geometry.Pt(q.targetX, q.targetY), tw, th)
	if q.source != nil {
		return tRect.Union(q.source.NormalizedRect(q.u0, q.v0, q.u1, q.v1))
	}
	return tRect
}

func (q *QuotePopout) Render(r render.Renderer, ctx style.Context) {
	if q.source == nil || q.source.img == nil || q.reveal <= 0 {
		return
	}
	eff := ctx.Resolve(q.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * q.reveal
	if op <= 0 {
		return
	}

	srcRegion := q.source.NormalizedRect(q.u0, q.v0, q.u1, q.v1)
	crop := q.source.pixelCropForUV(q.u0, q.v0, q.u1, q.v1)
	if srcRegion.Empty() || crop.Empty() {
		return
	}

	// (a) Subtle dim scrim over the background page matching card rotation.
	sw, sh := q.source.w*q.source.scale, q.source.h*q.source.scale
	scrimPath := q.source.rotatedRectPath(q.source.cx, q.source.cy, sw, sh, q.source.cornerRadius*q.source.scale)
	r.DrawPath(scrimPath, render.PathStyle{
		Fill:         style.ApplyOpacity(color.RGBA{0x02, 0x06, 0x17, 0xFF}, 0.28*op),
		IgnoreCamera: q.source.ignoreCamera,
	})

	// (b) Accent highlight frame around the source region on the page (tilted with card).
	srcOutline := q.source.rotatePath(geometry.RectanglePath(srcRegion.Min.X, srcRegion.Min.Y, srcRegion.Width(), srcRegion.Height(), 6))
	r.DrawPath(srcOutline, render.PathStyle{
		Stroke:       style.ApplyOpacity(q.accentColor, op),
		StrokeWidth:  3.0,
		StrokeJoin:   render.JoinRound,
		IgnoreCamera: q.source.ignoreCamera,
	})

	// Interpolate popped-out cutout card from source region to target hero rectangle.
	tw, th := q.targetDimensions()
	sc := q.source.rotatePoint(srcRegion.Center())
	curX := sc.X + (q.targetX-sc.X)*q.reveal
	curY := sc.Y + (q.targetY-sc.Y)*q.reveal
	curW := srcRegion.Width() + (tw-srcRegion.Width())*q.reveal
	curH := srcRegion.Height() + (th-srcRegion.Height())*q.reveal
	curRect := geometry.RectFromCenter(geometry.Pt(curX, curY), curW, curH)

	// (c) Leader lines linking rotated source region edge to popped card edge.
	if q.reveal > 0.15 {
		lineAlpha := op * 0.55
		var p1Start, p1End, p2Start, p2End geometry.Point
		if q.targetX >= sc.X {
			p1Start = q.source.rotatePoint(geometry.Pt(srcRegion.Max.X, srcRegion.Max.Y))
			p1End = geometry.Pt(curRect.Min.X, curRect.Max.Y)
			p2Start = q.source.rotatePoint(geometry.Pt(srcRegion.Max.X, srcRegion.Min.Y))
			p2End = geometry.Pt(curRect.Min.X, curRect.Min.Y)
		} else {
			p1Start = q.source.rotatePoint(geometry.Pt(srcRegion.Min.X, srcRegion.Max.Y))
			p1End = geometry.Pt(curRect.Max.X, curRect.Max.Y)
			p2Start = q.source.rotatePoint(geometry.Pt(srcRegion.Min.X, srcRegion.Min.Y))
			p2End = geometry.Pt(curRect.Max.X, curRect.Min.Y)
		}
		ls := render.PathStyle{
			Stroke:       style.ApplyOpacity(q.accentColor, lineAlpha),
			StrokeWidth:  2.0,
			DashArray:    []float64{8, 6},
			IgnoreCamera: q.source.ignoreCamera,
		}
		r.DrawPath(geometry.LinePath(p1Start, p1End), ls)
		r.DrawPath(geometry.LinePath(p2Start, p2End), ls)
	}

	// Soft ambient spotlight halo behind the elevated quote cutout.
	r.DrawPath(geometry.EllipsePath(curX, curY, curW*0.65, curH*0.95), render.PathStyle{
		FillGradient: &render.Gradient{
			Radial:      true,
			Start:       geometry.Pt(curX, curY),
			StartRadius: 0,
			End:         geometry.Pt(curX, curY),
			EndRadius:   math.Max(curW, curH) * 0.72,
			Stops: []render.GradientStop{
				{Offset: 0, Color: style.ApplyOpacity(q.accentColor, op*0.22)},
				{Offset: 1, Color: color.RGBA{0, 0, 0, 0}},
			},
		},
		IgnoreCamera: q.source.ignoreCamera,
	})

	// (d) Render elevated cropped ImageCard with deeper drop shadow + accent frame.
	popCard := NewImageCard(q.seed+91, q.source.img, curW, curH).
		MoveTo(curX, curY).
		WithCrop(crop).
		WithCornerRadius(12).
		WithShadow(true).
		WithBorder(q.accentColor, 3.5).
		WithIgnoreCamera(q.source.ignoreCamera)
	popCard.SetReveal(q.reveal)
	popCard.Render(r, ctx)
}
