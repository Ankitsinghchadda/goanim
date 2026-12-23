package ui_test

import (
	"image/color"
	"testing"

	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
	"github.com/ankitsinghchadda/goanim/mobjects/ui"
)

func TestSectionHeaderAndStatCard(t *testing.T) {
	ctx := style.NewContext()
	ctx.Fonts[style.FontSans] = render.DefaultInter()
	ctx.Fonts[style.FontHeadline] = render.DefaultDisplay()

	sh := ui.NewSectionHeader(1, "CHAPTER 01 · RATE LIMITING", "Token Bucket vs Leaky Bucket").
		MoveTo(0, 140)
	sc := ui.NewStatCard(2, "PEAK BOT FLOOD", "50,000", "req/s", "+4,900% SPIKE", 460, 260).
		MoveTo(0, -40).
		WithAccent(color.RGBA{0xF8, 0x71, 0x71, 0xFF})

	r := render.NewCanvasRenderer(render.Options{Supersample: 1, DefaultFont: render.DefaultInter()})
	r.BeginFrame(800, 480, color.RGBA{0x09, 0x0D, 0x16, 0xFF})
	sh.Render(r, ctx)
	sc.Render(r, ctx)
	if r.Image() == nil {
		t.Fatalf("expected non-nil UI frame")
	}
}
