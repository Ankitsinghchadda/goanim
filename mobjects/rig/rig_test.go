package rig

import (
	"math"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	stylePkg "github.com/ankitsinghchadda/goanim/core/style"
)

// Compile-time interface checks.
var (
	_ mobject.Mobject      = (*Figure)(nil)
	_ animation.Positioner = (*Figure)(nil)
	_ animation.Scaler     = (*Figure)(nil)
	_ animation.Revealer   = (*Figure)(nil)
)

const eps = 1e-9

func ptClose(t *testing.T, got, want geometry.Point, msg string) {
	t.Helper()
	if math.Abs(got.X-want.X) > 1e-6 || math.Abs(got.Y-want.Y) > 1e-6 {
		t.Errorf("%s: got (%.6f, %.6f), want (%.6f, %.6f)", msg, got.X, got.Y, want.X, want.Y)
	}
}

// twoBone builds a chain: bone0 along +X (len 100), bone1 turned +90°
// (len 50). Returns skeleton and the two bone IDs.
func twoBone() (*Skeleton, BoneID, BoneID) {
	s := NewSkeleton()
	b0 := s.AddBone(Bone{Name: "b0", Parent: NoParent, Length: 100, RestAngle: 0, Kind: KindLimb})
	b1 := s.AddBone(Bone{Name: "b1", Parent: b0, Length: 50, RestAngle: Deg(90), Kind: KindLimb})
	return s, b0, b1
}

func TestResolveRest(t *testing.T) {
	s, _, _ := twoBone()
	out := s.NewResolved()
	s.Resolve(s.RestPose(), out)

	ptClose(t, out.Start[0], geometry.Pt(0, 0), "b0 start")
	ptClose(t, out.End[0], geometry.Pt(100, 0), "b0 end")
	ptClose(t, out.Start[1], geometry.Pt(100, 0), "b1 start")
	ptClose(t, out.End[1], geometry.Pt(100, 50), "b1 end") // turned up 90°
}

func TestResolveRootRotation(t *testing.T) {
	s, _, _ := twoBone()
	p := s.RestPose()
	p.Root = geometry.Rotate(Deg(90)) // rotate whole figure +90°
	out := s.NewResolved()
	s.Resolve(p, out)

	ptClose(t, out.End[0], geometry.Pt(0, 100), "b0 end under +90° root")
	ptClose(t, out.End[1], geometry.Pt(-50, 100), "b1 end under +90° root")
}

func TestResolvePoseDeltaAndRootTranslate(t *testing.T) {
	s, b0, _ := twoBone()
	p := s.RestPose()
	p.Set(b0, Deg(90))                  // bone0 turns up
	p.Root = geometry.Translate(10, 20) // figure shifted
	out := s.NewResolved()
	s.Resolve(p, out)

	ptClose(t, out.Start[0], geometry.Pt(10, 20), "b0 start translated")
	ptClose(t, out.End[0], geometry.Pt(10, 120), "b0 end turned up + translated")
	// bone1 local +90 on top of bone0 world 90 → world 180 (−X).
	ptClose(t, out.End[1], geometry.Pt(-40, 120), "b1 end")
}

func TestResolveRootScale(t *testing.T) {
	s, _, _ := twoBone()
	p := s.RestPose()
	p.Root = geometry.Scale(2)
	out := s.NewResolved()
	s.Resolve(p, out)
	ptClose(t, out.End[0], geometry.Pt(200, 0), "b0 end scaled 2x")
	ptClose(t, out.End[1], geometry.Pt(200, 100), "b1 end scaled 2x")
}

func TestLerpAngleShortestPath(t *testing.T) {
	cases := []struct {
		a, b, ti, want float64 // degrees
	}{
		{0, 90, 0.5, 45},
		{170, -170, 0.5, 180},  // crosses the wrap the short way (20° total)
		{-170, 170, 0.5, -180}, // symmetric
		{0, 90, 0, 0},
		{10, 350, 0.5, 0}, // 350° == -10°, midpoint of 10 and -10 is 0
	}
	for _, c := range cases {
		got := lerpAngle(Deg(c.a), Deg(c.b), c.ti) * 180 / math.Pi
		// normalize both to (-180,180] for comparison
		n := func(d float64) float64 {
			for d > 180 {
				d -= 360
			}
			for d <= -180 {
				d += 360
			}
			return d
		}
		if math.Abs(n(got)-n(c.want)) > 1e-6 {
			t.Errorf("lerpAngle(%.0f°,%.0f°,%.2f)=%.4f°, want %.0f°", c.a, c.b, c.ti, got, c.want)
		}
	}
}

