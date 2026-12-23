package style_test

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// Alpha-faded fills must keep their hue: pure red at opacity 0.5 over
// a white background composites to (255, ~127, ~127). ApplyOpacity
// historically scaled only the alpha channel of an (alpha-
// premultiplied) color.RGBA, producing invalid colors (R,G,B > A)
// that over-contributed in the blend and shifted hue/brightness —
// the bug that forced fades to be faked with scale-pops.
func TestApplyOpacityKeepsHueWhenRendered(t *testing.T) {
	red := color.RGBA{0xFF, 0x00, 0x00, 0xFF}

	r := render.NewCanvasRenderer(render.Options{Supersample: 1})
	r.BeginFrame(64, 64, color.White)
	p := &geometry.Path{}
	p.MoveTo(-30, -30)
	p.LineTo(30, -30)
	p.LineTo(30, 30)
	p.LineTo(-30, 30)
	p.Close()
	r.DrawPath(p, render.PathStyle{Fill: style.ApplyOpacity(red, 0.5)})

	img := r.Image().(*image.RGBA)
	c := img.RGBAAt(32, 32)
	want := color.RGBA{255, 128, 128, 255} // 50% red over white
	if math.Abs(float64(c.R)-float64(want.R)) > 3 ||
		math.Abs(float64(c.G)-float64(want.G)) > 3 ||
		math.Abs(float64(c.B)-float64(want.B)) > 3 {
		t.Fatalf("50%%-alpha red over white rendered as %v, want ≈ %v (hue shift)", c, want)
	}
}

// ApplyOpacity must produce a VALID premultiplied color.RGBA:
// R, G, B ≤ A always.
func TestApplyOpacityPremultiplies(t *testing.T) {
	for _, op := range []float64{0.1, 0.3, 0.5, 0.8} {
		got := style.ApplyOpacity(color.RGBA{0xFF, 0x3A, 0x30, 0xFF}, op).(color.RGBA)
		if got.R > got.A || got.G > got.A || got.B > got.A {
			t.Fatalf("op=%.1f: %v is not valid premultiplied alpha (channel > A)", op, got)
		}
		wantA := uint8(255 * op)
		if math.Abs(float64(got.A)-float64(wantA)) > 1 {
			t.Fatalf("op=%.1f: A=%d, want ≈%d", op, got.A, wantA)
		}
	}
}
