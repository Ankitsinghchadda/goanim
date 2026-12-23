// Package charts provides animated telemetry and data-visualization widgets
// for goanim: BarChart, Sparkline, Gauge, and CompareTable.
package charts

import (
	"fmt"
	"image/color"
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// BarItem describes one bar in a BarChart.
type BarItem struct {
	Label     string
	Value     float64
	Color     color.Color
	Highlight bool
}

// BarChart renders a rounded dark-slate bar chart card supporting vertical or
// horizontal orientation, reference thresholds, and animated value transitions.
type BarChart struct {
	seed        int64
	items       []BarItem
	cx, cy      float64
	w, h        float64
	title       string
	horizontal  bool
	maxValue    float64
	valueFormat func(float64) string
	hasThresh   bool
	threshVal   float64
	threshLabel string
	threshColor color.Color
	reveal      float64
	scale       float64
	zIndex      int
	style       style.Style
}

// NewBarChart creates a vertical BarChart centered at (0, 0).
func NewBarChart(seed int64, items []BarItem, w, h float64) *BarChart {
	copied := make([]BarItem, len(items))
	copy(copied, items)
	return &BarChart{
		seed:   seed,
		items:  copied,
		w:      w,
		h:      h,
		reveal: 1,
		scale:  1,
	}
}

func (b *BarChart) MoveTo(x, y float64) *BarChart    { b.cx, b.cy = x, y; return b }
func (b *BarChart) SetPosition(x, y float64)         { b.cx, b.cy = x, y }
func (b *BarChart) Position() (float64, float64)     { return b.cx, b.cy }
func (b *BarChart) WithTitle(t string) *BarChart     { b.title = t; return b }
func (b *BarChart) WithHorizontal(h bool) *BarChart  { b.horizontal = h; return b }
func (b *BarChart) WithMaxValue(v float64) *BarChart { b.maxValue = v; return b }
func (b *BarChart) WithValueFormat(fn func(float64) string) *BarChart {
	b.valueFormat = fn
	return b
}
func (b *BarChart) WithThreshold(val float64, label string, col color.Color) *BarChart {
	b.hasThresh = true
	b.threshVal = val
	b.threshLabel = label
	b.threshColor = col
	return b
}
func (b *BarChart) WithZIndex(z int) *BarChart  { b.zIndex = z; return b }
func (b *BarChart) ZIndex() int                 { return b.zIndex }
func (b *BarChart) Children() []mobject.Mobject { return nil }
func (b *BarChart) Seed() int64                 { return b.seed }
func (b *BarChart) Style() *style.Style         { return &b.style }
func (b *BarChart) SetStyle(s style.Style)      { b.style = s }
func (b *BarChart) SetReveal(v float64)         { b.reveal = clamp01(v) }
func (b *BarChart) Reveal() float64             { return b.reveal }
func (b *BarChart) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	b.scale = s
}
func (b *BarChart) VisualScale() float64 { return b.scale }

// SetValues updates item values in place.
func (b *BarChart) SetValues(vals []float64) {
	for i := 0; i < len(vals) && i < len(b.items); i++ {
		b.items[i].Value = vals[i]
	}
}

// AnimateValues smoothly interpolates all bar heights to `to` over dur.
func (b *BarChart) AnimateValues(to []float64, dur time.Duration) animation.Animation {
	target := append([]float64(nil), to...)
	return &barValuesAnim{
		bc:   b,
		to:   target,
		dur:  dur,
		ease: easing.OutCubic,
	}
}

type barValuesAnim struct {
	bc       *BarChart
	from     []float64
	to       []float64
	captured bool
	dur      time.Duration
	ease     animation.EasingFunc
}

