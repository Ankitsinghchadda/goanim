package render

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers/rasterizer"
	"golang.org/x/image/draw"
)

// DrawPath converts strokes to fill outlines at record time (so
// rasterization can run on worker goroutines). This test proves the
// conversion is pixel-identical to letting the rasterizer stroke the
// path itself at raster time — same dash scaling, same tolerance,
// same fill/stroke order.
func TestRecordTimeStrokeMatchesRasterTimeStroke(t *testing.T) {
	mkPath := func() *geometry.Path {
		p := &geometry.Path{}
		p.MoveTo(-80, -40)
		p.CurveTo(-40, 60, 40, -60, 80, 40)
		p.LineTo(90, -30)
		p.Close()
		return p
	}
	styles := []PathStyle{
		{Stroke: color.RGBA{200, 30, 30, 255}, StrokeWidth: 6, StrokeCap: CapRound, StrokeJoin: JoinRound},
		{Stroke: color.RGBA{30, 30, 200, 255}, StrokeWidth: 4, Fill: color.RGBA{240, 220, 100, 255}},
		{Stroke: color.RGBA{20, 120, 20, 200}, StrokeWidth: 3, DashArray: []float64{8, 5}, DashOffset: 2},
	}

	for ss := 1; ss <= 2; ss++ {
		// New path: CanvasRenderer with record-time conversion.
		r := NewCanvasRenderer(Options{Supersample: ss})
		r.BeginFrame(200, 120, color.White)
		for _, st := range styles {
			r.DrawPath(mkPath(), st)
		}
		got := r.Image().(*image.RGBA)

		// Reference: record stroke-styled layers verbatim (the old
		// DrawPath behavior) and rasterize the way Image used to.
		ref := canvas.New(200, 120)
		for _, st := range styles {
			cp := r.buildPath(mkPath())
			cs := canvas.Style{
				StrokeCapper: toCapper(st.StrokeCap),
				StrokeJoiner: toJoiner(st.StrokeJoin),
			}
			if st.Fill != nil {
				cs.Fill = canvas.Paint{Color: toRGBA(st.Fill)}
			}
			cs.Stroke = canvas.Paint{Color: toRGBA(st.Stroke)}
			cs.StrokeWidth = st.StrokeWidth
			if len(st.DashArray) > 0 {
				cs.Dashes = append([]float64(nil), st.DashArray...)
				cs.DashOffset = st.DashOffset
			}
			ref.RenderPath(cp, cs, r.worldTransform())
		}
		img := rasterizer.Draw(ref, canvas.DPMM(float64(ss)), canvas.DefaultColorSpace)
		want := image.NewRGBA(img.Bounds())
		draw.Draw(want, want.Rect, &image.Uniform{C: toRGBA(color.White)}, image.Point{}, draw.Src)
		draw.Draw(want, want.Rect, img, img.Bounds().Min, draw.Over)
		if ss > 1 {
			finalRect := image.Rect(0, 0, 200, 120)
			final := image.NewRGBA(finalRect)
			draw.BiLinear.Scale(final, finalRect, want, want.Rect, draw.Src, nil)
			want = final
		}

		if !bytes.Equal(got.Pix, want.Pix) {
			diff := 0
			for i := range got.Pix {
				if got.Pix[i] != want.Pix[i] {
					diff++
				}
			}
			t.Fatalf("supersample=%d: record-time stroke conversion changed %d/%d pixel bytes", ss, diff, len(got.Pix))
		}
	}
}
