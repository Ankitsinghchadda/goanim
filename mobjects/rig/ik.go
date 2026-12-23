package rig

import (
	"math"

	"github.com/ankitsinghchadda/goanim/core/geometry"
)

// BendDir selects which way a two-bone chain's joint bends when solved
// by SolveIK2. The two solutions are mirror images across the line from
// the chain's base to the target (elbow-up vs elbow-down, knee-forward
// vs knee-back). Pick by eye for a given rig orientation.
type BendDir int

const (
	BendPos BendDir = 1
	BendNeg BendDir = -1
)

// SolveIK2 orients a two-bone chain (upper → lower) so the lower bone's
// tip reaches target, in world/scene coordinates, and writes the result
// back into pose as LOCAL angle deltas (so it stays consistent with the
// rest of the pose model). It returns false if the target is out of
// reach — in that case the chain is left fully extended toward (or
// folded away from) the target, clamped to the reachable range.
//
// The chain's base (the upper bone's proximal joint) and the parent's
// world orientation are read by resolving pose as-is; because IK only
// rewrites the upper/lower angles, the ancestors it depends on are
// unaffected.
//
// Lengths are taken in world units (bone length × pose scale × root
// scale), matching the world-space target.
func SolveIK2(skel *Skeleton, pose *Pose, upper, lower BoneID, target geometry.Point, bend BendDir) bool {
	tmp := skel.NewResolved()
	skel.Resolve(pose, tmp)

	base := tmp.Start[upper] // proximal joint (shoulder / hip), world
	parentWorld := rootAngleOf(pose.Root)
	if p := skel.bones[upper].Parent; p >= 0 {
		parentWorld = tmp.Angle[p]
	}

	rootScale := math.Hypot(pose.Root.A, pose.Root.B)
	if rootScale == 0 {
		rootScale = 1
	}
	l1 := skel.bones[upper].Length * pose.Scale[upper] * rootScale
	l2 := skel.bones[lower].Length * pose.Scale[lower] * rootScale

	d := base.Distance(target)
	reachable := true
	if minD := math.Abs(l1 - l2); d < minD {
		d, reachable = minD, false
	}
	if maxD := l1 + l2; d > maxD {
		d, reachable = maxD, false
	}
	if d < 1e-9 {
		d = 1e-9
	}

	dirAngle := math.Atan2(target.Y-base.Y, target.X-base.X)
	bf := float64(bend)

	// Angle between the base→target line and the upper bone.
	cosA := (d*d + l1*l1 - l2*l2) / (2 * l1 * d)
	a := math.Acos(clampUnit(cosA))
	// Interior angle at the joint between the two bones.
	cosB := (l1*l1 + l2*l2 - d*d) / (2 * l1 * l2)
	bAng := math.Acos(clampUnit(cosB))

	upperWorld := dirAngle + bf*a
	lowerWorld := upperWorld - bf*(math.Pi-bAng)

	pose.Angle[upper] = upperWorld - parentWorld - skel.bones[upper].RestAngle
	pose.Angle[lower] = lowerWorld - upperWorld - skel.bones[lower].RestAngle
	return reachable
}

// Reach solves IK for a chain on the figure's live working pose so the
// chain tip reaches a world point. Use it while authoring a keyframe
// pose (snapshot the figure's pose afterward) or procedurally.
func (f *Figure) Reach(upper, lower BoneID, target geometry.Point, bend BendDir) bool {
	return SolveIK2(f.skel, f.pose, upper, lower, target, bend)
}

// PlantFoot is Reach named for legs — pin a foot to a world point so it
// does not slide while the body moves above it.
func (f *Figure) PlantFoot(thigh, shin BoneID, target geometry.Point, bend BendDir) bool {
	return SolveIK2(f.skel, f.pose, thigh, shin, target, bend)
}

func rootAngleOf(t geometry.Transform) float64 { return math.Atan2(t.B, t.A) }

func clampUnit(x float64) float64 {
	if x < -1 {
		return -1
	}
	if x > 1 {
		return 1
	}
	return x
}