func (a *barValuesAnim) Apply(t float64) {
	if !a.captured {
		a.from = make([]float64, len(a.bc.items))
		for i, it := range a.bc.items {
			a.from[i] = it.Value
		}
		a.captured = true
	}
	p := a.ease(clamp01(t))
	for i := 0; i < len(a.bc.items) && i < len(a.to); i++ {
		a.bc.items[i].Value = a.from[i] + (a.to[i]-a.from[i])*p
	}
}
func (a *barValuesAnim) Duration() time.Duration    { return a.dur }
func (a *barValuesAnim) Targets() []mobject.Mobject { return []mobject.Mobject{a.bc} }

func (b *BarChart) Bounds() geometry.Rect {
	s := b.scale
	if s <= 0 {
		s = 1
	}
	return geometry.RectFromCenter(geometry.Pt(b.cx, b.cy), b.w*s, b.h*s)
}

func (b *BarChart) effectiveMax() float64 {
	if b.maxValue > 0 {
		return b.maxValue
	}
	mx := 1.0
	for _, it := range b.items {
		if it.Value > mx {
			mx = it.Value
		}
	}
	if b.hasThresh && b.threshVal > mx {
		mx = b.threshVal
	}
	return mx * 1.12
}

func (b *BarChart) formatVal(v float64) string {
	if b.valueFormat != nil {
		return b.valueFormat(v)
	}
	if math.Abs(v-math.Round(v)) < 1e-6 {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.1f", v)
}

func (b *BarChart) Render(r render.Renderer, ctx style.Context) {
	if b.reveal <= 0 || b.scale <= 0 || len(b.items) == 0 {
		return
	}
	eff := ctx.Resolve(b.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * math.Min(1, b.reveal*1.4)
	if op <= 0 {
		return
	}
	face := resolveSans(ctx)
	s := b.scale
	w, h := b.w*s, b.h*s
	x0, y0 := b.cx-w/2, b.cy-h/2

	// Card shell
	drawCardShell(r, x0, y0, w, h, 14*s, op)

	padX := 34 * s
	topH := 26 * s
	if b.title != "" {
		topH = 58 * s
		r.DrawText(b.title, x0+padX, y0+h-32*s, render.TextStyle{
			Face:     face,
			Size:     54 * s,
			Color:    style.ApplyOpacity(colWhite, op),
			Bold:     true,
			Align:    render.AlignLeft,
			Baseline: render.BaselineMiddle,
		})
	}

	maxV := b.effectiveMax()
	if b.horizontal {
		b.renderHorizontal(r, face, x0, y0, w, h, padX, topH, maxV, s, op)
		return
	}
	b.renderVertical(r, face, x0, y0, w, h, padX, topH, maxV, s, op)
}

func (b *BarChart) renderVertical(r render.Renderer, face render.FontFace, x0, y0, w, h, padX, topH, maxV, s, op float64) {
	botPad := 54 * s
	plotX0 := x0 + padX
	rightReserve := 0.0
	if b.hasThresh && b.threshLabel != "" {
		rightReserve = 128 * s
	}
	plotW := w - 2*padX - rightReserve
	plotY0 := y0 + botPad
	plotH := h - topH - botPad - 18*s

	// Subtle horizontal gridlines behind bars
	for _, gf := range []float64{0.25, 0.5, 0.75} {
		gy := plotY0 + plotH*gf
		r.DrawPath(geometry.LinePath(geometry.Pt(plotX0, gy), geometry.Pt(plotX0+plotW, gy)), render.PathStyle{
			Stroke:      style.ApplyOpacity(colBorder, op*0.45),
			StrokeWidth: 1 * s,
		})
	}

	// Baseline
	r.DrawPath(geometry.LinePath(geometry.Pt(plotX0, plotY0), geometry.Pt(plotX0+plotW, plotY0)), render.PathStyle{
		Stroke:      style.ApplyOpacity(colBorder, op),
		StrokeWidth: 2 * s,
	})

	n := len(b.items)
	slotW := plotW / float64(n)
	barW := math.Min(slotW*0.58, 92*s)

	for i, it := range b.items {
		frac := clamp01(it.Value/maxV) * b.reveal
		bh := math.Max(4*s, plotH*frac)
		bx := plotX0 + (float64(i)+0.5)*slotW - barW/2
		col := it.Color
		if col == nil {
			col = colCyan
		}
		barPath := geometry.RectanglePath(bx, plotY0, barW, bh, 8*s)
		topLit := lightenColor(col, 0.24)
		ps := render.PathStyle{
			FillGradient: &render.Gradient{
				Start: geometry.Pt(bx, plotY0+bh),
				End:   geometry.Pt(bx, plotY0),
				Stops: []render.GradientStop{
					{Offset: 0, Color: style.ApplyOpacity(topLit, op)},
					{Offset: 1, Color: style.ApplyOpacity(col, op*0.85)},
				},
			},
		}
		if it.Highlight {
			ps.GlowColor = style.ApplyOpacity(col, op)
			ps.GlowRadius = 9 * s
			ps.Stroke = style.ApplyOpacity(colWhite, op*0.85)
			ps.StrokeWidth = 2 * s
		}
		r.DrawPath(barPath, ps)

		// Value label above bar
		r.DrawText(b.formatVal(it.Value), bx+barW/2, plotY0+bh+18*s, render.TextStyle{
			Face:          face,
			Size:          42 * s,
			Bold:          true,
			Color:         style.ApplyOpacity(colWhite, op),
			ShadowColor:   style.ApplyOpacity(color.RGBA{0x02, 0x05, 0x10, 0xB0}, op),
			ShadowOffsetY: -2 * s,
			Align:         render.AlignCenter,
			Baseline:      render.BaselineMiddle,
		})
		// Category label below axis
		r.DrawText(it.Label, bx+barW/2, plotY0-24*s, render.TextStyle{
			Face:     face,
			Size:     40 * s,
			Color:    style.ApplyOpacity(colMuted, op),
			Align:    render.AlignCenter,
			Baseline: render.BaselineMiddle,
		})
	}

	if b.hasThresh {
		ty := plotY0 + plotH*clamp01(b.threshVal/maxV)
		tCol := b.threshColor
		if tCol == nil {
			tCol = colRed
		}
		r.DrawPath(geometry.LinePath(geometry.Pt(plotX0, ty), geometry.Pt(plotX0+plotW, ty)), render.PathStyle{
			Stroke:      style.ApplyOpacity(tCol, op),
			StrokeWidth: 2.5 * s,
			DashArray:   []float64{10 * s, 7 * s},
		})
		if b.threshLabel != "" {
			drawPillBadge(r, plotX0+plotW+rightReserve*0.52, ty, 32*s, face, b.threshLabel, tCol, op)
		}
	}
}

func (b *BarChart) renderHorizontal(r render.Renderer, face render.FontFace, x0, y0, w, h, padX, topH, maxV, s, op float64) {
	labelW := math.Min(w*0.28, 175*s)
	valW := 86 * s
	plotX0 := x0 + padX + labelW
	plotW := math.Max(40*s, w-2*padX-labelW-valW)
	botPad := 24 * s
	plotH := h - topH - botPad
	n := len(b.items)
	rowH := plotH / float64(n)
	barH := math.Min(rowH*0.58, 44*s)

	for i, it := range b.items {
		cy := y0 + h - topH - (float64(i)+0.5)*rowH
		r.DrawText(it.Label, x0+padX+labelW-14*s, cy, render.TextStyle{
			Face:     face,
			Size:     40 * s,
			Color:    style.ApplyOpacity(colMuted, op),
			Align:    render.AlignRight,
			Baseline: render.BaselineMiddle,
		})
		frac := clamp01(it.Value/maxV) * b.reveal
		bw := math.Max(6*s, plotW*frac)
		col := it.Color
		if col == nil {
			col = colCyan
		}
		ps := render.PathStyle{Fill: style.ApplyOpacity(col, op)}
		if it.Highlight {
			ps.GlowColor = style.ApplyOpacity(col, op)
			ps.GlowRadius = 7 * s
		}
		r.DrawPath(geometry.RectanglePath(plotX0, cy-barH/2, bw, barH, 7*s), ps)
		r.DrawText(b.formatVal(it.Value), plotX0+bw+14*s, cy, render.TextStyle{
			Face:     face,
			Size:     40 * s,
			Bold:     true,
			Color:    style.ApplyOpacity(colWhite, op),
			Align:    render.AlignLeft,
			Baseline: render.BaselineMiddle,
		})
	}
}

var (
	colChrome = color.RGBA{0x1E, 0x29, 0x3B, 0xFF}
	colBorder = color.RGBA{0x33, 0x41, 0x55, 0xFF}
	colWhite  = color.RGBA{0xF8, 0xFA, 0xFC, 0xFF}
	colMuted  = color.RGBA{0x94, 0xA3, 0xB8, 0xFF}
	colCyan   = color.RGBA{0x22, 0xD3, 0xEE, 0xFF}
	colGreen  = color.RGBA{0x4A, 0xDE, 0x80, 0xFF}
	colAmber  = color.RGBA{0xFB, 0xBF, 0x24, 0xFF}
	colRed    = color.RGBA{0xF8, 0x71, 0x71, 0xFF}
)

func drawCardShell(r render.Renderer, x0, y0, w, h, rad, op float64) {
	co := render.DefaultStudioCardOptions()
	co.CornerRadius = rad
	co.BorderColor = colBorder
	co.AccentColor = colCyan
	co.AccentAlpha = 0.09
	co.Opacity = op
	render.DrawStudioCard(r, geometry.Rect{Min: geometry.Pt(x0, y0), Max: geometry.Pt(x0+w, y0+h)}, co)
}

func lightenColor(c color.Color, amt float64) color.Color {
	if c == nil {
		return colWhite
	}
	cr, cg, cb, ca := c.RGBA()
	r8, g8, b8, a8 := float64(cr>>8), float64(cg>>8), float64(cb>>8), uint8(ca>>8)
	return color.RGBA{
		R: uint8(math.Min(255, r8+(255-r8)*amt)),
		G: uint8(math.Min(255, g8+(255-g8)*amt)),
		B: uint8(math.Min(255, b8+(255-b8)*amt)),
		A: a8,
	}
}

func drawPillBadge(r render.Renderer, cx, cy, fpx float64, face render.FontFace, text string, accent color.Color, op float64) {
	tw := float64(len([]rune(text))) * fpx * 0.30
	if face != nil {
		if mw, ok := render.MeasureTextBold(face, text, fpx, true); ok && mw > 0 {
			tw = mw
		}
	}
	padX := math.Max(10, fpx*0.34)
	pw := tw + 2*padX
	ph := math.Max(22, fpx*0.64)
	r.DrawPath(geometry.RectanglePath(cx-pw/2, cy-ph/2, pw, ph, ph/2), render.PathStyle{
		Fill:        style.ApplyOpacity(accent, op*0.16),
		Stroke:      style.ApplyOpacity(accent, op*0.58),
		StrokeWidth: 1.3,
	})
	r.DrawText(text, cx, cy, render.TextStyle{
		Face:     face,
		Size:     fpx,
		Bold:     true,
		Color:    style.ApplyOpacity(accent, op),
		Align:    render.AlignCenter,
		Baseline: render.BaselineMiddle,
	})
}

func resolveSans(ctx style.Context) render.FontFace {
	if f := ctx.Fonts[style.FontSans]; f != nil {
		return f
	}
	if def := render.DefaultInter(); def != nil {
		return def
	}
	if f := ctx.FontFace(style.FontHandDrawn); f != nil {
		return f
	}
	return render.DefaultMono()
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
