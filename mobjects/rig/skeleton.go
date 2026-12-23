// Package rig provides skeletal character animation for goanim:
// a bone hierarchy with forward kinematics, pose keyframing, and a
// self-contained Figure mobject that draws a hand-drawn stick figure.
//
// The core capability rig adds over the rest of the library is a
// CASCADING transform: rotating a parent bone rotates the whole
// sub-tree beneath it (an arm swings from the shoulder). goanim's
// Group has no cascading transform, so the Figure owns forward
// kinematics itself and draws its bones directly, rather than holding
// child mobjects.
//
// Authoring model:
//
//	skel, b := rig.NewBiped(1)         // a stick-figure rig + named bones
//	fig := rig.NewFigure(100, skel).MoveTo(0, -200)
//	raise := skel.RestPose()
//	raise.Set(b.LUpperArm, rig.Deg(120))
//	s.Play(sink, rig.PoseTo(fig, raise, 600*time.Millisecond, easing.OutBack))
package rig

import (
	"math"

	"github.com/ankitsinghchadda/goanim/core/geometry"
)

// BoneID indexes a bone within a Skeleton.
type BoneID int

// NoParent marks a root bone (one with no parent).
const NoParent BoneID = -1

// BoneKind selects how the Figure skin draws a bone.
type BoneKind uint8

const (
	// KindLimb is a plain round-capped stroke (arms, legs, generic links).
	KindLimb BoneKind = iota
	// KindTorso is a stroke; semantically the body's spine.
	KindTorso
	// KindHead draws a circle centered on the bone tip, radius = bone length.
	KindHead
	// KindHand and KindFoot are strokes; kept distinct for styling hooks.
	KindHand
	KindFoot
	// KindAnchor is a zero-length structural bone that is never drawn
	// (used as an attachment hub, e.g. the pelvis).
	KindAnchor
)

// Bone is one rigid link in a skeleton. A bone starts at its parent's
// TIP (distal joint) and extends Length units along its world angle.
//
// RestAngle is the bone's LOCAL angle relative to its parent's bone
// direction, in radians. A Pose adds a per-bone delta on top of
// RestAngle, so poses stay valid no matter how the parent/root is
// oriented.
type Bone struct {
	Name      string
	Parent    BoneID
	Length    float64
	RestAngle float64
	Kind      BoneKind
	// Width overrides the stroke width in pixels for this bone. 0 means
	// inherit the resolved style's stroke width.
	Width float64
}

// Skeleton is an immutable rig definition: a topologically ordered set
// of bones (every bone's Parent index is < its own index) plus a root.
type Skeleton struct {
	bones []Bone
	root  BoneID
}

// NewSkeleton returns an empty skeleton. Build it with AddBone.
func NewSkeleton() *Skeleton { return &Skeleton{root: NoParent} }

// AddBone appends a bone and returns its BoneID. It panics if the
// parent has not been added yet (which would violate the topological
// ordering that Resolve relies on).
func (s *Skeleton) AddBone(b Bone) BoneID {
	id := BoneID(len(s.bones))
	if b.Parent >= id {
		panic("rig: bone parent must be added before the bone (topological order)")
	}
	if b.Parent < 0 {
		s.root = id
	}
	s.bones = append(s.bones, b)
	return id
}

// NumBones returns the number of bones in the skeleton.
func (s *Skeleton) NumBones() int { return len(s.bones) }

// Bone returns a copy of the bone with the given id.
func (s *Skeleton) Bone(id BoneID) Bone { return s.bones[id] }

// Resolved holds the per-frame forward-kinematics output. Slices are
// indexed by BoneID and reused across frames to avoid GC churn.
type Resolved struct {
	Start []geometry.Point // world proximal joint per bone
	End   []geometry.Point // world distal joint (tip) per bone
	Angle []float64        // world angle per bone (radians)
	Scale []float64        // per-bone length scale that was applied
}

// NewResolved allocates a Resolved sized for this skeleton.
func (s *Skeleton) NewResolved() *Resolved {
	n := len(s.bones)
	return &Resolved{
		Start: make([]geometry.Point, n),
		End:   make([]geometry.Point, n),
		Angle: make([]float64, n),
		Scale: make([]float64, n),
	}
}

// Resolve computes world joint positions for pose p, writing into out
// (which must be sized for this skeleton; see NewResolved). It is a
// single forward pass: because bones are topologically ordered, every
// bone's parent is already resolved when the bone is processed.
//
// The Pose's Root transform positions/orients/scales the whole figure:
// its translation is the root bone's origin, its rotation seeds the
// root bone's world angle, and its uniform scale multiplies every bone
// length.
func (s *Skeleton) Resolve(p *Pose, out *Resolved) {
	rootOrigin := p.Root.Apply(geometry.Pt(0, 0))
	rootAngle := math.Atan2(p.Root.B, p.Root.A)
	rootScale := math.Hypot(p.Root.A, p.Root.B)
	if rootScale == 0 {
		rootScale = 1
	}

	for i := range s.bones {
		b := s.bones[i]

		var origin geometry.Point
		var parentAngle float64
		if b.Parent < 0 {
			origin = rootOrigin
			parentAngle = rootAngle
		} else {
			origin = out.End[b.Parent]
			parentAngle = out.Angle[b.Parent]
		}

		local := b.RestAngle
		if i < len(p.Angle) {
			local += p.Angle[i]
		}
		worldAngle := parentAngle + local

		sc := 1.0
		if i < len(p.Scale) {
			sc = p.Scale[i]
		}
		length := b.Length * sc * rootScale
		dir := geometry.Pt(math.Cos(worldAngle), math.Sin(worldAngle))

		out.Start[i] = origin
		out.End[i] = origin.Add(dir.Scale(length))
		out.Angle[i] = worldAngle
		out.Scale[i] = sc
	}
}

// Deg converts degrees to radians — a convenience for authoring poses.
func Deg(d float64) float64 { return d * math.Pi / 180 }
