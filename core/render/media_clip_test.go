package render_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/render"
)

func makeCheckerRGBA(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.RGBA{0x10, 0x70, 0xE0, 0xFF}
			if (x/10+y/10)%2 == 0 {
				c = color.RGBA{0xF0, 0x40, 0x30, 0xFF}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func TestDrawImagePreservesSourceAndClips(t *testing.T) {
	src := makeCheckerRGBA(80, 60)
	origPix := append([]byte(nil), src.Pix...)

	r := render.NewCanvasRenderer(render.Options{Supersample: 1})
	r.BeginFrame(200, 120, color.RGBA{0x12, 0x16, 0x20, 0xFF})
	r.PushClip(geometry.RectFromCenter(geometry.Pt(0, 0), 40, 40), false)
	r.DrawImage(src, render.ImageOptions{
		X:            0,
		Y:            0,
		Width:        100,
		Height:       80,
		CornerRadius: 10,
		Opacity:      0.85,
	})
	r.PopClip()

	out := r.Image().(*image.RGBA)
	if !bytes.Equal(origPix, src.Pix) {
		t.Fatalf("DrawImage mutated caller's source image pixels")
	}
	// Outside clip rect at corner (x=10, y=10 in top-left pixel coords -> user (-90, 50))
	c := out.RGBAAt(10, 10)
	if c.R != 0x12 || c.G != 0x16 || c.B != 0x20 {
		t.Fatalf("expected clipped corner to remain background, got %+v", c)
	}
	// Inside clip rect center (100, 60) should be non-background
	mid := out.RGBAAt(100, 60)
	if mid.R == 0x12 && mid.G == 0x16 && mid.B == 0x20 {
		t.Fatalf("expected center pixel to contain drawn image, got background %+v", mid)
	}
}

func TestClipPathAndText(t *testing.T) {
	inter, err := render.Inter()
	if err != nil {
		t.Fatalf("Inter: %v", err)
	}
	mono, err := render.Mono()
	if err != nil {
		t.Fatalf("Mono: %v", err)
	}
	if w, ok := render.MeasureTextBold(mono, "rateLimit()", 48, true); !ok || w <= 0 {
		t.Fatalf("MeasureTextBold failed: ok=%v w=%v", ok, w)
	}

	r := render.NewCanvasRenderer(render.Options{Supersample: 1, DefaultFont: inter})
	r.BeginFrame(200, 100, color.RGBA{0xFF, 0xFF, 0xFF, 0xFF})
	r.PushClip(geometry.Rect{Min: geometry.Pt(-20, -20), Max: geometry.Pt(20, 20)}, false)
	r.DrawPath(geometry.RectanglePath(-80, -40, 160, 80, 0), render.PathStyle{
		Fill: color.RGBA{0xFF, 0x00, 0x00, 0xFF},
	})
	r.DrawText("Clipped Bold Title", 0, 0, render.TextStyle{
		Face:     mono,
		Size:     44,
		Color:    color.RGBA{0x00, 0x00, 0x00, 0xFF},
		Bold:     true,
		Align:    render.AlignCenter,
		Baseline: render.BaselineMiddle,
	})
	r.PopClip()

	out := r.Image().(*image.RGBA)
	// Outside clip rect (x=5, y=5 in pixel coords) must be white
	if c := out.RGBAAt(5, 5); c.R != 0xFF || c.G != 0xFF || c.B != 0xFF {
		t.Fatalf("expected outside clip pixel to stay white, got %+v", c)
	}
	// Inside clip rect near edge (x=85, y=40 -> user (-15, 10)) should be red fill
	if c := out.RGBAAt(85, 40); c.R < 200 || c.G > 60 {
		t.Fatalf("expected inside clip pixel to be red, got %+v", c)
	}
}