func TestLerpAngleEndpoints(t *testing.T) {
	if math.Abs(lerpAngle(Deg(170), Deg(-170), 0)-Deg(170)) > eps {
		t.Error("t=0 should equal a")
	}
	got := lerpAngle(Deg(170), Deg(-170), 1)
	if math.Abs(math.Sin(got)-math.Sin(Deg(-170))) > 1e-9 ||
		math.Abs(math.Cos(got)-math.Cos(Deg(-170))) > 1e-9 {
		t.Errorf("t=1 should equal b (mod 2π): got %.6f rad", got)
	}
}

func TestLerpTransformEndpoints(t *testing.T) {
	a := geometry.Translate(0, 0).Compose(geometry.Rotate(0)).Compose(geometry.Scale(1))
	b := geometry.Translate(100, 50).Compose(geometry.Rotate(Deg(90))).Compose(geometry.Scale(2))
	probe := geometry.Pt(1, 0)

	ptClose(t, lerpTransform(a, b, 0).Apply(probe), a.Apply(probe), "t=0")
	ptClose(t, lerpTransform(a, b, 1).Apply(probe), b.Apply(probe), "t=1")

	// Midpoint: scale ~1.5, angle 45°, translate (50,25). Probe (1,0)
	// → rotate45·scale1.5 = (1.5·cos45, 1.5·sin45) + (50,25).
	mid := lerpTransform(a, b, 0.5).Apply(probe)
	want := geometry.Pt(50+1.5*math.Cos(Deg(45)), 25+1.5*math.Sin(Deg(45)))
	ptClose(t, mid, want, "t=0.5")
}

func TestPoseTrackInterpolatesAcrossKeyframes(t *testing.T) {
	s, b0, _ := twoBone()
	fig := NewFigure(1, s)

	k1 := s.RestPose().Set(b0, Deg(90))
	k2 := s.RestPose().Set(b0, Deg(180))
	track := Animate(fig,
		Keyframe{Pose: k1, Dur: time.Second, Ease: easing.Linear},
		Keyframe{Pose: k2, Dur: time.Second, Ease: easing.Linear},
	)
	if track.Duration() != 2*time.Second {
		t.Fatalf("duration = %v, want 2s", track.Duration())
	}

	// End of first segment (t=0.5 of the whole track) → k1 (90°).
	track.Apply(0.5)
	if math.Abs(fig.pose.Angle[b0]-Deg(90)) > 1e-6 {
		t.Errorf("at t=0.5 b0 = %.4f rad, want %.4f (k1)", fig.pose.Angle[b0], Deg(90))
	}
	// Midway through second segment (t=0.75) → halfway 90°→180° = 135°.
	track.Apply(0.75)
	if math.Abs(fig.pose.Angle[b0]-Deg(135)) > 1e-6 {
		t.Errorf("at t=0.75 b0 = %.4f rad, want %.4f", fig.pose.Angle[b0], Deg(135))
	}
	// End → k2 (180°).
	track.Apply(1)
	if math.Abs(fig.pose.Angle[b0]-Deg(180)) > 1e-6 {
		t.Errorf("at t=1 b0 = %.4f rad, want %.4f (k2)", fig.pose.Angle[b0], Deg(180))
	}
}

func TestSolveIK2RoundTrip(t *testing.T) {
	// A 2-bone arm hanging off a short spine so the base is not at the
	// origin and the parent has a non-zero world angle.
	s := NewSkeleton()
	spine := s.AddBone(Bone{Name: "spine", Parent: NoParent, Length: 50, RestAngle: Deg(90), Kind: KindTorso})
	up := s.AddBone(Bone{Name: "upper", Parent: spine, Length: 60, RestAngle: Deg(-90), Kind: KindLimb})
	lo := s.AddBone(Bone{Name: "lower", Parent: up, Length: 55, RestAngle: 0, Kind: KindLimb})

	out := s.NewResolved()
	targets := []geometry.Point{
		{X: 40, Y: 40},
		{X: -30, Y: 70},
		{X: 70, Y: 20},
		{X: 0, Y: -10},
	}
	for _, bend := range []BendDir{BendPos, BendNeg} {
		for _, tgt := range targets {
			p := s.RestPose()
			ok := SolveIK2(s, p, up, lo, tgt, bend)
			if !ok {
				continue // unreachable target; skip the landing assertion
			}
			s.Resolve(p, out)
			ptClose(t, out.End[lo], tgt, "IK tip should land on reachable target")
		}
	}
}

