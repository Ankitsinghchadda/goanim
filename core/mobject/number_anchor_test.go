package mobject_test

import (
	"image/color"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

func TestAnimatedNumberCountToAndAnchor(t *testing.T) {
	inter, err := render.Inter()
	if err != nil {
		t.Fatal(err)
	}
	num := mobject.NewAnimatedNumber(1, 0).
		WithSuffix(" req/s").
		WithThresholds(
			mobject.NumberThreshold{Min: 0, Color: color.RGBA{0x4A, 0xDE, 0x80, 0xFF}},
			mobject.NumberThreshold{Min: 30000, Color: color.RGBA{0xF8, 0x71, 0x71, 0xFF}},
		)
	anim := animation.CountTo(num, 50000, time.Second)
	anim.Apply(1.0)
	if got := num.Formatted(); got != "50,000 req/s" {
		t.Fatalf("expected %q, got %q", "50,000 req/s", got)
	}

	anc := mobject.NewAnchor(geometry.RectFromCenter(geometry.Pt(10, 20), 40, 16))
	if ax, ay := anc.Position(); ax != 10 || ay != 20 {
		t.Fatalf("unexpected anchor pos (%v, %v)", ax, ay)
	}

	r := render.NewCanvasRenderer(render.Options{Supersample: 1, DefaultFont: inter})
	r.BeginFrame(300, 120, color.Black)
	num.Render(r, style.NewContext())
	anc.Render(r, style.NewContext())
	if r.Image() == nil {
		t.Fatalf("expected non-nil image")
	}
}
