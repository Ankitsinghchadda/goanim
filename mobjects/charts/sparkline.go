package charts

import (
	"fmt"
	"image/color"
	"math"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// Sparkline renders a glowing live telemetry line & gradient-area chart with an
// optional alert threshold line and live head readout badge.
type Sparkline struct {
	seed        int64
	title       string
	values      []float64
	unit        string
	cx, cy      float64
	w, h        float64
	lineColor   color.Color
	maxValue    float64
	hasThresh   bool
	threshVal   float64
	threshLabel string
	threshColor color.Color
	reveal      float64
	scale       float64
	zIndex      int
	style       style.Style
}

// NewSparkline constructs a telemetry Sparkline centered at (0, 0).
func NewSparkline(seed int64, title string, values []float64, w, h float64) *Sparkline {
	return &Sparkline{
		seed:      seed,
		title:     title,
		values:    append([]float64(nil), values...),
		w:         w,
		h:         h,
		lineColor: colCyan,
		reveal:    1,
		scale:     1,
	}
}

func (sp *Sparkline) MoveTo(x, y float64) *Sparkline     { sp.cx, sp.cy = x, y; return sp }
func (sp *Sparkline) SetPosition(x, y float64)           { sp.cx, sp.cy = x, y }
func (sp *Sparkline) Position() (float64, float64)       { return sp.cx, sp.cy }
func (sp *Sparkline) WithColor(c color.Color) *Sparkline { sp.lineColor = c; return sp }
func (sp *Sparkline) WithUnit(u string) *Sparkline       { sp.unit = u; return sp }
func (sp *Sparkline) WithMaxValue(m float64) *Sparkline  { sp.maxValue = m; return sp }
func (sp *Sparkline) WithThreshold(val float64, label string, col color.Color) *Sparkline {
	sp.hasThresh = true
	sp.threshVal = val
	sp.threshLabel = label
	sp.threshColor = col
	return sp
}
func (sp *Sparkline) WithZIndex(z int) *Sparkline { sp.zIndex = z; return sp }
func (sp *Sparkline) ZIndex() int                 { return sp.zIndex }
func (sp *Sparkline) Children() []mobject.Mobject { return nil }
func (sp *Sparkline) Seed() int64                 { return sp.seed }
func (sp *Sparkline) Style() *style.Style         { return &sp.style }
func (sp *Sparkline) SetStyle(s style.Style)      { sp.style = s }
func (sp *Sparkline) SetReveal(v float64)         { sp.reveal = clamp01(v) }
func (sp *Sparkline) Reveal() float64             { return sp.reveal }
func (sp *Sparkline) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	sp.scale = s
}
func (sp *Sparkline) VisualScale() float64 { return sp.scale }

func (sp *Sparkline) Bounds() geometry.Rect {
	s := sp.scale
	if s <= 0 {
		s = 1
	}
	return geometry.RectFromCenter(geometry.Pt(sp.cx, sp.cy), sp.w*s, sp.h*s)
}

