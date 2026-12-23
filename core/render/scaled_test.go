package render

import (
	"image/color"
	"math"
	"testing"

	"github.com/ankitsinghchadda/goanim/core/geometry"
)

type recorder struct {
	Renderer
	p  *geometry.Path
	st PathStyle
	x  float64
	ts TextStyle
}

func (r *recorder) DrawPath(p *geometry.Path, st PathStyle)       { r.p, r.st = p, st }
func (r *recorder) DrawText(_ string, x, _ float64, st TextStyle) { r.x, r.ts = x, st }

func TestScaledTransformsAboutCenter(t *testing.T) {
	rec := &recorder{}
	r := Scaled(rec, 100, 50, 0.5)
	r.DrawPath(geometry.LinePath(geometry.Pt(100, 50), geometry.Pt(120, 50)), PathStyle{StrokeWidth: 4, DashArray: []float64{8, 8}})
	if a, b := rec.p.Cmds[0].P0, rec.p.Cmds[1].P0; a != geometry.Pt(100, 50) || b != geometry.Pt(110, 50) {
		t.Fatalf("got %v %v", a, b)
	}
	if rec.st.StrokeWidth != 2 || rec.st.DashArray[0] != 8 /* in stroke widths */ {
		t.Fatalf("stroke not scaled: %+v", rec.st)
	}
	r.DrawText("x", 140, 50, TextStyle{Size: 20})
	if rec.x != 120 || rec.ts.Size != 10 {
		t.Fatalf("text not scaled: x=%v size=%v", rec.x, rec.ts.Size)
	}
	if Scaled(rec, 0, 0, 1) != Renderer(rec) {
		t.Fatal("scale 1 must be a pass-through")
	}
}

func TestFadeMultipliesAlpha(t *testing.T) {
	rec := &recorder{}
	Fade(rec, 0.5).DrawPath(geometry.LinePath(geometry.Pt(0, 0), geometry.Pt(1, 0)), PathStyle{Fill: color.RGBA{200, 100, 0, 255}})
	_, _, _, a := rec.st.Fill.RGBA()
	if math.Abs(float64(a>>8)-127) > 1 {
		t.Fatalf("alpha = %d, want ~127", a>>8)
	}
}
