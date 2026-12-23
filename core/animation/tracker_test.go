package animation_test

import (
	"math"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/animation/easing"
)

func TestValueTrackerAndTween(t *testing.T) {
	vt := animation.NewValueTracker(10)
	anim := vt.AnimateTo(110, time.Second, easing.Linear)
	anim.Apply(0.5)
	if math.Abs(vt.Value()-60) > 1e-6 {
		t.Fatalf("expected tracker=60 at t=0.5, got %v", vt.Value())
	}
	anim.Apply(1.0)
	if math.Abs(vt.Value()-110) > 1e-6 {
		t.Fatalf("expected tracker=110 at t=1.0, got %v", vt.Value())
	}

	var got float64
	tw := animation.Tween(time.Second, easing.OutQuad, func(p float64) { got = p })
	tw.Apply(0.5)
	if got <= 0.5 || got >= 1.0 {
		t.Fatalf("expected OutQuad(0.5) in (0.5, 1.0), got %v", got)
	}
}
