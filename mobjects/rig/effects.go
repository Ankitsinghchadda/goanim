package rig

import (
	"math"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/rough"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// Burst is a radial spike of speed lines — the classic hand-drawn
// "impact" mark. It implements Mobject plus Scaler and Revealer, so it
// composes with the existing animation primitives:
//
//	PopIn(burst, dur)         // spikes punch outward
//	FadeOut(burst, dur)       // then fade
//
// Reveal controls how far the spikes extend from the center (0 = none,
// 1 = full); VisualScale multiplies the whole mark; Style().Opacity
// fades it.
type Burst struct {
	seed      int64
	cx, cy    float64
	spikes    int
	rIn, rOut float64
	style     style.Style
	reveal    float64
	scale     float64
}

// NewBurst builds an impact mark of n spikes radiating between inner
// radius rIn and outer radius rOut.
func NewBurst(seed int64, spikes int, rIn, rOut float64) *Burst {
	return &Burst{seed: seed, spikes: spikes, rIn: rIn, rOut: rOut, reveal: 1, scale: 1}
}

func (e *Burst) MoveTo(x, y float64) *Burst     { e.cx, e.cy = x, y; return e }
func (e *Burst) SetPosition(x, y float64)       { e.cx, e.cy = x, y }
func (e *Burst) Position() (float64, float64)   { return e.cx, e.cy }
func (e *Burst) SetReveal(t float64)            { e.reveal = clampT(t) }
func (e *Burst) Reveal() float64                { return e.reveal }
func (e *Burst) SetVisualScale(s float64)       { e.scale = s }
func (e *Burst) VisualScale() float64           { return e.scale }
func (e *Burst) Seed() int64                    { return e.seed }
func (e *Burst) Children() []mobject.Mobject    { return nil }
func (e *Burst) Style() *style.Style            { return &e.style }
func (e *Burst) SetStyle(s style.Style)         { e.style = s }
func (e *Burst) WithStyle(s style.Style) *Burst { e.SetStyle(s); return e }

func (e *Burst) Bounds() geometry.Rect {
	r := e.rOut * e.scale
	return geometry.RectFromCenter(geometry.Pt(e.cx, e.cy), 2*r, 2*r)
}

func (e *Burst) Render(rd render.Renderer, ctx style.Context) {
	if e.reveal <= 0 || e.scale <= 0 || e.spikes <= 0 {
		return
	}
	eff := ctx.Resolve(e.style)
	tok := style.TokensFor(eff)

	rIn := e.rIn * e.scale
	rOut := (e.rIn + (e.rOut-e.rIn)*e.reveal) * e.scale

	ps := render.PathStyle{
		Stroke:      style.ApplyOpacity(eff.StrokeColor, tok.OpacityScale),
		StrokeWidth: tok.StrokeWidthPx,
		StrokeCap:   render.CapRound,
	}

	for i := 0; i < e.spikes; i++ {
		// Alternate spike length a little for a livelier, less mechanical
		// star, and jitter the angle slightly off the even division.
		ang := 2 * math.Pi * float64(i) / float64(e.spikes)
		long := rOut
		if i%2 == 1 {
			long = rIn + (rOut-rIn)*0.6
		}
		dir := geometry.Pt(math.Cos(ang), math.Sin(ang))
		p1 := geometry.Pt(e.cx, e.cy).Add(dir.Scale(rIn))
		p2 := geometry.Pt(e.cx, e.cy).Add(dir.Scale(long))
		if tok.Roughness == 0 {
			path := geometry.NewPath()
			path.MoveTo(p1.X, p1.Y)
			path.LineTo(p2.X, p2.Y)
			rd.DrawPath(path, ps)
		} else {
			opts := style.RoughOptions(eff, tok, e.seed+int64(i))
			rd.DrawPath(rough.RoughLine(p1, p2, opts), ps)
		}
	}
}

func clampT(t float64) float64 {
	if t < 0 {
		return 0
	}
	if t > 1 {
		return 1
	}
	return t
}
