package rig

import (
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/mobject"
)

// Walking the whole gag to t=1 must leave the target at the throw
// destination (erased) and the hand released and erased.
func TestYeetEndState(t *testing.T) {
	h := NewHand(7).WithAngle(200).WithGrip(0).MoveTo(900, 200)
	target := NewHand(9).MoveTo(-200, -40) // any Positioner+SetReveal works; Hand is handy

	gag := Yeet(h, target, 1100, 650, YeetOptions{})
	// Drive like the player does: walk the sequence children in order.
	seq := gag.(animation.SequenceLike)
	for _, child := range seq.Sequence() {
		for i := 0; i <= 10; i++ {
			child.Apply(float64(i) / 10)
		}
	}

	x, y := target.Position()
	if x != 1100 || y != 650 {
		t.Fatalf("target landed at (%v, %v), want (1100, 650)", x, y)
	}
	if target.Reveal() != 0 {
		t.Fatalf("target reveal = %v, want 0 (erased mid-flight)", target.Reveal())
	}
	if h.Reveal() != 0 {
		t.Fatalf("hand reveal = %v, want 0 (slid out of frame)", h.Reveal())
	}
	if h.Grip() != 0 {
		t.Fatalf("grip = %v, want 0 (released)", h.Grip())
	}
}

// KeepTarget leaves the target visible at the destination.
func TestYeetKeepTarget(t *testing.T) {
	h := NewHand(7).WithAngle(200).MoveTo(900, 200)
	target := NewHand(9).MoveTo(-200, -40)
	gag := Yeet(h, target, -900, 500, YeetOptions{KeepTarget: true}) // throw LEFT
	seq := gag.(animation.SequenceLike)
	for _, child := range seq.Sequence() {
		for i := 0; i <= 10; i++ {
			child.Apply(float64(i) / 10)
		}
	}
	x, _ := target.Position()
	if x != -900 {
		t.Fatalf("leftward throw landed at x=%v, want -900", x)
	}
	if target.Reveal() != 1 {
		t.Fatalf("KeepTarget: reveal = %v, want 1", target.Reveal())
	}

	// OnRelease must fire (Apply reaches t=1 inside the fling beat).
	probe := &probeAnim{}
	h2 := NewHand(7).WithAngle(200).MoveTo(900, 200)
	target2 := NewHand(9).MoveTo(-200, -40)
	gag2 := Yeet(h2, target2, 1100, 650, YeetOptions{OnRelease: probe})
	for _, child := range gag2.(animation.SequenceLike).Sequence() {
		for i := 0; i <= 10; i++ {
			child.Apply(float64(i) / 10)
		}
	}
	if !probe.fired {
		t.Fatal("OnRelease never fired")
	}
}

type probeAnim struct{ fired bool }

func (p *probeAnim) Apply(t float64) {
	if t > 0 {
		p.fired = true
	}
}
func (p *probeAnim) Duration() time.Duration    { return 100 * time.Millisecond }
func (p *probeAnim) Targets() []mobject.Mobject { return nil }
