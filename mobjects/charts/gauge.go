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

// Gauge renders an animated semi-circular telemetry meter (0 -> max) whose
// Value() / SetValue(v) pair directly with animation.CountTo.
type Gauge struct {
	seed     int64
	label    string
	unit     string
	minVal   float64
	maxVal   float64
	value    float64
	decimals int
	radius   float64
	color    color.Color
	cx, cy   float64
	reveal   float64
	scale    float64
	zIndex   int
	style    style.Style
}

// NewGauge creates a Gauge centered at (0, 0).
func NewGauge(seed int64, label string, minVal, maxVal, value, radius float64) *Gauge {
	if maxVal <= minVal {
		maxVal = minVal + 100
	}
	if radius <= 0 {
		radius = 120
	}
	return &Gauge{
		seed:   seed,
		label:  label,
		minVal: minVal,
		maxVal: maxVal,
		value:  value,
		radius: radius,
		reveal: 1,
		scale:  1,
	}
}

func (g *Gauge) Value() float64                 { return g.value }
func (g *Gauge) SetValue(v float64)             { g.value = v }
func (g *Gauge) MoveTo(x, y float64) *Gauge     { g.cx, g.cy = x, y; return g }
func (g *Gauge) SetPosition(x, y float64)       { g.cx, g.cy = x, y }
func (g *Gauge) Position() (float64, float64)   { return g.cx, g.cy }
func (g *Gauge) WithUnit(u string) *Gauge       { g.unit = u; return g }
func (g *Gauge) WithColor(c color.Color) *Gauge { g.color = c; return g }
func (g *Gauge) WithDecimals(d int) *Gauge      { g.decimals = d; return g }
func (g *Gauge) WithZIndex(z int) *Gauge        { g.zIndex = z; return g }
func (g *Gauge) ZIndex() int                    { return g.zIndex }
func (g *Gauge) Children() []mobject.Mobject    { return nil }
func (g *Gauge) Seed() int64                    { return g.seed }
func (g *Gauge) Style() *style.Style            { return &g.style }
func (g *Gauge) SetStyle(s style.Style)         { g.style = s }
func (g *Gauge) SetReveal(v float64)            { g.reveal = clamp01(v) }
func (g *Gauge) Reveal() float64                { return g.reveal }
func (g *Gauge) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	g.scale = s
}
func (g *Gauge) VisualScale() float64 { return g.scale }

func (g *Gauge) Bounds() geometry.Rect {
	s := g.scale
	if s <= 0 {
		s = 1
	}
	w := g.radius * 2.5 * s
	h := g.radius * 2.0 * s
	return geometry.RectFromCenter(geometry.Pt(g.cx, g.cy), w, h)
}

func (g *Gauge) Render(r render.Renderer, ctx style.Context) {
	if g.reveal <= 0 || g.scale <= 0 {
		return
	}
	eff := ctx.Resolve(g.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * g.reveal
	if op <= 0 {
		return
	}
	face := resolveSans(ctx)
	s := g.scale
	b := g.Bounds()
	drawCardShell(r, b.Min.X, b.Min.Y, b.Width(), b.Height(), 14*s, op)

	rad := g.radius * s * 0.86
	arcCy := g.cy - 14*s
	startDeg := 205.0
	sweepDeg := 230.0
	strokeW := math.Max(12*s, rad*0.18)

	// Radial dial tick marks outside the track
	tickInner := rad + strokeW*0.62
	tickOuter := rad + strokeW*0.92
	for ti := 0; ti <= 20; ti++ {
		ang := (startDeg - sweepDeg*float64(ti)/20.0) * math.Pi / 180
		lenScale := 0.6
		tw := 1.2 * s
		if ti%5 == 0 {
			lenScale = 1.0
			tw = 2.0 * s
		}
		rOut := tickInner + (tickOuter-tickInner)*lenScale
		r.DrawPath(geometry.LinePath(
			geometry.Pt(g.cx+tickInner*math.Cos(ang), arcCy+tickInner*math.Sin(ang)),
			geometry.Pt(g.cx+rOut*math.Cos(ang), arcCy+rOut*math.Sin(ang)),
		), render.PathStyle{
			Stroke:      style.ApplyOpacity(colMuted, op*0.55),
			StrokeWidth: tw,
			StrokeCap:   render.CapRound,
		})
	}

	// Background track arc
	r.DrawPath(arcPath(g.cx, arcCy, rad, startDeg, startDeg-sweepDeg, 44), render.PathStyle{
		Stroke:      style.ApplyOpacity(colChrome, op),
		StrokeWidth: strokeW,
		StrokeCap:   render.CapRound,
	})

	frac := clamp01((g.value-g.minVal)/(g.maxVal-g.minVal)) * g.reveal
	col := g.color
	if col == nil {
		switch {
		case frac >= 0.85:
			col = colRed
		case frac >= 0.60:
			col = colAmber
		default:
			col = colGreen
		}
	}

	if frac > 0.01 {
		endDeg := startDeg - sweepDeg*frac
		r.DrawPath(arcPath(g.cx, arcCy, rad, startDeg, endDeg, 44), render.PathStyle{
			Stroke:      style.ApplyOpacity(col, op),
			StrokeWidth: strokeW,
			StrokeCap:   render.CapRound,
			GlowColor:   style.ApplyOpacity(col, op),
			GlowRadius:  10 * s,
		})
	}

	dispFace := ctx.Fonts[style.FontHeadline]
	if dispFace == nil {
		dispFace = render.DefaultDisplay()
	}
	if dispFace == nil {
		dispFace = face
	}
	readout := fmt.Sprintf("%.*f%s", g.decimals, g.value, g.unit)
	r.DrawText(readout, g.cx, arcCy+6*s, render.TextStyle{
		Face:          dispFace,
		Size:          math.Max(74*s, rad*0.76),
		Bold:          true,
		LetterSpacing: -0.8 * s,
		Color:         style.ApplyOpacity(colWhite, op),
		Align:         render.AlignCenter,
		Baseline:      render.BaselineMiddle,
	})
	if g.label != "" {
		r.DrawText(g.label, g.cx, b.Min.Y+28*s, render.TextStyle{
			Face:          face,
			Size:          42 * s,
			Bold:          true,
			LetterSpacing: 1.0 * s,
			Color:         style.ApplyOpacity(colMuted, op),
			Align:         render.AlignCenter,
			Baseline:      render.BaselineMiddle,
		})
	}
}

func arcPath(cx, cy, r, startDeg, endDeg float64, steps int) *geometry.Path {
	p := &geometry.Path{}
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		ang := (startDeg + (endDeg-startDeg)*t) * math.Pi / 180
		x := cx + r*math.Cos(ang)
		y := cy + r*math.Sin(ang)
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return p
}
