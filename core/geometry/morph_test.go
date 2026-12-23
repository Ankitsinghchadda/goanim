package geometry

import (
	"math"
	"testing"
)

// Mid-morph bounds must sit between the endpoints' bounds, and the
// path must stay closed for closed inputs.
func TestMorphPathsRectToEllipse(t *testing.T) {
	from := RectanglePath(-150, -50, 100, 100, 0) // centered (-100, 0)
	to := EllipsePath(100, 0, 60, 60)

	mid := MorphPaths(from, to, 0.5)
	b := mid.Bounds()
	cx := (b.Min.X + b.Max.X) / 2
	if cx < -60 || cx > 60 {
		t.Fatalf("mid-morph center x = %v, want roughly 0 (between -100 and 100)", cx)
	}
	closed := false
	for _, c := range mid.Cmds {
		if c.Kind == CmdClose {
			closed = true
		}
	}
	if !closed {
		t.Fatal("morph of two closed shapes lost the Close")
	}

	if got := MorphPaths(from, to, 0); got != from {
		t.Fatal("t=0 must return the source path")
	}
	if got := MorphPaths(from, to, 1); got != to {
		t.Fatal("t=1 must return the target path")
	}
}

// Morphing between paths with different subpath counts must not
// panic, and the surplus subpath should collapse toward its centroid.
func TestMorphPathsSubpathMismatch(t *testing.T) {
	from := NewPath()
	from.MoveTo(0, 0)
	from.LineTo(100, 0)
	from.LineTo(100, 100)
	from.Close()
	// second subpath (a small square hole)
	from.MoveTo(40, 40)
	from.LineTo(60, 40)
	from.LineTo(60, 60)
	from.Close()

	to := EllipsePath(0, 0, 50, 50)

	near1 := MorphPaths(from, to, 0.95)
	// The collapsed subpath's points should be tightly clustered.
	subs := flattenForMorph(near1)
	if len(subs) != 2 {
		t.Fatalf("expected 2 subpaths near t=1, got %d", len(subs))
	}
	spread := subs[1].pts
	b0 := spread[0]
	maxD := 0.0
	for _, p := range spread {
		if d := math.Hypot(p.X-b0.X, p.Y-b0.Y); d > maxD {
			maxD = d
		}
	}
	if maxD > 10 {
		t.Fatalf("surplus subpath spread = %v near t=1, want collapsed (< 10)", maxD)
	}
}

// Winding alignment: a CW and a CCW loop must morph without the
// inside-out flip (mid-morph area stays positive and substantial).
func TestMorphPathsWindingAlignment(t *testing.T) {
	ccw := EllipsePath(0, 0, 50, 50)
	cw := NewPath()
	cw.MoveTo(-50, -50)
	cw.LineTo(-50, 50) // counter order → opposite winding vs rect helper
	cw.LineTo(50, 50)
	cw.LineTo(50, -50)
	cw.Close()

	mid := MorphPaths(cw, ccw, 0.5)
	subs := flattenForMorph(mid)
	area := math.Abs(signedArea(subs[0].pts))
	// Half-way between a 100×100 square (10000) and a r=50 circle
	// (~7854) should stay near ~8900 — an inside-out twist collapses it.
	if area < 5000 {
		t.Fatalf("mid-morph |area| = %v — shape twisted inside-out", area)
	}
}
