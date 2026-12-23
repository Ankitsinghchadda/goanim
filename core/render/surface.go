package render

import (
	"image/color"
	"math"

	"github.com/ankitsinghchadda/goanim/core/geometry"
)

// StudioCardOptions configures DrawStudioCard glass surface rendering.
type StudioCardOptions struct {
	CornerRadius float64
	TopColor     color.Color
	BottomColor  color.Color
	BorderColor  color.Color
	BorderWidth  float64
	AccentColor  color.Color // optional top-left ambient radial glow wash
	AccentAlpha  float64     // intensity of accent wash (default 0.14)
	Shadow       bool
	TopRim       bool // subtle crisp white specular highlight along top edge
	Opacity      float64
	IgnoreCamera bool
}

// DefaultStudioCardOptions returns balanced dark-slate glass card styling.
func DefaultStudioCardOptions() StudioCardOptions {
	return StudioCardOptions{
		CornerRadius: 16,
		TopColor:     color.RGBA{0x16, 0x20, 0x38, 0xFF},
		BottomColor:  color.RGBA{0x0B, 0x11, 0x20, 0xFF},
		BorderColor:  color.RGBA{0x33, 0x41, 0x55, 0xFF},
		BorderWidth:  1.6,
		AccentAlpha:  0.14,
		Shadow:       true,
		TopRim:       true,
		Opacity:      1,
	}
}

// DrawStudioCard renders a layered dark-glass surface with multi-pass soft
// drop shadow, vertical slate gradient, optional top-left radial accent wash,
// crisp border stroke, and top overhead-light specular rim.
func DrawStudioCard(r Renderer, rect geometry.Rect, opts StudioCardOptions) {
	if r == nil || rect.Empty() {
		return
	}
	def := DefaultStudioCardOptions()
	if opts.CornerRadius == 0 {
		opts.CornerRadius = def.CornerRadius
	}
	if opts.TopColor == nil {
		opts.TopColor = def.TopColor
	}
	if opts.BottomColor == nil {
		opts.BottomColor = def.BottomColor
	}
	if opts.BorderColor == nil {
		opts.BorderColor = def.BorderColor
	}
	if opts.BorderWidth <= 0 {
		opts.BorderWidth = def.BorderWidth
	}
	if opts.AccentAlpha <= 0 {
		opts.AccentAlpha = def.AccentAlpha
	}
	op := opts.Opacity
	if op <= 0 {
		op = 1
	} else if op > 1 {
		op = 1
	}

	x0, y0, w, h := rect.Min.X, rect.Min.Y, rect.Width(), rect.Height()
	rad := math.Min(opts.CornerRadius, math.Min(w, h)/2)

	// 1. Ambient + contact drop shadows.
	if opts.Shadow {
		for _, sh := range []struct{ dx, dy, expand, a float64 }{
			{0, -10, 22, 0.24},
			{0, -4, 8, 0.34},
		} {
			sp := geometry.RectanglePath(x0-sh.expand/2+sh.dx, y0-sh.expand/2+sh.dy, w+sh.expand, h+sh.expand, rad+sh.expand*0.35)
			r.DrawPath(sp, PathStyle{
				Fill:         scaleColor(color.RGBA{0x02, 0x05, 0x10, 0xFF}, op*sh.a),
				IgnoreCamera: opts.IgnoreCamera,
			})
		}
	}

	// 2. Vertical glass surface gradient.
	cardPath := geometry.RectanglePath(x0, y0, w, h, rad)
	r.DrawPath(cardPath, PathStyle{
		FillGradient: &Gradient{
			Start: geometry.Pt(x0, y0+h),
			End:   geometry.Pt(x0, y0),
			Stops: []GradientStop{
				{Offset: 0, Color: scaleColor(opts.TopColor, op)},
				{Offset: 1, Color: scaleColor(opts.BottomColor, op)},
			},
		},
		Stroke:       scaleColor(opts.BorderColor, op),
		StrokeWidth:  opts.BorderWidth,
		StrokeJoin:   JoinRound,
		IgnoreCamera: opts.IgnoreCamera,
	})

	// 3. Optional subtle radial accent light wash inside card.
	if opts.AccentColor != nil && opts.AccentAlpha > 0 {
		glowCenter := geometry.Pt(x0+w*0.22, y0+h*0.85)
		r.DrawPath(cardPath, PathStyle{
			FillGradient: &Gradient{
				Radial:      true,
				Start:       glowCenter,
				StartRadius: 0,
				End:         glowCenter,
				EndRadius:   math.Max(w, h) * 0.72,
				Stops: []GradientStop{
					{Offset: 0, Color: scaleColor(opts.AccentColor, op*opts.AccentAlpha)},
					{Offset: 1, Color: color.RGBA{0, 0, 0, 0}},
				},
			},
			IgnoreCamera: opts.IgnoreCamera,
		})
	}

	// 4. Overhead specular top rim catchlight.
	if opts.TopRim && w > 2*rad+12 {
		ry := y0 + h - opts.BorderWidth*0.65
		rim := geometry.LinePath(geometry.Pt(x0+rad+4, ry), geometry.Pt(x0+w-rad-4, ry))
		r.DrawPath(rim, PathStyle{
			Stroke:       scaleColor(color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}, op*0.20),
			StrokeWidth:  1.4,
			StrokeCap:    CapRound,
			IgnoreCamera: opts.IgnoreCamera,
		})
	}
}

func scaleColor(c color.Color, op float64) color.Color {
	if c == nil || op <= 0 {
		return color.RGBA{}
	}
	if op >= 0.999 {
		return c
	}
	r, g, b, a := c.RGBA()
	return color.RGBA{
		R: uint8(float64(r>>8) * op),
		G: uint8(float64(g>>8) * op),
		B: uint8(float64(b>>8) * op),
		A: uint8(float64(a>>8) * op),
	}
}
