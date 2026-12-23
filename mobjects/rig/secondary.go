package rig

import (
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/mobject"
)

// Overlap wraps a base animation and adds spring-driven secondary
// motion to the listed bones: they trail the motion the base drives
// and overshoot/settle after it stops. This is "overlapping action" /
// "follow-through" — what makes a coat tail, a dangling arm, or hair
// feel alive instead of rigidly keyframed.
//
// Each lagged bone runs a damped harmonic oscillator on its WORLD
// angle, chasing the angle the base pose wants. Higher stiffness snaps
// faster; higher damping kills oscillation sooner.
//
// The simulation is stateful (it integrates over frames), so it is
// meant for forward video playback. It re-initializes to the rest
// state whenever time restarts or runs backward, so a re-seek to t=0
// is clean.
func Overlap(base animation.Animation, fig *Figure, stiffness, damping float64, bones ...BoneID) animation.Animation {
	return &overlapAnim{
		base:  base,
		fig:   fig,
		bones: bones,
		k:     stiffness,
		c:     damping,
		dur:   base.Duration(),
		w:     make([]float64, len(bones)),
		omega: make([]float64, len(bones)),
		tmp:   fig.skel.NewResolved(),
	}
}

// FollowThrough is Overlap with stiffness/damping tuned for loose limbs.
func FollowThrough(base animation.Animation, fig *Figure, bones ...BoneID) animation.Animation {
	return Overlap(base, fig, 140, 13, bones...)
}

type overlapAnim struct {
	base  animation.Animation
	fig   *Figure
	bones []BoneID
	k, c  float64
	dur   time.Duration

	w     []float64 // current simulated world angle per lagged bone
	omega []float64 // angular velocity per lagged bone
	lastT float64
	init  bool
	tmp   *Resolved
}

func (a *overlapAnim) Apply(t float64) {
	a.base.Apply(t)

	// Resolve the base-driven pose to read each lagged bone's desired
	// world angle and its parent's world angle.
	a.fig.resolveInto(a.tmp)

	dt := (t - a.lastT) * a.dur.Seconds()
	reset := !a.init || dt <= 0 || t <= 0

	const maxStep = 1.0 / 240.0 // sub-step for integration stability

	for k, bone := range a.bones {
		parentWorld := rootAngleOf(a.fig.pose.Root)
		if p := a.fig.skel.bones[bone].Parent; p >= 0 {
			parentWorld = a.tmp.Angle[p]
		}
		desired := a.tmp.Angle[bone]

		if reset {
			a.w[k] = desired
			a.omega[k] = 0
		} else {
			// Semi-implicit Euler, sub-stepped so a big dt or stiff
			// spring stays stable.
			remaining := dt
			for remaining > 0 {
				h := remaining
				if h > maxStep {
					h = maxStep
				}
				a.omega[k] += h * (a.k*shortestDelta(a.w[k], desired) - a.c*a.omega[k])
				a.w[k] += h * a.omega[k]
				remaining -= h
			}
		}

		a.fig.pose.Angle[bone] = a.w[k] - parentWorld - a.fig.skel.bones[bone].RestAngle
	}

	a.lastT = t
	a.init = true
}

func (a *overlapAnim) Duration() time.Duration { return a.dur }
func (a *overlapAnim) Targets() []mobject.Mobject {
	return append([]mobject.Mobject{a.fig}, a.base.Targets()...)
}

// shortestDelta returns the signed shortest angular distance from→to.
func shortestDelta(from, to float64) float64 {
	d := math.Mod(to-from, 2*math.Pi)
	if d > math.Pi {
		d -= 2 * math.Pi
	}
	if d < -math.Pi {
		d += 2 * math.Pi
	}
	return d
}
