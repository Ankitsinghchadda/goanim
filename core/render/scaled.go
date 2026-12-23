package render

import (
	"image"
	"image/color"

	"github.com/ankitsinghchadda/goanim/core/geometry"
)

// Scaled wraps r so everything drawn through it is scaled by s about
// (cx, cy): geometry, text, dashes, glows, gradients, images and clips.
//
// Stroke widths shrink with s below 1 (so a small copy of a detailed
// icon stays legible instead of filling with ink) but never grow above
// their natural width. Composite mobjects use it to scale internal
// details they did not size themselves.
func Scaled(r Renderer, cx, cy, s float64) Renderer {
	if s == 1 || r == nil {
		return r
	}
	return &scaledRenderer{
		Renderer: r,
		s:        s,
		tf:       geometry.Transform{A: s, D: s, E: cx * (1 - s), F: cy * (1 - s)},
	}
}

type scaledRenderer struct {
	Renderer
	s  float64
	tf geometry.Transform
}

func (sr *scaledRenderer) DrawPath(p *geometry.Path, st PathStyle) {
	if sr.s <= 0 {
		return
	}
	if sr.s < 1 {
		st.StrokeWidth *= sr.s // dashes are multiples of stroke width, so they follow
	} else if len(st.DashArray) > 0 {
		dash := make([]float64, len(st.DashArray))
		for i, d := range st.DashArray {
			dash[i] = d * sr.s
		}
		st.DashArray = dash
		st.DashOffset *= sr.s
	}
	st.GlowRadius *= sr.s
	if g := st.FillGradient; g != nil {
		ng := *g
		ng.Start, ng.End = sr.tf.Apply(g.Start), sr.tf.Apply(g.End)
		ng.StartRadius *= sr.s
		ng.EndRadius *= sr.s
		st.FillGradient = &ng
	}
	sr.Renderer.DrawPath(p.Transform(sr.tf), st)
}

func (sr *scaledRenderer) DrawText(s string, x, y float64, st TextStyle) {
	if sr.s <= 0 {
		return
	}
	p := sr.tf.Apply(geometry.Pt(x, y))
	st.Size *= sr.s
	st.LetterSpacing *= sr.s
	st.ShadowOffsetX *= sr.s
	st.ShadowOffsetY *= sr.s
	sr.Renderer.DrawText(s, p.X, p.Y, st)
}

func (sr *scaledRenderer) DrawImage(img image.Image, o ImageOptions) {
	if sr.s <= 0 {
		return
	}
	p := sr.tf.Apply(geometry.Pt(o.X, o.Y))
	o.X, o.Y = p.X, p.Y
	o.Width *= sr.s
	o.Height *= sr.s
	o.CornerRadius *= sr.s
	sr.Renderer.DrawImage(img, o)
}

func (sr *scaledRenderer) PushClip(rect geometry.Rect, ignoreCamera bool) {
	sr.Renderer.PushClip(geometry.Rect{Min: sr.tf.Apply(rect.Min), Max: sr.tf.Apply(rect.Max)}, ignoreCamera)
}

// Fade wraps r so every color drawn through it is multiplied by op.
// Composite mobjects use it to fade as a unit.
func Fade(r Renderer, op float64) Renderer {
	if op >= 0.999 || r == nil {
		return r
	}
	return &fadedRenderer{Renderer: r, op: op}
}

type fadedRenderer struct {
	Renderer
	op float64
}

func (f *fadedRenderer) c(c color.Color) color.Color {
	if c == nil {
		return nil
	}
	return scaleColor(c, f.op)
}

func (f *fadedRenderer) DrawPath(p *geometry.Path, st PathStyle) {
	if f.op <= 0 {
		return
	}
	st.Fill, st.Stroke, st.GlowColor = f.c(st.Fill), f.c(st.Stroke), f.c(st.GlowColor)
	if g := st.FillGradient; g != nil {
		ng := *g
		ng.Stops = make([]GradientStop, len(g.Stops))
		for i, s := range g.Stops {
			ng.Stops[i] = GradientStop{Offset: s.Offset, Color: f.c(s.Color)}
		}
		st.FillGradient = &ng
	}
	f.Renderer.DrawPath(p, st)
}

func (f *fadedRenderer) DrawText(s string, x, y float64, st TextStyle) {
	if f.op <= 0 {
		return
	}
	st.Color, st.ShadowColor = f.c(st.Color), f.c(st.ShadowColor)
	f.Renderer.DrawText(s, x, y, st)
}

func (f *fadedRenderer) DrawImage(img image.Image, o ImageOptions) {
	if f.op <= 0 {
		return
	}
	if o.Opacity <= 0 {
		o.Opacity = 1
	}
	o.Opacity *= f.op
	f.Renderer.DrawImage(img, o)
}
