package charts_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
	"github.com/ankitsinghchadda/goanim/mobjects/charts"
)

func TestChartsRenderAndAnimate(t *testing.T) {
	inter, err := render.Inter()
	if err != nil {
		t.Fatal(err)
	}
	ctx := style.NewContext()
	ctx.Fonts[style.FontSans] = inter

	bc := charts.NewBarChart(1, []charts.BarItem{
		{Label: "Fixed", Value: 200, Color: color.RGBA{0xF8, 0x71, 0x71, 0xFF}, Highlight: true},
		{Label: "Sliding", Value: 100, Color: color.RGBA{0x4A, 0xDE, 0x80, 0xFF}},
	}, 500, 320).WithTitle("Burst Peak").WithThreshold(100, "LIMIT", color.RGBA{0xFB, 0xBF, 0x24, 0xFF})
	ba := bc.AnimateValues([]float64{240, 99}, 500*time.Millisecond)
	ba.Apply(1.0)

	sp := charts.NewSparkline(2, "Gateway RPS", []float64{10, 22, 18, 95, 130, 80}, 500, 280).
		WithThreshold(100, "DROP", color.RGBA{0xF8, 0x71, 0x71, 0xFF}).WithUnit("k")
	sp.SetReveal(0.75)

	g := charts.NewGauge(3, "Redis CPU", 0, 100, 15, 110).WithUnit("%")
	animation.CountTo(g, 92, 500*time.Millisecond).Apply(1.0)
	if g.Value() != 92 {
		t.Fatalf("expected gauge value=92, got %v", g.Value())
	}

	tbl := charts.NewCompareTable(4, []string{"Algo", "RAM", "Burst"}, [][]string{
		{"Fixed Window", "O(1)", "✗ 2x bug"},
		{"Token Bucket", "O(1)", "✓ Smooth"},
	}, 620)
	tbl.RevealRowsAnim(400 * time.Millisecond).Apply(0.6)
	tbl.SetHighlightCell(1, 2)

	r := render.NewCanvasRenderer(render.Options{Supersample: 1, DefaultFont: inter})
	r.BeginFrame(1000, 800, color.RGBA{0x09, 0x0D, 0x16, 0xFF})
	bc.Render(r, ctx)
	sp.Render(r, ctx)
	g.Render(r, ctx)
	tbl.Render(r, ctx)
	if r.Image() == nil {
		t.Fatalf("expected non-nil rendered charts image")
	}
}
