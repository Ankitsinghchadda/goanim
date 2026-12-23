package animation

import (
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/mobject"
)

// ValueTracker holds a mutable scalar float64 value that can be animated over
// time and read by parametric per-frame closures (e.g. live counters, gauges,
// or fluid levels).
type ValueTracker struct {
	val float64
}

// NewValueTracker constructs a ValueTracker initialized to initial.
func NewValueTracker(initial float64) *ValueTracker {
	return &ValueTracker{val: initial}
}

// Value returns the current tracked value.
func (vt *ValueTracker) Value() float64 { return vt.val }

// SetValue assigns the tracked value directly.
func (vt *ValueTracker) SetValue(v float64) { vt.val = v }

// AnimateTo smoothly interpolates the tracked value from its value when the
// animation starts to target over dur (default easing: OutCubic).
func (vt *ValueTracker) AnimateTo(target float64, dur time.Duration, ease ...EasingFunc) Animation {
	ef := easing.OutCubic
	if len(ease) > 0 && ease[0] != nil {
		ef = ease[0]
	}
	return &trackerAnim{
		vt:   vt,
		to:   target,
		dur:  dur,
		ease: ef,
	}
}

type trackerAnim struct {
	vt       *ValueTracker
	from, to float64
	captured bool
	dur      time.Duration
	ease     EasingFunc
}

func (a *trackerAnim) Apply(t float64) {
	if !a.captured {
		a.from = a.vt.val
		a.captured = true
	}
	t = clamp01(t)
	a.vt.val = a.from + (a.to-a.from)*a.ease(t)
}
func (a *trackerAnim) Duration() time.Duration    { return a.dur }
func (a *trackerAnim) Targets() []mobject.Mobject { return nil }

// Tween drives a custom callback fn with eased progress p in [0, 1] over dur.
// Default easing when ease == nil is Linear.
func Tween(dur time.Duration, ease EasingFunc, fn func(progress float64)) Animation {
	if ease == nil {
		ease = easing.Linear
	}
	return &tweenAnim{dur: dur, ease: ease, fn: fn}
}

type tweenAnim struct {
	dur  time.Duration
	ease EasingFunc
	fn   func(progress float64)
}

func (a *tweenAnim) Apply(t float64) {
	if a.fn == nil {
		return
	}
	a.fn(a.ease(clamp01(t)))
}
func (a *tweenAnim) Duration() time.Duration    { return a.dur }
func (a *tweenAnim) Targets() []mobject.Mobject { return nil }

// NumericTarget is implemented by mobjects like AnimatedNumber or Gauge whose
// displayed numeric Value can be smoothly animated via CountTo.
type NumericTarget interface {
	mobject.Mobject
	Value() float64
	SetValue(float64)
}

// CountTo smoothly animates target's numeric Value from its starting value
// to `to` over dur (default easing: OutCubic).
func CountTo(target NumericTarget, to float64, dur time.Duration, ease ...EasingFunc) Animation {
	ef := easing.OutCubic
	if len(ease) > 0 && ease[0] != nil {
		ef = ease[0]
	}
	return &countAnim{target: target, to: to, dur: dur, ease: ef}
}

type countAnim struct {
	target   NumericTarget
	from, to float64
	captured bool
	dur      time.Duration
	ease     EasingFunc
}

func (c *countAnim) Apply(t float64) {
	if c.target == nil {
		return
	}
	if !c.captured {
		c.from = c.target.Value()
		c.captured = true
	}
	p := c.ease(clamp01(t))
	c.target.SetValue(c.from + (c.to-c.from)*p)
}
func (c *countAnim) Duration() time.Duration    { return c.dur }
func (c *countAnim) Targets() []mobject.Mobject { return []mobject.Mobject{c.target} }
