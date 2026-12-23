package rig

import (
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/rough"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// Hand is a self-contained Mobject that draws a sketchy cartoon hand on
// the end of a sleeve/forearm — the "animator's hand" that swoops into a
// diagram, grabs a service box, and flings it offscreen. It is the small,
// lightweight alternative to a full rig.Figure for the "let's just remove
// that service" gag: no body to stage, just a hand reaching in from a
// screen edge.
//
// Local space: the wrist sits at the origin, the hand/fingers point along
// +x, and the forearm extends back along -x (toward the screen edge it
// came from). The whole frame is then placed in the world by a position,
// a pointing angle, and a scale — so to grab something to the LEFT you
// enter from the right edge and point the hand at 180°.
//
// Hand implements the optional animation setter interfaces so the existing
// primitives compose for free:
//
//	Positioner (SetPosition) → MoveTo / Shift slide the hand (by its wrist)
//	Scaler     (SetVisualScale) → PopIn
//	Revealer   (SetReveal) → DrawOn / fade-by-reveal
//	Style()    live pointer → Flash / opacity tweens
//
// Open↔fist is a single Grip scalar (0 open, 1 closed). Because the hand
// regenerates its rough strokes each frame from a FIXED seed, the fingers
// MORPH continuously as Grip changes instead of "boiling" — same trick as
// rig.Figure, but applied to a shape whose geometry (not just transform)
// animates.
type Hand struct {
	seed     int64
	style    style.Style
	pos      geometry.Point // wrist position in world
	angle    float64        // radians; direction the hand points
	scale    float64
	visScale float64
	reveal   float64
	grip     float64 // 0 = open, 1 = closed fist
	armLen   float64 // how far the sleeve extends back from the wrist
	mirror   bool    // flip across the pointing axis (thumb on the other side)
}

// hand proportions in local units (before scale).
const (
	handPalmCx = 14.0
	handPalmRx = 34.0
	handPalmRy = 44.0
	handArmW   = 46.0 // sleeve full width (kept narrower than the hand)
)

// NewHand returns an open cartoon hand pointing along +x, wrist at the
// origin, with sensible default proportions.
func NewHand(seed int64) *Hand {
	return &Hand{
		seed:     seed,
		pos:      geometry.Pt(0, 0),
		angle:    0,
		scale:    1,
		visScale: 1,
		reveal:   1,
		grip:     0,
		armLen:   200,
	}
}

// --- chaining constructors ---

func (h *Hand) WithStyle(s style.Style) *Hand { h.style = s; return h }
func (h *Hand) MoveTo(x, y float64) *Hand     { h.pos = geometry.Pt(x, y); return h }

// WithAngle sets the pointing direction in DEGREES (0 = point right,
// 180 = point left, 90 = point up).
func (h *Hand) WithAngle(deg float64) *Hand { h.angle = Deg(deg); return h }

func (h *Hand) WithScale(s float64) *Hand     { h.scale = s; return h }
func (h *Hand) WithArmLength(l float64) *Hand { h.armLen = l; return h }
func (h *Hand) WithGrip(g float64) *Hand      { h.grip = clamp01t(g); return h }

// WithMirror flips the hand across its pointing axis, putting the thumb on
// the opposite side (use a mirrored hand when entering from the other edge
// so the palm faces the diagram).
func (h *Hand) WithMirror(m bool) *Hand { h.mirror = m; return h }

// --- Positioner (wrist translation) ---

func (h *Hand) SetPosition(x, y float64)     { h.pos = geometry.Pt(x, y) }
func (h *Hand) Position() (float64, float64) { return h.pos.X, h.pos.Y }

// --- Scaler / Revealer ---

func (h *Hand) SetVisualScale(s float64) { h.visScale = s }
func (h *Hand) VisualScale() float64     { return h.visScale }
func (h *Hand) SetReveal(t float64)      { h.reveal = clamp01t(t) }
func (h *Hand) Reveal() float64          { return h.reveal }

// --- grip / aim ---

func (h *Hand) SetGrip(g float64)    { h.grip = clamp01t(g) }
func (h *Hand) Grip() float64        { return h.grip }
func (h *Hand) SetAngle(deg float64) { h.angle = Deg(deg) }
func (h *Hand) AngleDeg() float64    { return h.angle * 180 / math.Pi }

// GripPoint returns the world position of the palm center — where a
// carried object rides. Reflects the live position/angle/scale.
func (h *Hand) GripPoint() geometry.Point {
	return h.worldTransform().Apply(geometry.Pt(handPalmCx, 0))
}

// --- Mobject ---

func (h *Hand) Seed() int64                 { return h.seed }
func (h *Hand) Children() []mobject.Mobject { return nil }
func (h *Hand) Style() *style.Style         { return &h.style }
func (h *Hand) SetStyle(s style.Style)      { h.style = s }

func (h *Hand) worldTransform() geometry.Transform {
	sx := h.scale * h.visScale
	sy := sx
	if h.mirror {
		sy = -sy
	}
	return geometry.Translate(h.pos.X, h.pos.Y).
		Compose(geometry.Rotate(h.angle)).
		Compose(geometry.Scale(sx, sy))
}

func (h *Hand) Bounds() geometry.Rect {
	t := h.worldTransform()
	reach := handPalmCx + handPalmRx + 60
	corners := []geometry.Point{
		{X: -h.armLen, Y: -handArmW},
		{X: -h.armLen, Y: handArmW},
		{X: reach, Y: -handArmW},
		{X: reach, Y: handArmW},
	}
	for i := range corners {
		corners[i] = t.Apply(corners[i])
	}
	return geometry.RectFromPoints(corners...)
}

func (h *Hand) Render(rd render.Renderer, ctx style.Context) {
	if h.reveal <= 0 || h.visScale <= 0 || h.scale <= 0 {
		return
	}
	eff := ctx.Resolve(h.style)
	tok := style.TokensFor(eff)

	revealOp := 1.0
	if h.reveal < 1 {
		revealOp = math.Pow(h.reveal, 0.7)
	}
	op := tok.OpacityScale * revealOp

	// Stroke width must scale with the hand: the world transform scales the
	// path GEOMETRY but not the stroke width, so without this the lines stay
	// hairline-thin on a big hand (fingers look like twigs).
	sx := h.scale * h.visScale
	if sx <= 0 {
		sx = 1
	}
	width := tok.StrokeWidthPx
	if width <= 0 {
		width = 3
	}
	width *= sx
	ps := render.PathStyle{
		Stroke:      style.ApplyOpacity(eff.StrokeColor, op),
		StrokeWidth: width,
		StrokeCap:   render.CapRound,
		StrokeJoin:  render.JoinRound,
	}

	t := h.worldTransform()
	base := style.RoughOptions(eff, tok, h.seed)

	// Digits read as solid fingers, not twigs, when drawn fat with round
	// caps. A SINGLE stroke (no rough multi-stroke overlay) keeps each
	// finger one clean tube instead of a doubled wobbly line.
	fingerW := width * 2.1

	// stroke draws a rough open polyline through local points at the given
	// width. Each gets its own sub-seed so the wobble is stable per element.
	// solid disables the multi-stroke overlay (for fat single-line digits).
	stroke := func(sub int64, w float64, solid bool, pts ...geometry.Point) {
		o := base
		o.Seed = h.seed*131 + sub
		o.Fill = nil
		o.DisableMultiStroke = solid
		p := ps
		p.StrokeWidth = w
		rd.DrawPath(rough.RoughPolyline(pts, o).Transform(t), p)
	}

	// 1) Sleeve / forearm: a long band trailing off toward the edge.
	//    Long edges bow much less than the default so the sleeve reads as
	//    an arm, not a noodle.
	{
		o := base
		o.Seed = h.seed*131 + 1
		o.Fill = nil
		o.Bowing = base.Bowing * 0.25
		armHalf := handArmW / 2
		wristX := handPalmCx - handPalmRx*0.6
		rd.DrawPath(rough.RoughPolyline([]geometry.Point{
			{X: -h.armLen, Y: armHalf},
			{X: wristX, Y: armHalf},
		}, o).Transform(t), ps)
		rd.DrawPath(rough.RoughPolyline([]geometry.Point{
			{X: -h.armLen, Y: -armHalf},
			{X: wristX, Y: -armHalf},
		}, o).Transform(t), ps)
		// Cuff line across the wrist.
		stroke(2, width, false, geometry.Pt(wristX, -armHalf), geometry.Pt(wristX, armHalf))
	}

	// 2) Palm: a rough oval (the back of the hand). A short crease arc near
	//    the wrist adds a little anatomy.
	{
		o := base
		o.Seed = h.seed*131 + 3
		o.Fill = nil
		rd.DrawPath(rough.RoughEllipse(handPalmCx, 0, handPalmRx, handPalmRy, o).Transform(t), ps)
		// thumb-web crease: a short curl on the lower-back of the palm.
		stroke(4, width*0.8, false,
			geometry.Pt(handPalmCx-handPalmRx*0.35, -handPalmRy*0.30),
			geometry.Pt(handPalmCx-handPalmRx*0.05, -handPalmRy*0.55),
			geometry.Pt(handPalmCx+handPalmRx*0.30, -handPalmRy*0.62),
		)
	}

	// 3) Four fingers. Bases sit on a near-vertical KNUCKLE ROW just inside
	//    the front of the palm (not fanned around the oval's rim — that
	//    reads as spider legs), each a fat two-segment stroke with a slight
	//    natural curl even when open. Closed: they SHORTEN and curl into
	//    knuckle bumps (a fist is a rounded blob with knuckles; over-curling
	//    full-length fingers just makes a spiky scribble), and the splay
	//    collapses toward straight-ahead.
	frontX := handPalmCx + handPalmRx*0.46
	spanY := handPalmRy * 0.60 // cluster the fingers into a neat group
	fingerSpec := []struct {
		frac, l1, l2, fan float64 // base position fraction, seg lengths, splay (deg)
	}{
		{0.92, 21, 16, 11},   // little (top), shortest
		{0.31, 27, 21, 4},    // ring
		{-0.31, 30, 24, -4},  // middle (longest)
		{-0.92, 25, 19, -13}, // index (bottom)
	}
	shrink := 1 - 0.50*h.grip // fingers tuck in as the fist closes
	for i, fs := range fingerSpec {
		b := geometry.Pt(frontX, spanY*fs.frac)
		// Splay collapses as the hand closes; whole finger curls forward.
		dir0 := Deg(fs.fan)*(1-0.7*h.grip) - h.grip*Deg(48)
		l1, l2 := fs.l1*shrink, fs.l2*shrink
		knuckle := geometry.Pt(b.X+l1*math.Cos(dir0), b.Y+l1*math.Sin(dir0))
		// Fingers point near-straight forward when open (just a hair of
		// distal curl for life); they fold hard only as the fist closes.
		dir1 := dir0 - Deg(4) - h.grip*Deg(64)
		tip := geometry.Pt(knuckle.X+l2*math.Cos(dir1), knuckle.Y+l2*math.Sin(dir1))
		stroke(int64(10+i), fingerW, true, b, knuckle, tip)
	}

	// 4) Thumb: a short fat digit off the lower-back of the palm, clearly
	//    OPPOSED to the fingers. Open it juts down (and a little back); as
	//    the hand closes it swings up and forward to wrap across the fist.
	{
		tbase := geometry.Pt(handPalmCx-handPalmRx*0.12, -handPalmRy*0.78)
		td0 := Deg(-72) + h.grip*Deg(58)
		tl1 := 19.0 - 3*h.grip
		tl2 := 14.0 - 2*h.grip
		tk := geometry.Pt(tbase.X+tl1*math.Cos(td0), tbase.Y+tl1*math.Sin(td0))
		td1 := td0 + Deg(34) + h.grip*Deg(30)
		tt := geometry.Pt(tk.X+tl2*math.Cos(td1), tk.Y+tl2*math.Sin(td1))
		stroke(20, fingerW, true, tbase, tk, tt)
	}
}

// ===== animations =====

// HandGrip animates the open/close of the hand (Grip 0..1). Compose it in
// Parallel with a move so the hand closes as it lands on a box.
func HandGrip(h *Hand, to float64, dur time.Duration, ease easing.Func) animation.Animation {
	if ease == nil {
		ease = easing.OutCubic
	}
	return &handScalarAnim{
		set:  h.SetGrip,
		from: h.grip, to: clamp01t(to),
		dur: dur, ease: ease, target: h,
	}
}

// HandPointTo animates the hand's pointing direction (degrees), e.g. to
// cock back before a throw and snap forward on release.
func HandPointTo(h *Hand, toDeg float64, dur time.Duration, ease easing.Func) animation.Animation {
	if ease == nil {
		ease = easing.OutCubic
	}
	from := h.AngleDeg()
	return &handScalarAnim{
		set:  func(v float64) { h.SetAngle(v) },
		from: from, to: toDeg,
		dur: dur, ease: ease, target: h, angular: true,
	}
}

type handScalarAnim struct {
	set      func(float64)
	from, to float64
	dur      time.Duration
	ease     easing.Func
	target   mobject.Mobject
	angular  bool
}

func (a *handScalarAnim) Apply(t float64) {
	e := a.ease(clamp01t(t))
	if a.angular {
		// Walk the shortest angular path so a 170°→-170° cock-back doesn't
		// spin the long way round.
		a.set(a.from + shortestDeg(a.from, a.to)*e)
		return
	}
	a.set(a.from + (a.to-a.from)*e)
}
func (a *handScalarAnim) Duration() time.Duration    { return a.dur }
func (a *handScalarAnim) Targets() []mobject.Mobject { return []mobject.Mobject{a.target} }

// shortestDeg returns the signed shortest angular delta from a to b in
// degrees (range (-180, 180]).
func shortestDeg(a, b float64) float64 {
	d := math.Mod(b-a, 360)
	if d > 180 {
		d -= 360
	}
	if d <= -180 {
		d += 360
	}
	return d
}

// HandHold pins a Positioner (a system-design box, say) to the hand's grip
// point for the duration, so it rides wherever the hand goes — the Hand
// analog of HandCarry for a rig.Figure. dx,dy offset the object from the
// exact palm center. Run it in Parallel AFTER the move that places the
// hand, so the grip point is current when the object snaps to it.
//
// Any arrows attached to the carried box re-route to follow it, so yanking
// a service drags its wiring along.
func HandHold(h *Hand, obj animation.Positioner, dur time.Duration, dx, dy float64) animation.Animation {
	return &handHoldAnim{h: h, obj: obj, dur: dur, dx: dx, dy: dy}
}

type handHoldAnim struct {
	h      *Hand
	obj    animation.Positioner
	dur    time.Duration
	dx, dy float64
}

func (a *handHoldAnim) Apply(t float64) {
	_ = t
	p := a.h.GripPoint()
	a.obj.SetPosition(p.X+a.dx, p.Y+a.dy)
}
func (a *handHoldAnim) Duration() time.Duration { return a.dur }
func (a *handHoldAnim) Targets() []mobject.Mobject {
	return []mobject.Mobject{a.h, a.obj}
}
