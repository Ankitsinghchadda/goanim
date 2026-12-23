package animation

import (
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/mobject"
)

// Impact & life primitives: the small physical gestures that make a
// diagram feel alive — a box rattling under load, a node pulsing for
// attention, a service flung across the screen. All capture their
// start state at the first Apply call (so they compose in Sequences)
// and restore/settle exactly at t=1.

// Shake rattles the target around its current position with decaying
// jitter, ending exactly where it started. amplitude is the initial
// displacement in user-space pixels.
//
// The jitter is two incommensurate sines per axis — deterministic
// (replays identically) but reads as noise.
func Shake(target Positioner, amplitude float64, duration time.Duration) Animation {
	return &shakeAnim{target: target, amp: amplitude, dur: duration}
}

type shakeAnim struct {
	target       Positioner
	amp          float64
	baseX, baseY float64
	captured     bool
	dur          time.Duration
}

func (a *shakeAnim) Apply(t float64) {
	if !a.captured {
		a.baseX, a.baseY = a.target.Position()
		a.captured = true
	}
	t = clamp01(t)
	if t >= 1 {
		a.target.SetPosition(a.baseX, a.baseY)
		return
	}
	decay := 1 - t
	dx := a.amp * decay * (math.Sin(2*math.Pi*9*t) + 0.5*math.Sin(2*math.Pi*23*t+1.3))
	dy := a.amp * decay * (math.Cos(2*math.Pi*11*t+0.7) + 0.5*math.Sin(2*math.Pi*19*t))
	a.target.SetPosition(a.baseX+dx, a.baseY+dy)
}
func (a *shakeAnim) Duration() time.Duration    { return a.dur }
func (a *shakeAnim) Targets() []mobject.Mobject { return []mobject.Mobject{a.target} }

// Pulse scales the target up to peak and back — a single attention
// beat ("look at THIS node"). peak is the maximum visual scale
// (e.g. 1.18 for a subtle thump, 1.5 for comedy).
func Pulse(target Scaler, peak float64, duration time.Duration) Animation {
	return &pulseAnim{target: target, peak: peak, dur: duration}
}

type pulseAnim struct {
	target   Scaler
	peak     float64
	base     float64
	captured bool
	dur      time.Duration
}

func (a *pulseAnim) Apply(t float64) {
	if !a.captured {
		a.base = 1
		if vs, ok := a.target.(interface{ VisualScale() float64 }); ok {
			a.base = vs.VisualScale()
		}
		a.captured = true
	}
	t = clamp01(t)
	// Half-sine bump with an eased rise: snappy up, soft settle.
	bump := math.Sin(math.Pi * easing.OutQuad(t))
	a.target.SetVisualScale(a.base + (a.peak-a.base)*bump)
}
func (a *pulseAnim) Duration() time.Duration    { return a.dur }
func (a *pulseAnim) Targets() []mobject.Mobject { return []mobject.Mobject{a.target} }

// ThrowTo flings the target along a ballistic arc to (x, y).
// arcHeight is the apex height above the straight from→to line in
// user-space pixels (positive = upward in scene coordinates); negative
// arcs throw underhand. Constant horizontal speed + parabolic lift =
// "yeeted", not "moved".
func ThrowTo(target Positioner, x, y, arcHeight float64, duration time.Duration) Animation {
	return &throwAnim{target: target, toX: x, toY: y, arc: arcHeight, dur: duration}
}

type throwAnim struct {
	target       Positioner
	toX, toY     float64
	arc          float64
	fromX, fromY float64
	captured     bool
	dur          time.Duration
}

func (a *throwAnim) Apply(t float64) {
	if !a.captured {
		a.fromX, a.fromY = a.target.Position()
		a.captured = true
	}
	t = clamp01(t)
	x := a.fromX + (a.toX-a.fromX)*t
	y := a.fromY + (a.toY-a.fromY)*t + a.arc*4*t*(1-t)
	a.target.SetPosition(x, y)
}
func (a *throwAnim) Duration() time.Duration    { return a.dur }
func (a *throwAnim) Targets() []mobject.Mobject { return []mobject.Mobject{a.target} }

// TypeRevealer is implemented by text-like mobjects whose content can
// be revealed progressively (mobject.Text).
type TypeRevealer interface {
	mobject.Mobject
	SetTypeReveal(t float64)
}

// TypeOn reveals text character-by-character, typewriter style. The
// anchor stays fixed (the full string's box is measured up front), so
// centered text doesn't slide while it types. Pairs beautifully with
// the hand-drawn font for captions and titles.
//
// Linear timing — a typewriter shouldn't ease.
func TypeOn(target TypeRevealer, duration time.Duration) Animation {
	target.SetTypeReveal(0)
	return &typeOnAnim{target: target, dur: duration}
}

type typeOnAnim struct {
	target TypeRevealer
	dur    time.Duration
}

func (a *typeOnAnim) Apply(t float64) { a.target.SetTypeReveal(clamp01(t)) }

func (a *typeOnAnim) Duration() time.Duration    { return a.dur }
func (a *typeOnAnim) Targets() []mobject.Mobject { return []mobject.Mobject{a.target} }
