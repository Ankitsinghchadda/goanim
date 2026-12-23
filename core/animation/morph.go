package animation

import (
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/mobject"
)

// Morph transforms one shape into another by interpolating their
// outlines point-wise (and cross-fading stroke/fill). The from-shape
// hides as the morph starts; the to-shape appears when it completes —
// add `to` to the scene hidden (SetReveal(0)) or let Morph hide it.
//
//	sq := mobject.NewRectangle(1, 120, 120).MoveTo(-200, 0)
//	ci := mobject.NewEllipse(2, 80, 80).MoveTo(200, 50)
//	sc.Play(sink, animation.Morph(sq, ci, time.Second))
//
// Outlines are captured at the first Apply call, so Morph chains
// correctly after other animations in a Sequence. During the
// transition the in-between shape renders with clean geometry
// (per-frame re-randomized sketchy wobble would shimmer).
func Morph(from, to mobject.Outliner, duration time.Duration) Animation {
	return &morphAnim{
		from: from, to: to,
		shape: mobject.NewMorphShape(from, to),
		dur:   duration,
		ease:  easing.InOutCubic,
	}
}

type morphAnim struct {
	from, to mobject.Outliner
	shape    *mobject.MorphShape
	captured bool
	dur      time.Duration
	ease     EasingFunc
}

func (a *morphAnim) Apply(t float64) {
	if !a.captured {
		a.shape.Capture()
		a.captured = true
	}
	p := a.ease(clamp01(t))
	switch {
	case p <= 0:
		a.from.SetReveal(1)
		a.to.SetReveal(0)
		a.shape.SetProgress(0)
	case p >= 1:
		a.from.SetReveal(0)
		a.to.SetReveal(1)
		a.shape.SetProgress(1)
	default:
		a.from.SetReveal(0)
		a.to.SetReveal(0)
		a.shape.SetProgress(p)
	}
}

func (a *morphAnim) Duration() time.Duration { return a.dur }

// Targets includes the in-between MorphShape so the scene player
// auto-adds it to the live set; it renders nothing outside (0, 1).
func (a *morphAnim) Targets() []mobject.Mobject {
	return []mobject.Mobject{a.from, a.to, a.shape}
}