func (sp *Sparkline) Render(r render.Renderer, ctx style.Context) {
	if sp.reveal <= 0 || sp.scale <= 0 || len(sp.values) < 2 {
		return
	}
	eff := ctx.Resolve(sp.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale
	if op <= 0 {
		return
	}
	face := resolveSans(ctx)
	s := sp.scale
	w, h := sp.w*s, sp.h*s
	x0, y0 := sp.cx-w/2, sp.cy-h/2

	drawCardShell(r, x0, y0, w, h, 14*s, op)

	padX := 28 * s
	topH := 56 * s
	botPad := 24 * s
	plotX0 := x0 + padX
	plotW := w - 2*padX
	plotY0 := y0 + botPad
	plotH := h - topH - botPad

	// Grid guidelines
	for _, gf := range []float64{0.25, 0.5, 0.75} {
		gy := plotY0 + plotH*gf
		r.DrawPath(geometry.LinePath(geometry.Pt(plotX0, gy), geometry.Pt(plotX0+plotW, gy)), render.PathStyle{
			Stroke:      style.ApplyOpacity(colBorder, op*0.5),
			StrokeWidth: 1 * s,
		})
	}

	maxV := sp.maxValue
	if maxV <= 0 {
		for _, v := range sp.values {
			if v > maxV {
				maxV = v
			}
		}
		if sp.hasThresh && sp.threshVal > maxV {
			maxV = sp.threshVal
		}
		if maxV <= 0 {
			maxV = 1
		}
		maxV *= 1.12
	}

	// Visible sample range based on Reveal.
	maxIdx := float64(len(sp.values)-1) * sp.reveal
	lastInt := int(math.Floor(maxIdx))
	if lastInt < 1 {
		lastInt = 1
	}
	if lastInt >= len(sp.values) {
		lastInt = len(sp.values) - 1
	}
	pts := make([]geometry.Point, 0, lastInt+2)
	for i := 0; i <= lastInt; i++ {
		px := plotX0 + plotW*(float64(i)/float64(len(sp.values)-1))
		py := plotY0 + plotH*clamp01(sp.values[i]/maxV)
		pts = append(pts, geometry.Pt(px, py))
	}
	frac := maxIdx - float64(lastInt)
	var headVal = sp.values[lastInt]
	if lastInt < len(sp.values)-1 && frac > 0.001 {
		v := sp.values[lastInt] + (sp.values[lastInt+1]-sp.values[lastInt])*frac
		headVal = v
		px := plotX0 + plotW*(maxIdx/float64(len(sp.values)-1))
		py := plotY0 + plotH*clamp01(v/maxV)
		pts = append(pts, geometry.Pt(px, py))
	}

	// Header title + live head readout
	if sp.title != "" {
		r.DrawText(sp.title, plotX0, y0+h-28*s, render.TextStyle{
			Face:     face,
			Size:     48 * s,
			Bold:     true,
			Color:    style.ApplyOpacity(colWhite, op),
			Align:    render.AlignLeft,
			Baseline: render.BaselineMiddle,
		})
	}
	headCol := sp.lineColor
	if sp.hasThresh && headVal >= sp.threshVal {
		if sp.threshColor != nil {
			headCol = sp.threshColor
		} else {
			headCol = colRed
		}
	}
	readout := fmt.Sprintf("%.0f%s", headVal, sp.unit)
	r.DrawText(readout, plotX0+plotW, y0+h-28*s, render.TextStyle{
		Face:     face,
		Size:     48 * s,
		Bold:     true,
		Color:    style.ApplyOpacity(headCol, op),
		Align:    render.AlignRight,
		Baseline: render.BaselineMiddle,
	})

	// Smooth Catmull-Rom Bezier area polygon under curve
	area := &geometry.Path{}
	area.MoveTo(pts[0].X, plotY0)
	area.LineTo(pts[0].X, pts[0].Y)
	curve := &geometry.Path{}
	curve.MoveTo(pts[0].X, pts[0].Y)
	appendCatmullRom := func(target *geometry.Path) {
		for i := 0; i < len(pts)-1; i++ {
			p0 := pts[maxInt(0, i-1)]
			p1 := pts[i]
			p2 := pts[i+1]
			p3 := pts[minInt(len(pts)-1, i+2)]
			c1x := p1.X + (p2.X-p0.X)/6.0
			c1y := clampFloat(p1.Y+(p2.Y-p0.Y)/6.0, plotY0, plotY0+plotH)
			c2x := p2.X - (p3.X-p1.X)/6.0
			c2y := clampFloat(p2.Y-(p3.Y-p1.Y)/6.0, plotY0, plotY0+plotH)
			target.CurveTo(c1x, c1y, c2x, c2y, p2.X, p2.Y)
		}
	}
	appendCatmullRom(area)
	area.LineTo(pts[len(pts)-1].X, plotY0)
	area.Close()
	r.DrawPath(area, render.PathStyle{
		FillGradient: &render.Gradient{
			Start: geometry.Pt(plotX0, plotY0+plotH),
			End:   geometry.Pt(plotX0, plotY0),
			Stops: []render.GradientStop{
				{Offset: 0, Color: style.ApplyOpacity(sp.lineColor, op*0.42)},
				{Offset: 0.65, Color: style.ApplyOpacity(sp.lineColor, op*0.14)},
				{Offset: 1, Color: style.ApplyOpacity(sp.lineColor, 0.0)},
			},
		},
	})

	// Glowing smooth curve
	appendCatmullRom(curve)
	r.DrawPath(curve, render.PathStyle{
		Stroke:      style.ApplyOpacity(sp.lineColor, op),
		StrokeWidth: 3.6 * s,
		StrokeCap:   render.CapRound,
		StrokeJoin:  render.JoinRound,
		GlowColor:   style.ApplyOpacity(sp.lineColor, op),
		GlowRadius:  8 * s,
	})

	// Optional threshold line + pill tag
	if sp.hasThresh {
		ty := plotY0 + plotH*clamp01(sp.threshVal/maxV)
		tCol := sp.threshColor
		if tCol == nil {
			tCol = colRed
		}
		r.DrawPath(geometry.LinePath(geometry.Pt(plotX0, ty), geometry.Pt(plotX0+plotW, ty)), render.PathStyle{
			Stroke:      style.ApplyOpacity(tCol, op),
			StrokeWidth: 2 * s,
			DashArray:   []float64{9 * s, 6 * s},
		})
		if sp.threshLabel != "" {
			drawPillBadge(r, plotX0+68*s, ty+18*s, 32*s, face, sp.threshLabel, tCol, op)
		}
	}

	// Double concentric glowing live head dot
	head := pts[len(pts)-1]
	r.DrawPath(geometry.EllipsePath(head.X, head.Y, 12*s, 12*s), render.PathStyle{
		Fill: style.ApplyOpacity(headCol, op*0.24),
	})
	r.DrawPath(geometry.EllipsePath(head.X, head.Y, 6.2*s, 6.2*s), render.PathStyle{
		Fill:        style.ApplyOpacity(headCol, op),
		Stroke:      style.ApplyOpacity(colWhite, op*0.9),
		StrokeWidth: 1.5 * s,
		GlowColor:   style.ApplyOpacity(headCol, op),
		GlowRadius:  9 * s,
	})
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
