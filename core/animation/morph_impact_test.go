package animation

import (
	"math"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/mobject"
)

// Morph end states: source hidden + target revealed at t=1; reversed
// at t=0; both hidden mid-flight (the MorphShape owns those frames).
func TestMorphRevealHandoff(t *testing.T) {
	sq := mobject.NewRectangle(1, 100, 100).MoveTo(-100, 0)
	ci := mobject.NewEllipse(2, 60, 60).MoveTo(100, 0)
	ci.SetReveal(0)

	m := Morph(sq, ci, time.Second)
	m.Apply(0.5)
	if sq.Reveal() != 0 || ci.Reveal() != 0 {
		t.Fatalf("mid-morph: reveals = %v, %v; want both 0", sq.Reveal(), ci.Reveal())
	}
	m.Apply(1)
	if sq.Reveal() != 0 || ci.Reveal() != 1 {
		t.Fatalf("after morph: reveals = %v, %v; want 0, 1", sq.Reveal(), ci.Reveal())
	}
	m.Apply(0)
	if sq.Reveal() != 1 || ci.Reveal() != 0 {
		t.Fatalf("seek to 0: reveals = %v, %v; want 1, 0", sq.Reveal(), ci.Reveal())
	}
}

// Shake must end exactly at the start position, and actually move
// in between.
func TestShakeRestoresPosition(t *testing.T) {
	b := mobject.NewRectangle(1, 10, 10).MoveTo(40, 50)
	s := Shake(b, 12, time.Second)
	s.Apply(0.05)
	x, y := b.Position()
	if x == 40 && y == 50 {
		t.Fatal("shake did not displace the target")
	}
	s.Apply(1)
	x, y = b.Position()
	if x != 40 || y != 50 {
		t.Fatalf("after shake: (%v, %v), want (40, 50)", x, y)
	}
}

// ThrowTo follows a parabolic arc: midpoint sits arcHeight above the
// straight line, endpoints are exact.
func TestThrowToArc(t *testing.T) {
	b := mobject.NewRectangle(1, 10, 10).MoveTo(0, 0)
	a := ThrowTo(b, 200, 0, 80, time.Second)
	a.Apply(0.5)
	x, y := b.Position()
	if math.Abs(x-100) > 1e-9 || math.Abs(y-80) > 1e-9 {
		t.Fatalf("apex = (%v, %v), want (100, 80)", x, y)
	}
	a.Apply(1)
	x, y = b.Position()
	if x != 200 || y != 0 {
		t.Fatalf("landing = (%v, %v), want (200, 0)", x, y)
	}
}

// Pulse returns to the base scale at t=1.
func TestPulseSettles(t *testing.T) {
	b := mobject.NewRectangle(1, 10, 10)
	p := Pulse(b, 1.4, time.Second)
	p.Apply(0.5)
	if b.VisualScale() <= 1.01 {
		t.Fatalf("mid-pulse scale = %v, want > 1", b.VisualScale())
	}
	p.Apply(1)
	if math.Abs(b.VisualScale()-1) > 1e-9 {
		t.Fatalf("after pulse scale = %v, want 1", b.VisualScale())
	}
}
