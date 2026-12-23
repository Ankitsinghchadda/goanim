package rig

import (
	"math"

	"github.com/ankitsinghchadda/goanim/core/geometry"
)

// Pose is a mutable articulation of a skeleton: a per-bone LOCAL angle
// delta (added to each bone's RestAngle), a per-bone length scale (for
// squash/stretch), and a whole-figure Root transform.
//
// The rest pose is all-zero angle deltas, all-one scales, identity
// Root (see Skeleton.RestPose).
type Pose struct {
	Angle []float64          // local angle delta from rest, per bone (radians)
	Scale []float64          // length scale per bone (1 = natural)
	Root  geometry.Transform // whole-figure translate/rotate/scale
}

// RestPose returns the neutral pose for the skeleton.
func (s *Skeleton) RestPose() *Pose {
	n := len(s.bones)
	scale := make([]float64, n)
	for i := range scale {
		scale[i] = 1
	}
	return &Pose{
		Angle: make([]float64, n),
		Scale: scale,
		Root:  geometry.Identity(),
	}
}

// Clone returns a deep copy of the pose (slices copied; Root is a value).
func (p *Pose) Clone() *Pose {
	a := make([]float64, len(p.Angle))
	copy(a, p.Angle)
	s := make([]float64, len(p.Scale))
	copy(s, p.Scale)
	return &Pose{Angle: a, Scale: s, Root: p.Root}
}

// Set assigns a bone's local angle delta (radians) and returns p so
// authoring can chain: pose.Set(b.LUpperArm, Deg(120)).Set(...).
func (p *Pose) Set(id BoneID, angle float64) *Pose {
	p.Angle[id] = angle
	return p
}

// SetScale assigns a bone's length scale (1 = natural) and returns p.
func (p *Pose) SetScale(id BoneID, s float64) *Pose {
	p.Scale[id] = s
	return p
}

// lerpAngle interpolates from a to b at t, taking the SHORTEST angular
// path. A swing from +170° to −170° travels 20° across the wrap, not
// 340° the long way.
func lerpAngle(a, b, t float64) float64 {
	d := math.Mod(b-a, 2*math.Pi)
	if d > math.Pi {
		d -= 2 * math.Pi
	}
	if d < -math.Pi {
		d += 2 * math.Pi
	}
	return a + d*t
}

// lerpTransform interpolates two affine transforms by decomposing each
// into translation, rotation, and uniform scale, lerping those, and
// recomposing. Interpolating raw matrix entries would shear during a
// rotation; this stays rigid. Rotation uses the shortest path.
//
// It assumes the transforms are of the Translate∘Rotate∘Scale(uniform)
// form that poses produce (no skew, no non-uniform scale).
func lerpTransform(a, b geometry.Transform, t float64) geometry.Transform {
	tx := a.E + (b.E-a.E)*t
	ty := a.F + (b.F-a.F)*t

	asc := math.Hypot(a.A, a.B)
	bsc := math.Hypot(b.A, b.B)
	sc := asc + (bsc-asc)*t

	aang := math.Atan2(a.B, a.A)
	bang := math.Atan2(b.B, b.A)
	ang := lerpAngle(aang, bang, t)

	return geometry.Translate(tx, ty).
		Compose(geometry.Rotate(ang)).
		Compose(geometry.Scale(sc))
}
