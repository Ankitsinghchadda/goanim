package transition_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/scene"
	"github.com/ankitsinghchadda/goanim/core/style"
	"github.com/ankitsinghchadda/goanim/core/transition"
)

func solidRGBA(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func TestComposeAllKindsAndEndpoints(t *testing.T) {
	red := solidRGBA(80, 60, color.RGBA{0xEF, 0x44, 0x44, 0xFF})
	blue := solidRGBA(80, 60, color.RGBA{0x3B, 0x82, 0xF6, 0xFF})

	kinds := []transition.Kind{
		transition.CrossDissolve,
		transition.SlideLeft,
		transition.SlideRight,
		transition.SlideUp,
		transition.WipeLeft,
		transition.WipeRight,
		transition.IrisOpen,
	}
	for _, k := range kinds {
		f0 := transition.Compose(red, blue, k, 0)
		f1 := transition.Compose(red, blue, k, 1)
		fMid := transition.Compose(red, blue, k, 0.5)
		if !bytes.Equal(f0.Pix, red.Pix) {
			t.Fatalf("kind %d at t=0 did not match fromImg", k)
		}
		if !bytes.Equal(f1.Pix, blue.Pix) {
			t.Fatalf("kind %d at t=1 did not match toImg", k)
		}
		if bytes.Equal(fMid.Pix, red.Pix) || bytes.Equal(fMid.Pix, blue.Pix) {
			t.Fatalf("kind %d at t=0.5 matched endpoint unexpectedly", k)
		}
	}
}

func TestPlaySceneTransition(t *testing.T) {
	sc := scene.NewScene(160, 90).WithRenderer(render.NewCanvasRenderer(render.Options{Supersample: 1}))
	sc.FPS = 10
	sc.BgColor = color.RGBA{0x09, 0x0D, 0x16, 0xFF}
	sc.Add(mobject.NewRectangle(1, 80, 60).WithStyle(style.Style{
		FillStyle: style.FillSolid, FillColor: color.RGBA{0xFF, 0x00, 0x00, 0xFF},
	}))

	var frames []*image.RGBA
	n, err := transition.Play(sc, scene.FrameWriterFunc(func(img image.Image) error {
		frames = append(frames, img.(*image.RGBA))
		return nil
	}), transition.SlideLeft, 500*time.Millisecond, func() {
		sc.Mobjects = sc.Mobjects[:0]
		sc.Add(mobject.NewRectangle(2, 80, 60).WithStyle(style.Style{
			FillStyle: style.FillSolid, FillColor: color.RGBA{0x00, 0xFF, 0x00, 0xFF},
		}))
	})
	if err != nil {
		t.Fatalf("transition.Play: %v", err)
	}
	if n != 5 || len(frames) != 5 {
		t.Fatalf("expected 5 frames, got n=%d len=%d", n, len(frames))
	}
}
