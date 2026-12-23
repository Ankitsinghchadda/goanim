package cs_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
	"github.com/ankitsinghchadda/goanim/mobjects/cs"
)

func TestSequenceStreamAndArrayRender(t *testing.T) {
	inter, err := render.Inter()
	if err != nil {
		t.Fatal(err)
	}
	ctx := style.NewContext()
	ctx.Fonts[style.FontSans] = inter

	sd := cs.NewSequenceDiagram(1, []string{"GW A", "Redis", "GW B"}, 680, 400).
		AddMessage(0, 1, "GET tokens -> 1", color.RGBA{0x22, 0xD3, 0xEE, 0xFF}, false).
		AddMessage(2, 1, "GET tokens -> 1", color.RGBA{0xF8, 0x71, 0x71, 0xFF}, false).
		AddMessage(1, 1, "Lua atomic", color.RGBA{0x4A, 0xDE, 0x80, 0xFF}, false).
		AddBracket(0, 1, "Race window!", color.RGBA{0xFB, 0xBF, 0x24, 0xFF})
	sd.PlayMessagesAnim(600 * time.Millisecond).Apply(0.85)

	ps := cs.NewPacketStream(2, geometry.Pt(-300, -240), geometry.Pt(300, -240), 10, color.RGBA{0x4A, 0xDE, 0x80, 0xFF}).
		WithDropAt(0.55, 0.5, color.RGBA{0xF8, 0x71, 0x71, 0xFF}).
		WithSpread(20)
	ps.FlowAnim(2.0, time.Second).Apply(0.4)

	arr := cs.NewDataArray(3, []string{"t1", "t2", "t3", "--"}, 96, 68).
		MoveTo(0, 260).
		WithHighlight(0, color.RGBA{0x22, 0xD3, 0xEE, 0xFF}).
		WithPointer(0, "head", true, color.RGBA{0x22, 0xD3, 0xEE, 0xFF}).
		WithPointer(2, "tail", false, color.RGBA{0xFB, 0xBF, 0x24, 0xFF})

	r := render.NewCanvasRenderer(render.Options{Supersample: 1, DefaultFont: inter})
	r.BeginFrame(960, 720, color.RGBA{0x09, 0x0D, 0x16, 0xFF})
	sd.Render(r, ctx)
	ps.Render(r, ctx)
	arr.Render(r, ctx)
	if r.Image() == nil {
		t.Fatalf("expected non-nil rendered CS diagram image")
	}
}
