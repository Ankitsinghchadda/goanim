package animation

import (
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// fakeBox is a minimal Positioner for exercising composites without a
// renderer.
type fakeBox struct {
	x, y float64
	st   style.Style
}

func (f *fakeBox) Render(render.Renderer, style.Context) {}
func (f *fakeBox) Bounds() geometry.Rect                 { return geometry.Rect{} }
func (f *fakeBox) Children() []mobject.Mobject           { return nil }
func (f *fakeBox) Seed() int64                           { return 0 }
func (f *fakeBox) Style() *style.Style                   { return &f.st }
func (f *fakeBox) SetStyle(s style.Style)                { f.st = s }
func (f *fakeBox) Position() (float64, float64)          { return f.x, f.y }
func (f *fakeBox) SetPosition(x, y float64)              { f.x, f.y = x, y }

// Two MoveTo on the same target inside one Sequence must chain: the
// second move starts from the first one's destination, and the first
// child's end-state snap must not clobber the second child's motion.
func TestSequenceChainedMoveTo(t *testing.T) {
	b := &fakeBox{}
	seq := Sequence(
		MoveTo(b, 10, 0, time.Second),
		MoveTo(b, 10, 20, time.Second),
	)

	// Midway through the second child.
	seq.Apply(0.75)
	if b.x != 10 {
		t.Fatalf("x = %v, want 10 (first move's end state)", b.x)
	}
	if b.y <= 0 || b.y >= 20 {
		t.Fatalf("y = %v, want strictly between 0 and 20 — the second MoveTo was clobbered by the earlier child's end-state snap", b.y)
	}

	seq.Apply(1)
	if b.x != 10 || b.y != 20 {
		t.Fatalf("end state = (%v, %v), want (10, 20)", b.x, b.y)
	}
}

// Shift resolves its delta from wherever the target is when the shift
// BEGINS, so it composes after a MoveTo in the same Sequence.
func TestSequenceMoveThenShift(t *testing.T) {
	b := &fakeBox{}
	seq := Sequence(
		MoveTo(b, 10, 0, time.Second),
		Shift(b, 5, 5, time.Second),
	)
	seq.Apply(1)
	if b.x != 15 || b.y != 5 {
		t.Fatalf("end state = (%v, %v), want (15, 5)", b.x, b.y)
	}
}

// Seeking backwards after a forward apply must remain stable (the
// timeline may seek; captured start states are captured once).
func TestSequenceSeekBackwards(t *testing.T) {
	b := &fakeBox{}
	seq := Sequence(
		MoveTo(b, 10, 0, time.Second),
		MoveTo(b, 10, 20, time.Second),
	)
	seq.Apply(0.9)
	seq.Apply(0.25) // back into the first child
	if b.y != 0 {
		t.Fatalf("y = %v, want 0 while first child is active", b.y)
	}
	if b.x <= 0 || b.x > 10 {
		t.Fatalf("x = %v, want within (0, 10] during first move", b.x)
	}
	seq.Apply(1)
	if b.x != 10 || b.y != 20 {
		t.Fatalf("end state = (%v, %v), want (10, 20)", b.x, b.y)
	}
}
