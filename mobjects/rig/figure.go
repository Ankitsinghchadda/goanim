package rig

import (
	"image/color"
	"math"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/rough"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// Figure is a self-contained Mobject that draws a skeleton as a
// hand-drawn stick figure. It owns the skeleton, the current pose, a
// reusable forward-kinematics buffer, and a per-bone rough-geometry
// cache.
//
// Figure implements the optional animation setter interfaces so the
// existing primitives compose for free:
//
//	Positioner (SetPosition) → MoveTo / Shift slide the whole character
//	Scaler     (SetVisualScale) → PopIn
//	Revealer   (SetReveal) → DrawOn / FadeOut-by-reveal
//	Style()    live pointer → FadeIn / FadeOut / Flash
type Figure struct {
	seed     int64
	skel     *Skeleton
	pose     *Pose
	resolved *Resolved
	style    style.Style
	reveal   float64
	visScale float64
	caches   []boneCache

	// Motion trail (smear): a short history of resolved joint positions,
	// drawn as faded ghost limbs behind the current pose. The trail
	// elongates during fast motion and collapses when the figure is
	// still, mimicking the multi-image smear of hand-drawn 2D action.
	trailN  int
	trailOp float64
	trail   []trailFrame

	face bool // draw eyes + a smile on the head
}

type trailFrame struct {
	start []geometry.Point
	end   []geometry.Point
}

// NewFigure builds a Figure for the skeleton in its rest pose.
func NewFigure(seed int64, skel *Skeleton) *Figure {
	return &Figure{
		seed:     seed,
		skel:     skel,
		pose:     skel.RestPose(),
		resolved: skel.NewResolved(),
		reveal:   1,
		visScale: 1,
		caches:   make([]boneCache, skel.NumBones()),
	}
}

// MoveTo positions the figure's root and returns the receiver for
// chaining at construction.
func (f *Figure) MoveTo(x, y float64) *Figure {
	f.SetPosition(x, y)
	return f
}

// Pose returns the figure's live pose (mutating it changes the figure).
func (f *Figure) Pose() *Pose { return f.pose }

// SetPose replaces the figure's pose with a clone of p.
func (f *Figure) SetPose(p *Pose) { f.pose = p.Clone() }

// Skeleton returns the figure's skeleton.
func (f *Figure) Skeleton() *Skeleton { return f.skel }

// --- Positioner: write/read the Root translation only, so MoveTo/Shift
// compose with pose animations (which touch Angle/Scale) without
// fighting over the Root transform. ---

func (f *Figure) SetPosition(x, y float64) {
	r := f.pose.Root
	r.E, r.F = x, y
	f.pose.Root = r
}
func (f *Figure) Position() (float64, float64) { return f.pose.Root.E, f.pose.Root.F }

// --- Scaler / Revealer ---

func (f *Figure) SetVisualScale(s float64) { f.visScale = s }
func (f *Figure) VisualScale() float64     { return f.visScale }
func (f *Figure) SetReveal(t float64) {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	f.reveal = t
}
func (f *Figure) Reveal() float64 { return f.reveal }

// SetMotionTrail enables (or disables, with frames<=0) a smear trail of
// the given number of past frames at the given peak ghost opacity
// (0..1, relative to the figure's own opacity). Ghosts ramp from faint
// (oldest) to opacity (newest).
func (f *Figure) SetMotionTrail(frames int, opacity float64) {
	f.trailN = frames
	f.trailOp = opacity
	f.trail = nil
}

// WithMotionTrail is the chaining form of SetMotionTrail.
func (f *Figure) WithMotionTrail(frames int, opacity float64) *Figure {
	f.SetMotionTrail(frames, opacity)
	return f
}

// SetFace toggles a simple cute face (two eyes + a smile) drawn on the
// head. WithFace is the chaining form.
func (f *Figure) SetFace(on bool)          { f.face = on }
func (f *Figure) WithFace(on bool) *Figure { f.face = on; return f }

// --- Mobject ---

func (f *Figure) Seed() int64                 { return f.seed }
func (f *Figure) Children() []mobject.Mobject { return nil }
func (f *Figure) Style() *style.Style         { return &f.style }
func (f *Figure) SetStyle(s style.Style) {
	f.style = s
	for i := range f.caches {
		f.caches[i].invalidate()
	}
}

// WithStyle sets the style and returns the receiver for chaining.
func (f *Figure) WithStyle(s style.Style) *Figure { f.SetStyle(s); return f }

// resolveInto applies the visual-scale on top of the pose's Root and
// resolves forward kinematics into out.
func (f *Figure) resolveInto(out *Resolved) {
	if f.visScale != 1 {
		eff := *f.pose
		eff.Root = f.pose.Root.Compose(geometry.Scale(f.visScale))
		f.skel.Resolve(&eff, out)
		return
	}
	f.skel.Resolve(f.pose, out)
}

func (f *Figure) Bounds() geometry.Rect {
	tmp := f.skel.NewResolved()
	f.resolveInto(tmp)
	pts := make([]geometry.Point, 0, f.skel.NumBones()*2)
	for i := range f.skel.bones {
		pts = append(pts, tmp.Start[i], tmp.End[i])
		if f.skel.bones[i].Kind == KindHead {
			r := tmp.Start[i].Distance(tmp.End[i])
			c := tmp.End[i]
			pts = append(pts, geometry.Pt(c.X-r, c.Y-r), geometry.Pt(c.X+r, c.Y+r))
		}
	}
	return geometry.RectFromPoints(pts...)
}

func (f *Figure) Render(rd render.Renderer, ctx style.Context) {
	if f.reveal <= 0 || f.visScale <= 0 {
		return
	}
	f.resolveInto(f.resolved)

	eff := ctx.Resolve(f.style)
	tok := style.TokensFor(eff)

	// Global opacity from reveal (sketch-in feel), folded with the
	// style's own opacity scale.
	revealOp := 1.0
	if f.reveal < 1 {
		revealOp = math.Pow(f.reveal, 0.7)
	}
	op := tok.OpacityScale * revealOp

	// Draw the smear trail first, behind the current pose.
	if f.trailN > 0 && len(f.trail) > 0 {
		f.drawTrail(rd, eff, op)
	}

	for i := range f.skel.bones {
		b := f.skel.bones[i]
		if b.Kind == KindAnchor {
			continue
		}
		start := f.resolved.Start[i]
		end := f.resolved.End[i]
		actualLen := start.Distance(end)
		if b.Length <= 0 || actualLen <= 0 {
			continue
		}
		// Scale factor maps the cached rest-length geometry onto the
		// bone's current world length.
		sf := actualLen / b.Length

		// Squash/stretch reads as a thickness change: a compressed bone
		// (scale < 1) draws fatter, a stretched bone thinner. This is
		// volume preservation faked through stroke width, since strokes
		// have no geometric thickness to scale.
		baseWidth := tok.StrokeWidthPx
		if b.Width > 0 {
			baseWidth = b.Width
		}
		boneScale := f.resolved.Scale[i]
		if boneScale <= 0 {
			boneScale = 1
		}
		width := baseWidth / math.Sqrt(boneScale)

		ps := render.PathStyle{
			Stroke:      style.ApplyOpacity(eff.StrokeColor, op),
			StrokeWidth: width,
			StrokeCap:   render.CapRound,
			StrokeJoin:  render.JoinRound,
		}

		if b.Kind == KindHead {
			// Head circle centered on the bone tip, radius = rest length
			// (scaled by sf). Center is the tip so the head sits above
			// the neck/shoulder where the bone starts.
			center := end
			if tok.Roughness == 0 {
				rd.DrawPath(geometry.EllipsePath(center.X, center.Y, b.Length*sf, b.Length*sf), ps)
			} else {
				rp := f.caches[i].head(f.seed+int64(i), b.Length, eff, tok)
				t := geometry.Translate(center.X, center.Y).Compose(geometry.Scale(sf))
				rd.DrawPath(rp.Transform(t), ps)
			}
			if f.face {
				f.drawFace(rd, center, b.Length*sf, eff, tok, op)
			}
			continue
		}

		// Limb / torso / hand / foot: a stroke from Start to End.
		if tok.Roughness == 0 {
			p := geometry.NewPath()
			p.MoveTo(start.X, start.Y)
			p.LineTo(end.X, end.Y)
			rd.DrawPath(p, ps)
			continue
		}
		rp := f.caches[i].limb(f.seed+int64(i), b.Length, eff, tok)
		// Map canonical local space (0,0)->(L,0) onto the world bone:
		// scale along x to the current length, rotate to world angle,
		// translate to the start joint. The wobble rides rigidly with
		// the bone — it never regenerates, so it does not "boil".
		t := geometry.Translate(start.X, start.Y).
			Compose(geometry.Rotate(f.resolved.Angle[i])).
			Compose(geometry.Scale(sf, 1))
		rd.DrawPath(rp.Transform(t), ps)
	}

	if f.trailN > 0 {
		f.pushTrail()
	}
}

// drawTrail renders the ghost limbs from oldest to newest, opacity
// ramping up with recency. Ghosts are thin clean strokes — cheap, and
// the smear reads as speed rather than as a second hand-drawn figure.
func (f *Figure) drawTrail(rd render.Renderer, eff style.Style, baseOp float64) {
	n := len(f.trail)
	for idx, fr := range f.trail {
		// Oldest (idx 0) faintest; newest strongest.
		recency := float64(idx+1) / float64(n+1)
		op := baseOp * f.trailOp * recency
		// Pre-dim the RGB toward black at FULL alpha rather than using a
		// low alpha — the canvas backend shifts hue on very low-alpha
		// strokes (the same quirk noted for partial-alpha fills), which
		// turned faint ghosts an off-color teal.
		ps := render.PathStyle{
			Stroke:      dimColor(eff.StrokeColor, op),
			StrokeWidth: 2.0,
			StrokeCap:   render.CapRound,
			StrokeJoin:  render.JoinRound,
		}
		for i := range f.skel.bones {
			b := f.skel.bones[i]
			if b.Kind == KindAnchor || b.Length <= 0 {
				continue
			}
			s, e := fr.start[i], fr.end[i]
			if b.Kind == KindHead {
				r := s.Distance(e)
				rd.DrawPath(geometry.EllipsePath(e.X, e.Y, r, r), ps)
				continue
			}
			p := geometry.NewPath()
			p.MoveTo(s.X, s.Y)
			p.LineTo(e.X, e.Y)
			rd.DrawPath(p, ps)
		}
	}
}

// drawFace draws two eyes and a smile inside the head circle centered
// at c with radius r. Kept simple and front-facing — that reads cute
// regardless of which way the body is moving.
func (f *Figure) drawFace(rd render.Renderer, c geometry.Point, r float64, eff style.Style, tok style.Tokens, op float64) {
	ink := style.ApplyOpacity(eff.StrokeColor, op)
	eyeR := r * 0.13
	eyeY := c.Y + r*0.12
	dx := r * 0.34
	for _, ex := range []float64{c.X - dx, c.X + dx} {
		rd.DrawPath(geometry.EllipsePath(ex, eyeY, eyeR, eyeR), render.PathStyle{Fill: ink})
	}
	// Smile: a shallow downward-bulging arc below center.
	mw := r * 0.32
	my := c.Y - r*0.12
	dip := r * 0.26
	smile := geometry.NewPath()
	smile.MoveTo(c.X-mw, my)
	smile.CurveTo(c.X-mw*0.4, my-dip, c.X+mw*0.4, my-dip, c.X+mw, my)
	rd.DrawPath(smile, render.PathStyle{
		Stroke:      ink,
		StrokeWidth: math.Max(2, tok.StrokeWidthPx*0.7),
		StrokeCap:   render.CapRound,
	})
}

// dimColor scales a color's RGB toward black by factor f (0..1) while
// keeping full opacity — an opaque "dimmed" stroke that, over a dark
// background, reads like a faint ghost without tripping the backend's
// low-alpha hue shift.
func dimColor(c color.Color, f float64) color.Color {
	if c == nil {
		return c
	}
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	r, g, b, _ := c.RGBA()
	return color.RGBA{
		R: uint8(float64(r>>8) * f),
		G: uint8(float64(g>>8) * f),
		B: uint8(float64(b>>8) * f),
		A: 0xFF,
	}
}

// pushTrail records the current resolved joint positions, keeping at
// most trailN frames.
func (f *Figure) pushTrail() {
	n := f.skel.NumBones()
	fr := trailFrame{
		start: make([]geometry.Point, n),
		end:   make([]geometry.Point, n),
	}
	copy(fr.start, f.resolved.Start)
	copy(fr.end, f.resolved.End)
	f.trail = append(f.trail, fr)
	if len(f.trail) > f.trailN {
		f.trail = f.trail[len(f.trail)-f.trailN:]
	}
}

// boneCache memoizes a bone's rough geometry generated once in
// canonical LOCAL space. The cached path is reused across frames and
// only affine-transformed to the bone's world placement, mirroring the
// temporal-stability trick used by core/mobject shapes.
type boneCache struct {
	key  boneKey
	path *geometry.Path
}

type boneKey struct {
	seed        int64
	length      float64
	roughness   float64
	bowing      float64
	maxJitter   float64
	strokeWidth float64
	head        bool
}

func (c *boneCache) invalidate() { c.path = nil }

func (c *boneCache) buildKey(seed, length float64, tok style.Tokens, head bool) boneKey {
	return boneKey{
		seed:        int64(seed),
		length:      length,
		roughness:   tok.Roughness,
		bowing:      tok.Bowing,
		maxJitter:   tok.MaxJitter,
		strokeWidth: tok.StrokeWidthPx,
		head:        head,
	}
}

// limb returns a cached rough stroke from (0,0) to (length,0).
// PreserveVertices keeps the endpoints exact so the world transform
// maps the bone precisely onto its joints.
func (c *boneCache) limb(seed int64, length float64, eff style.Style, tok style.Tokens) *geometry.Path {
	k := c.buildKey(float64(seed), length, tok, false)
	if c.path != nil && c.key == k {
		return c.path
	}
	opts := style.RoughOptions(eff, tok, seed)
	opts.PreserveVertices = true
	c.path = rough.RoughLine(geometry.Pt(0, 0), geometry.Pt(length, 0), opts)
	c.key = k
	return c.path
}

// head returns a cached rough circle of radius=length centered at the
// origin.
func (c *boneCache) head(seed int64, length float64, eff style.Style, tok style.Tokens) *geometry.Path {
	k := c.buildKey(float64(seed), length, tok, true)
	if c.path != nil && c.key == k {
		return c.path
	}
	opts := style.RoughOptions(eff, tok, seed)
	c.path = rough.RoughEllipse(0, 0, length, length, opts)
	c.key = k
	return c.path
}
