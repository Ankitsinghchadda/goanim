package rig

import (
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
)

// The yeet gag: the sketchy hand swoops in, clamps onto a service,
// plucks it out of the diagram, winds up, and FLINGS it offscreen —
// the signature beat of the funny system-design videos. This file is
// the canonical, reusable version of the choreography first hand-tuned
// in examples/sysdesign_throwhand.

// YeetTarget is anything the hand can grab and fling: positionable
// (rides the grip) and revealable (erased as it flies). The
// systemdesign mobjects (Client, Server, Database) all qualify.
type YeetTarget interface {
	animation.Positioner
	SetReveal(t float64)
}

// YeetOptions tunes the gag. Zero values take the noted defaults —
// rig.Yeet(h, server, 1900, 900, rig.YeetOptions{}) just works.
type YeetOptions struct {
	// GripOffset is where the hand's grip point lands relative to the
	// target's center (mirrored horizontally when throwing left).
	// Default {44, 20} — the hand clamps the upper corner of a box.
	GripOffset geometry.Point
	// Lift is how high the target is plucked before the windup.
	// Default 160.
	Lift float64
	// ArcHeight is the thrown target's apex above its straight flight
	// line. Default 220.
	ArcHeight float64
	// OnRelease plays the moment the hand lets go — pass
	// cam.Shake(8, 400*time.Millisecond) for the impact kick.
	OnRelease animation.Animation
	// KeepTarget leaves the target visible after the throw (it lands
	// at the throw destination instead of being erased mid-flight).
	KeepTarget bool
}

// Yeet returns the full gag as one Animation: swoop → grip → pluck →
// windup → fling (release at 55% of the whip) → hand exits frame.
//
// Build it AFTER the diagram is laid out — the choreography is
// computed from the target's position at construction. Throw
// destination (toX, toY) is usually offscreen.
func Yeet(h *Hand, target YeetTarget, toX, toY float64, opts YeetOptions) animation.Animation {
	const ms = time.Millisecond
	if opts.GripOffset == (geometry.Point{}) {
		opts.GripOffset = geometry.Pt(44, 20)
	}
	if opts.Lift == 0 {
		opts.Lift = 160
	}
	if opts.ArcHeight == 0 {
		opts.ArcHeight = 220
	}

	tx, ty := target.Position()
	dir := 1.0
	if toX < tx {
		dir = -1
	}
	grip := geometry.Pt(tx+dir*opts.GripOffset.X, ty+opts.GripOffset.Y)
	// While held, the target sits at grip + (dx, dy).
	dx, dy := -dir*opts.GripOffset.X, -opts.GripOffset.Y
	baseAngle := h.AngleDeg()

	// Fling geometry: the hand whips most of the way toward the throw
	// and follows through past it; the target releases mid-whip.
	const releaseAt = 0.55
	windup := geometry.Pt(grip.X-260*dir, grip.Y+opts.Lift-120)
	whipTo := geometry.Pt(windup.X+(toX-windup.X)*0.8, windup.Y+(toY-windup.Y)*0.8)
	exitTo := geometry.Pt(toX+200*dir, toY)

	flingDur := 360 * ms
	fling := []animation.Animation{
		yeetArc(h, whipTo.X, whipTo.Y, 240, flingDur, easing.InCubic),
		HandPointTo(h, baseAngle+36*dir, flingDur, easing.InCubic),
		flingHold(h, target, dx, dy, releaseAt, toX, toY, opts.ArcHeight, flingDur),
		gripRelease(h, releaseAt, flingDur),
	}
	if !opts.KeepTarget {
		fling = append(fling, animation.Erase(target, flingDur))
	}
	if opts.OnRelease != nil {
		delay := time.Duration(releaseAt * float64(flingDur))
		fling = append(fling, animation.Sequence(animation.Wait(delay), opts.OnRelease))
	}

	return animation.Sequence(
		// 1 — swoop in onto the target.
		yeetArc(h, grip.X, grip.Y, 140, 420*ms, easing.OutCubic),
		// 2 — clamp the fist shut around it.
		animation.Parallel(
			HandGrip(h, 1, 220*ms, easing.OutBack),
			HandHold(h, target, 220*ms, dx, dy),
		),
		// 3 — pluck it up out of the diagram.
		animation.Parallel(
			yeetArc(h, grip.X+20*dir, grip.Y+opts.Lift, 90, 300*ms, easing.OutCubic),
			HandHold(h, target, 300*ms, dx, dy),
		),
		// 4 — anticipation: cock back away from the throw.
		animation.Parallel(
			yeetArc(h, windup.X, windup.Y, 40, 220*ms, easing.OutQuad),
			HandPointTo(h, baseAngle-26*dir, 220*ms, easing.OutQuad),
			HandHold(h, target, 220*ms, dx, dy),
		),
		// 5 — the fling.
		animation.Parallel(fling...),
		// 6 — the hand follows through and slides out of frame.
		animation.Parallel(
			yeetArc(h, exitTo.X, exitTo.Y, 60, 300*ms, easing.InCubic),
			animation.Erase(h, 280*ms),
		),
	)
}

