package rig

import (
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
)

// JointTip returns the current world position of a bone's distal joint
// (its tip) under the figure's live pose. For a forearm bone this is the
// hand — the point you reach with, grab with, and hang carried objects
// from. It resolves the pose on demand, so it reflects whatever the most
// recent animation set.
func (f *Figure) JointTip(id BoneID) geometry.Point {
	tmp := f.skel.NewResolved()
	f.resolveInto(tmp)
	return tmp.End[id]
}

// JointBase returns the world position of a bone's proximal joint (where
// it attaches to its parent).
func (f *Figure) JointBase(id BoneID) geometry.Point {
	tmp := f.skel.NewResolved()
	f.resolveInto(tmp)
	return tmp.Start[id]
}

// BoneTo animates a SINGLE bone's local angle (delta from rest) from its
// current value to angle. Unlike Animate/PoseTo it touches only this one
// bone, so it composes in Parallel with ReachIK or another BoneTo on a
// different bone without clobbering (e.g. lean the spine while an arm
// does IK).
func BoneTo(fig *Figure, bone BoneID, angle float64, dur time.Duration, ease easing.Func) animation.Animation {
	if ease == nil {
		ease = easing.OutCubic
	}
	return &boneToAnim{fig: fig, bone: bone, from: fig.pose.Angle[bone], to: angle, dur: dur, ease: ease}
}

type boneToAnim struct {
	fig      *Figure
	bone     BoneID
	from, to float64
	dur      time.Duration
	ease     easing.Func
}

func (a *boneToAnim) Apply(t float64) {
	a.fig.pose.Angle[a.bone] = lerpAngle(a.from, a.to, a.ease(clamp01t(t)))
}
func (a *boneToAnim) Duration() time.Duration    { return a.dur }
func (a *boneToAnim) Targets() []mobject.Mobject { return []mobject.Mobject{a.fig} }

// ReachIK eases a two-bone chain's tip from where it is now to a world
// target, solving inverse kinematics each frame so the motion follows a
// natural arc and the hand lands exactly on the target. The start point
// is captured at construction (like animation.MoveTo), so chaining
// reaches in successive Play calls is continuous.
//
// Only the two chain bones are written, so ReachIK composes in Parallel
// with BoneTo (body lean) and HandCarry (object follows the hand).
func ReachIK(fig *Figure, upper, lower BoneID, target geometry.Point, dur time.Duration, bend BendDir, ease easing.Func) animation.Animation {
	if ease == nil {
		ease = easing.OutCubic
	}
	return &reachAnim{
		fig: fig, upper: upper, lower: lower,
		start: fig.JointTip(lower), target: target,
		dur: dur, bend: bend, ease: ease,
	}
}

type reachAnim struct {
	fig          *Figure
	upper, lower BoneID
	start        geometry.Point
	target       geometry.Point
	dur          time.Duration
	bend         BendDir
	ease         easing.Func
}

func (a *reachAnim) Apply(t float64) {
	cur := a.start.Lerp(a.target, a.ease(clamp01t(t)))
	a.fig.Reach(a.upper, a.lower, cur, a.bend)
}
func (a *reachAnim) Duration() time.Duration    { return a.dur }
func (a *reachAnim) Targets() []mobject.Mobject { return []mobject.Mobject{a.fig} }

// HandCarry pins a Positioner (e.g. a system-design box) to a figure's
// hand for the duration, so the object rides along wherever the hand
// goes. Run it in Parallel AFTER the animation that moves the arm (so
// the hand position is up to date when the object is placed). dx, dy
// offset the object from the exact joint (e.g. so a box hangs slightly
// below the grabbing hand).
//
// Any arrows attached to the carried object re-route to follow it
// automatically, which is the point: yank a box and its wiring trails.
func HandCarry(fig *Figure, hand BoneID, obj animation.Positioner, dur time.Duration, dx, dy float64) animation.Animation {
	return &carryAnim{fig: fig, hand: hand, obj: obj, dur: dur, dx: dx, dy: dy}
}

type carryAnim struct {
	fig    *Figure
	hand   BoneID
	obj    animation.Positioner
	dur    time.Duration
	dx, dy float64
}

func (a *carryAnim) Apply(t float64) {
	_ = t
	p := a.fig.JointTip(a.hand)
	a.obj.SetPosition(p.X+a.dx, p.Y+a.dy)
}
func (a *carryAnim) Duration() time.Duration { return a.dur }
func (a *carryAnim) Targets() []mobject.Mobject {
	return []mobject.Mobject{a.fig, a.obj}
}
