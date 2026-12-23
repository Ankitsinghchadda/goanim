package rig

// BipedBones names the bones of the standard stick-figure rig returned
// by NewBiped, so poses read clearly:
//
//	pose.Set(b.RUpperArm, Deg(-150))
type BipedBones struct {
	Pelvis    BoneID // zero-length anchor at the hips (never drawn)
	Spine     BoneID // hips → shoulders
	Head      BoneID // circle above the shoulders
	LUpperArm BoneID
	LForearm  BoneID
	RUpperArm BoneID
	RForearm  BoneID
	LThigh    BoneID
	LShin     BoneID
	RThigh    BoneID
	RShin     BoneID
}

// BipedProportions sets the bone lengths of a biped rig. Tweak these
// for different body types — tall and lanky, or short and chibi-cute.
type BipedProportions struct {
	Spine    float64
	Head     float64 // head radius
	UpperArm float64
	Forearm  float64
	Thigh    float64
	Shin     float64
}

// DefaultProportions is a normal adult-ish stick figure.
var DefaultProportions = BipedProportions{
	Spine: 120, Head: 42, UpperArm: 70, Forearm: 65, Thigh: 80, Shin: 78,
}

// CuteProportions is a chibi build: a big head on a short body with
// short, stubby limbs — reads as a small, cute character.
var CuteProportions = BipedProportions{
	Spine: 58, Head: 50, UpperArm: 34, Forearm: 30, Thigh: 42, Shin: 40,
}

// NewBiped builds a normal stick-figure skeleton in a standing rest
// pose. See NewBipedFrom for the proportions used.
//
// Convention: "L" / "R" are the figure's left/right. At rest the
// figure faces the viewer with arms and legs splayed slightly outward.
// World up is +Y (so the spine points up); "L" leans toward +X.
func NewBiped(seed int64) (*Skeleton, BipedBones) {
	return NewBipedFrom(seed, DefaultProportions)
}

// NewBipedCute builds a small, big-headed cute character.
func NewBipedCute(seed int64) (*Skeleton, BipedBones) {
	return NewBipedFrom(seed, CuteProportions)
}

// NewBipedFrom builds a biped with the given bone lengths.
func NewBipedFrom(seed int64, p BipedProportions) (*Skeleton, BipedBones) {
	s := NewSkeleton()
	var b BipedBones

	// Pelvis: a zero-length anchor pointing up. Its world angle (up)
	// becomes the parent angle for the spine and both thighs.
	b.Pelvis = s.AddBone(Bone{
		Name: "pelvis", Parent: NoParent, Length: 0,
		RestAngle: Deg(90), Kind: KindAnchor,
	})

	// Spine: hips → shoulders, continues straight up from the pelvis.
	b.Spine = s.AddBone(Bone{
		Name: "spine", Parent: b.Pelvis, Length: p.Spine,
		RestAngle: 0, Kind: KindTorso,
	})

	// Head: a circle sitting just above the shoulders. Length doubles
	// as the head radius (the skin draws a circle of that radius at the
	// bone tip).
	b.Head = s.AddBone(Bone{
		Name: "head", Parent: b.Spine, Length: p.Head,
		RestAngle: 0, Kind: KindHead,
	})

	// Arms hang from the shoulders (spine tip), angled down and out.
	// Local angle is relative to the spine's up direction.
	b.LUpperArm = s.AddBone(Bone{
		Name: "l_upper_arm", Parent: b.Spine, Length: p.UpperArm,
		RestAngle: Deg(-150), Kind: KindLimb,
	})
	b.LForearm = s.AddBone(Bone{
		Name: "l_forearm", Parent: b.LUpperArm, Length: p.Forearm,
		RestAngle: Deg(-10), Kind: KindHand,
	})
	b.RUpperArm = s.AddBone(Bone{
		Name: "r_upper_arm", Parent: b.Spine, Length: p.UpperArm,
		RestAngle: Deg(150), Kind: KindLimb,
	})
	b.RForearm = s.AddBone(Bone{
		Name: "r_forearm", Parent: b.RUpperArm, Length: p.Forearm,
		RestAngle: Deg(10), Kind: KindHand,
	})

	// Legs hang from the pelvis, angled down and slightly out.
	b.LThigh = s.AddBone(Bone{
		Name: "l_thigh", Parent: b.Pelvis, Length: p.Thigh,
		RestAngle: Deg(-165), Kind: KindLimb,
	})
	b.LShin = s.AddBone(Bone{
		Name: "l_shin", Parent: b.LThigh, Length: p.Shin,
		RestAngle: Deg(-8), Kind: KindFoot,
	})
	b.RThigh = s.AddBone(Bone{
		Name: "r_thigh", Parent: b.Pelvis, Length: p.Thigh,
		RestAngle: Deg(165), Kind: KindLimb,
	})
	b.RShin = s.AddBone(Bone{
		Name: "r_shin", Parent: b.RThigh, Length: p.Shin,
		RestAngle: Deg(8), Kind: KindFoot,
	})

	return s, b
}