// yeetArc moves a Positioner to (toX, toY) along an arched path —
// eased horizontally, with a sine bump of the given apex. Start is
// captured at first Apply so beats chain.
type yeetArcAnim struct {
	obj      animation.Positioner
	from     geometry.Point
	toX, toY float64
	apex     float64
	dur      time.Duration
	ease     easing.Func
	captured bool
}

func yeetArc(obj animation.Positioner, toX, toY, apex float64, dur time.Duration, ease easing.Func) animation.Animation {
	return &yeetArcAnim{obj: obj, toX: toX, toY: toY, apex: apex, dur: dur, ease: ease}
}

func (a *yeetArcAnim) Apply(t float64) {
	t = clamp01t(t)
	if !a.captured {
		x, y := a.obj.Position()
		a.from = geometry.Pt(x, y)
		a.captured = true
	}
	e := a.ease(t)
	a.obj.SetPosition(
		a.from.X+(a.toX-a.from.X)*e,
		a.from.Y+(a.toY-a.from.Y)*e+a.apex*math.Sin(math.Pi*t),
	)
}
func (a *yeetArcAnim) Duration() time.Duration    { return a.dur }
func (a *yeetArcAnim) Targets() []mobject.Mobject { return []mobject.Mobject{a.obj} }

// flingHold pins the target to the hand's grip point until releaseAt,
// then lets it fly on its own ballistic arc to (toX, toY).
type flingHoldAnim struct {
	h         *Hand
	obj       animation.Positioner
	dx, dy    float64
	releaseAt float64
	toX, toY  float64
	arc       float64
	dur       time.Duration
	releasePt geometry.Point
	released  bool
}

func flingHold(h *Hand, obj animation.Positioner, dx, dy, releaseAt, toX, toY, arc float64, dur time.Duration) animation.Animation {
	return &flingHoldAnim{h: h, obj: obj, dx: dx, dy: dy, releaseAt: releaseAt, toX: toX, toY: toY, arc: arc, dur: dur}
}

func (a *flingHoldAnim) Apply(t float64) {
	t = clamp01t(t)
	if t < a.releaseAt {
		p := a.h.GripPoint()
		a.obj.SetPosition(p.X+a.dx, p.Y+a.dy)
		a.released = false
		return
	}
	if !a.released {
		p := a.h.GripPoint()
		a.releasePt = geometry.Pt(p.X+a.dx, p.Y+a.dy)
		a.released = true
	}
	// Remap [releaseAt, 1] → [0, 1]: free flight to the destination.
	u := (t - a.releaseAt) / (1 - a.releaseAt)
	e := easing.InCubic(u)
	a.obj.SetPosition(
		a.releasePt.X+(a.toX-a.releasePt.X)*e,
		a.releasePt.Y+(a.toY-a.releasePt.Y)*e+a.arc*math.Sin(math.Pi*u),
	)
}
func (a *flingHoldAnim) Duration() time.Duration    { return a.dur }
func (a *flingHoldAnim) Targets() []mobject.Mobject { return []mobject.Mobject{a.obj} }

// gripRelease keeps the fist closed until releaseAt, then snaps it
// open — the hand letting go as it follows through.
type gripReleaseAnim struct {
	h         *Hand
	releaseAt float64
	dur       time.Duration
}

func gripRelease(h *Hand, releaseAt float64, dur time.Duration) animation.Animation {
	return &gripReleaseAnim{h: h, releaseAt: releaseAt, dur: dur}
}

func (a *gripReleaseAnim) Apply(t float64) {
	t = clamp01t(t)
	if t < a.releaseAt {
		a.h.SetGrip(1)
		return
	}
	u := (t - a.releaseAt) / (1 - a.releaseAt)
	a.h.SetGrip(1 - easing.OutCubic(u))
}
func (a *gripReleaseAnim) Duration() time.Duration    { return a.dur }
func (a *gripReleaseAnim) Targets() []mobject.Mobject { return []mobject.Mobject{a.h} }
