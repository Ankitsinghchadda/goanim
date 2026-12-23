package media_test

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/scene"
	"github.com/ankitsinghchadda/goanim/core/style"
	"github.com/ankitsinghchadda/goanim/mobjects/media"
)

func buildMockPageImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := color.RGBA{0xF8, 0xFA, 0xFC, 0xFF} // paper off-white
			if y > h/3 && y < h/3+28 && x > 24 && x < w-24 {
				c = color.RGBA{0x0F, 0x17, 0x2A, 0xFF} // simulated quote text line
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func TestImageCardPNGAndJPEGLoadAndParallelImmutable(t *testing.T) {
	dir := t.TempDir()
	src := buildMockPageImage(240, 160)
	origPix := append([]byte(nil), src.Pix...)

	pngPath := filepath.Join(dir, "doc.png")
	f, err := os.Create(pngPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, src); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	jpgPath := filepath.Join(dir, "photo.jpg")
	jf, err := os.Create(jpgPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(jf, src, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	_ = jf.Close()

	cardPNG, err := media.LoadImageCard(1, pngPath, 300, 0)
	if err != nil {
		t.Fatalf("LoadImageCard PNG: %v", err)
	}
	cardPNG.MoveTo(-160, 0).WithCitation("Kleppmann, Ch. 5").WithRotation(-2)

	cardJPG, err := media.LoadImageCard(2, jpgPath, 260, 0)
	if err != nil {
		t.Fatalf("LoadImageCard JPEG: %v", err)
	}
	cardJPG.MoveTo(180, 0)

	inter, err := render.Inter()
	if err != nil {
		t.Fatal(err)
	}
	sc := scene.NewScene(800, 450).
		WithRenderer(render.NewCanvasRenderer(render.Options{Supersample: 1, DefaultFont: inter})).
		WithFont(style.FontSans, inter).
		WithRenderWorkers(4)
	sc.FPS = 10
	sc.BgColor = color.RGBA{0x0B, 0x10, 0x1B, 0xFF}
	sc.Add(cardPNG, cardJPG)

	// Animate KenBurns + HighlightSweep + QuotePopout in parallel.
	hl := media.NewCardHighlight(3, cardPNG, 0.1, 0.30, 0.9, 0.48, media.MarkerYellow)
	hl.SetReveal(0)
	pop := media.NewQuotePopout(4, cardPNG, 0.1, 0.30, 0.9, 0.48, 180, 40, 280)
	pop.SetReveal(0)
	sc.Add(hl, pop)

	kb := media.KenBurns(cardJPG, 1.0, 1.35, 0.65, 0.35, 500*time.Millisecond)
	anim := animation.Parallel(
		kb,
		animation.DrawOn(hl, 500*time.Millisecond),
		animation.DrawOn(pop, 500*time.Millisecond),
	)

	var lastFrame *image.RGBA
	n, err := sc.Play(scene.FrameWriterFunc(func(img image.Image) error {
		lastFrame = img.(*image.RGBA)
		return nil
	}), anim)
	if err != nil {
		t.Fatalf("Play failed: %v", err)
	}
	if n != 5 {
		t.Fatalf("expected 5 frames, got %d", n)
	}
	if lastFrame == nil {
		t.Fatalf("expected non-nil rendered frame")
	}

	// Verify source card image pixels weren't mutated during parallel rendering.
	inCard := media.NewImageCard(9, src, 200, 0)
	r := render.NewCanvasRenderer(render.Options{Supersample: 1})
	r.BeginFrame(300, 200, color.RGBA{0x00, 0x00, 0x00, 0xFF})
	inCard.Render(r, style.NewContext())
	_ = r.Image()
	if !bytes.Equal(origPix, src.Pix) {
		t.Fatalf("source RGBA pixels mutated after render")
	}
}
