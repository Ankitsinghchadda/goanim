package mobject_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/scene"
	"github.com/ankitsinghchadda/goanim/core/style"
)

func TestRichTextWrapAndZLayerOrder(t *testing.T) {
	inter, err := render.Inter()
	if err != nil {
		t.Fatal(err)
	}
	mono, err := render.Mono()
	if err != nil {
		t.Fatal(err)
	}

	sc := scene.NewScene(300, 180).
		WithRenderer(render.NewCanvasRenderer(render.Options{Supersample: 1, DefaultFont: inter})).
		WithFont(style.FontSans, inter).
		WithFont(style.FontMono, mono)
	sc.BgColor = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}

	// Add green box BEFORE blue box, but assign higher ZIndex to green box so green wins at center.
	green := mobject.NewRectangle(1, 80, 80).WithStyle(style.Style{
		Sloppiness: style.SloppinessArchitect,
		FillStyle:  style.FillSolid,
		FillColor:  color.RGBA{0x10, 0xB9, 0x81, 0xFF},
	})
	blue := mobject.NewRectangle(2, 80, 80).WithStyle(style.Style{
		Sloppiness: style.SloppinessArchitect,
		FillStyle:  style.FillSolid,
		FillColor:  color.RGBA{0x25, 0x63, 0xEB, 0xFF},
	})
	sc.Add(mobject.OnLayer(green, mobject.LayerAnnotation), blue)

	rt := mobject.NewRichText(3, 240,
		mobject.TextSpan{Text: "Token ", Bold: true},
		mobject.TextSpan{Text: "INCR", Monospace: true, HighlightBg: color.RGBA{0xFE, 0xF0, 0x8A, 0xFF}},
		mobject.TextSpan{Text: " avoids race conditions cleanly."},
	).MoveTo(0, -55).WithZIndex(mobject.LayerHUD)
	sc.Add(rt)

	sc.Renderer.BeginFrame(sc.Width, sc.Height, sc.BgColor)
	sc.RenderFrame()
	img := sc.Renderer.Image().(*image.RGBA)
	center := img.RGBAAt(150, 90)
	if center.G < 150 || center.B > 150 {
		t.Fatalf("expected green LayerAnnotation box on top at center, got %+v", center)
	}
	if b := rt.Bounds(); b.Width() <= 0 || b.Height() <= 0 {
		t.Fatalf("expected non-empty RichText bounds, got %+v", b)
	}
}