func TestSolveIK2Unreachable(t *testing.T) {
	s := NewSkeleton()
	up := s.AddBone(Bone{Name: "upper", Parent: NoParent, Length: 50, RestAngle: 0, Kind: KindLimb})
	lo := s.AddBone(Bone{Name: "lower", Parent: up, Length: 50, RestAngle: 0, Kind: KindLimb})
	p := s.RestPose()
	// Far beyond reach (max 100) → false, chain fully extended toward it.
	if SolveIK2(s, p, up, lo, geometry.Pt(500, 0), BendPos) {
		t.Error("expected unreachable target to return false")
	}
	out := s.NewResolved()
	s.Resolve(p, out)
	ptClose(t, out.End[lo], geometry.Pt(100, 0), "unreachable: extend straight toward target")
}

func TestBurstInterfaces(t *testing.T) {
	var _ mobject.Mobject = (*Burst)(nil)
	var _ animation.Scaler = (*Burst)(nil)
	var _ animation.Revealer = (*Burst)(nil)
	var _ animation.Positioner = (*Burst)(nil)
}

// fakeBox is a minimal Positioner for testing HandCarry.
type fakeBox struct {
	x, y float64
	st   stylePkg.Style
}

func (f *fakeBox) Render(render.Renderer, stylePkg.Context) {}
func (f *fakeBox) Bounds() geometry.Rect                    { return geometry.Rect{} }
func (f *fakeBox) Children() []mobject.Mobject              { return nil }
func (f *fakeBox) Seed() int64                              { return 0 }
func (f *fakeBox) Style() *stylePkg.Style                   { return &f.st }
func (f *fakeBox) SetStyle(s stylePkg.Style)                { f.st = s }
func (f *fakeBox) Position() (float64, float64)             { return f.x, f.y }
func (f *fakeBox) SetPosition(x, y float64)                 { f.x, f.y = x, y }

func TestJointTipMatchesResolve(t *testing.T) {
	s, _, b1 := twoBone()
	fig := NewFigure(1, s)
	out := s.NewResolved()
	s.Resolve(fig.pose, out)
	ptClose(t, fig.JointTip(b1), out.End[b1], "JointTip should equal resolved End")
	ptClose(t, fig.JointBase(b1), out.Start[b1], "JointBase should equal resolved Start")
}

func TestBoneToTouchesOnlyOneBone(t *testing.T) {
	s, b0, b1 := twoBone()
	fig := NewFigure(1, s)
	fig.pose.Angle[b1] = Deg(33) // pre-existing on another bone
	anim := BoneTo(fig, b0, Deg(90), time.Second, easing.Linear)
	anim.Apply(1)
	if math.Abs(fig.pose.Angle[b0]-Deg(90)) > 1e-9 {
		t.Errorf("BoneTo target bone = %.4f, want %.4f", fig.pose.Angle[b0], Deg(90))
	}
	if math.Abs(fig.pose.Angle[b1]-Deg(33)) > 1e-9 {
		t.Errorf("BoneTo clobbered another bone: %.4f", fig.pose.Angle[b1])
	}
}

func TestHandCarryPinsObjectToHand(t *testing.T) {
	s, _, b1 := twoBone()
	fig := NewFigure(1, s)
	box := &fakeBox{}
	carry := HandCarry(fig, b1, box, time.Second, 5, -7)
	carry.Apply(0.5)
	hand := fig.JointTip(b1)
	if math.Abs(box.x-(hand.X+5)) > 1e-9 || math.Abs(box.y-(hand.Y-7)) > 1e-9 {
		t.Errorf("carried box at (%.3f,%.3f), want hand+offset (%.3f,%.3f)", box.x, box.y, hand.X+5, hand.Y-7)
	}
}

func TestReachIKLandsHandOnTarget(t *testing.T) {
	s := NewSkeleton()
	up := s.AddBone(Bone{Name: "u", Parent: NoParent, Length: 60, RestAngle: 0, Kind: KindLimb})
	lo := s.AddBone(Bone{Name: "l", Parent: up, Length: 55, RestAngle: 0, Kind: KindLimb})
	fig := NewFigure(1, s)
	target := geometry.Pt(40, 50) // within reach (max 115)
	anim := ReachIK(fig, up, lo, target, time.Second, BendPos, easing.Linear)
	anim.Apply(1)
	ptClose(t, fig.JointTip(lo), target, "ReachIK at t=1 should land the hand on target")
}

func TestBipedTopologicalOrder(t *testing.T) {
	s, _ := NewBiped(1)
	for i := 0; i < s.NumBones(); i++ {
		if p := s.Bone(BoneID(i)).Parent; p >= BoneID(i) {
			t.Errorf("bone %d has parent %d (must be < own index)", i, p)
		}
	}
}
