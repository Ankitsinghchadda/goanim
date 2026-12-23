package cs

import (
	"image/color"
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// PacketStream animates continuous glowing network packets flowing from `from`
// to `to`, with optional bezier arc bend, lane spread, and a rate-limiter
// rejection bounce (`WithDropAt`).
type PacketStream struct {
	seed      int64
	from, to  geometry.Point
	path      *geometry.Path // non-nil: packets follow this path instead of from→to
	pathLen   float64
	count     int
	color     color.Color
	radius    float64
	arcBend   float64 // perpendicular curve offset in user units
	spread    float64 // vertical lane jitter amplitude
	dropAt    float64 // (0, 1): fraction along path where dropped packets deflect; 0 = off
	dropRatio float64 // fraction of packets rejected at dropAt (e.g. 0.5)
	dropColor color.Color
	phase     float64
	reveal    float64
	scale     float64
	zIndex    int
	style     style.Style
}

// NewPacketStream constructs a continuous glowing packet flow from -> to.
func NewPacketStream(seed int64, from, to geometry.Point, count int, col color.Color) *PacketStream {
	if count < 1 {
		count = 1
	}
	if col == nil {
		col = colCyan
	}
	return &PacketStream{
		seed:      seed,
		from:      from,
		to:        to,
		count:     count,
		color:     col,
		radius:    7.5,
		dropColor: colRed,
		reveal:    1,
		scale:     1,
	}
}

// NewPacketStreamAlong constructs a packet flow that follows path exactly,
// e.g. the shaft of a curved or orthogonal arrow:
//
//	cs.NewPacketStreamAlong(seed, arrow.Path(), 4, col)
//
// WithArc has no effect on path-following streams.
func NewPacketStreamAlong(seed int64, path *geometry.Path, count int, col color.Color) *PacketStream {
	n := geometry.PathLength(path)
	ps := NewPacketStream(seed, geometry.PointAlongPath(path, 0), geometry.PointAlongPath(path, n), count, col)
	ps.path, ps.pathLen = path, n
	return ps
}

// at returns the point and unit normal at fraction u of the stream.
func (ps *PacketStream) at(u float64) (geometry.Point, geometry.Point) {
	if ps.path != nil {
		p := geometry.PointAlongPath(ps.path, u*ps.pathLen)
		a := geometry.PointAlongPath(ps.path, math.Max(0, u-0.01)*ps.pathLen)
		b := geometry.PointAlongPath(ps.path, math.Min(1, u+0.01)*ps.pathLen)
		return p, b.Sub(a).Normalize().Perp()
	}
	n := ps.to.Sub(ps.from).Normalize().Perp()
	ctrl := ps.from.Lerp(ps.to, 0.5).Add(n.Scale(ps.arcBend))
	return quadBezier(ps.from, ctrl, ps.to, u), n
}

func (ps *PacketStream) WithArc(bend float64) *PacketStream { ps.arcBend = bend; return ps }
func (ps *PacketStream) WithSpread(s float64) *PacketStream { ps.spread = s; return ps }
func (ps *PacketStream) WithRadius(r float64) *PacketStream { ps.radius = r; return ps }
func (ps *PacketStream) WithDropAt(frac, ratio float64, col color.Color) *PacketStream {
	ps.dropAt = clamp01(frac)
	ps.dropRatio = clamp01(ratio)
	if col != nil {
		ps.dropColor = col
	}
	return ps
}
func (ps *PacketStream) WithZIndex(z int) *PacketStream { ps.zIndex = z; return ps }
func (ps *PacketStream) ZIndex() int                    { return ps.zIndex }
func (ps *PacketStream) Children() []mobject.Mobject    { return nil }
func (ps *PacketStream) Seed() int64                    { return ps.seed }
func (ps *PacketStream) Style() *style.Style            { return &ps.style }
func (ps *PacketStream) SetStyle(s style.Style)         { ps.style = s }
func (ps *PacketStream) SetPhase(p float64)             { ps.phase = p }
func (ps *PacketStream) Phase() float64                 { return ps.phase }
func (ps *PacketStream) SetReveal(v float64)            { ps.reveal = clamp01(v) }
func (ps *PacketStream) Reveal() float64                { return ps.reveal }
func (ps *PacketStream) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	ps.scale = s
}
func (ps *PacketStream) VisualScale() float64 { return ps.scale }

// FlowAnim smoothly advances phase by `cycles` full loops over dur.
// Can be wired straight into storyboard.Stage.SetAmbient for continuous motion.
func (ps *PacketStream) FlowAnim(cycles float64, dur time.Duration) animation.Animation {
	return &flowAnim{ps: ps, cycles: cycles, dur: dur}
}

type flowAnim struct {
	ps        *PacketStream
	basePhase float64
	cycles    float64
	captured  bool
	dur       time.Duration
}

func (f *flowAnim) Apply(t float64) {
	if !f.captured {
		f.basePhase = f.ps.phase
		f.captured = true
	}
	f.ps.phase = f.basePhase + f.cycles*clamp01(t)
}
func (f *flowAnim) Duration() time.Duration    { return f.dur }
func (f *flowAnim) Targets() []mobject.Mobject { return []mobject.Mobject{f.ps} }

func (ps *PacketStream) Bounds() geometry.Rect {
	r := geometry.RectFromPoints(ps.from, ps.to)
	if ps.path != nil {
		r = ps.path.Bounds()
	}
	pad := math.Abs(ps.arcBend) + ps.spread + 40
	return r.Inset(-pad)
}

func (ps *PacketStream) Render(r render.Renderer, ctx style.Context) {
	if ps.reveal <= 0 || ps.scale <= 0 {
		return
	}
	eff := ctx.Resolve(ps.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * ps.reveal
	if op <= 0 {
		return
	}

	if ps.path == nil && ps.from.Distance(ps.to) < 1 || ps.path != nil && ps.pathLen < 1 {
		return
	}

	// Draw subtle guide track connecting source to destination.
	track := ps.path
	if track == nil {
		track = &geometry.Path{}
		track.MoveTo(ps.from.X, ps.from.Y)
		for sIdx := 1; sIdx <= 16; sIdx++ {
			pt, _ := ps.at(float64(sIdx) / 16.0)
			track.LineTo(pt.X, pt.Y)
		}
	}
	r.DrawPath(track, render.PathStyle{
		Stroke:      style.ApplyOpacity(colBorder, op*0.75),
		StrokeWidth: 2 * ps.scale,
		DashArray:   []float64{8 * ps.scale, 8 * ps.scale},
	})

	rad := ps.radius * ps.scale
	for i := 0; i < ps.count; i++ {
		u := math.Mod(ps.phase+float64(i)/float64(ps.count), 1.0)
		if u < 0 {
			u += 1.0
		}
		laneJitter := 0.0
		if ps.spread > 0 {
			laneJitter = math.Sin(float64(i)*2.39996+float64(ps.seed)) * ps.spread * 0.5
		}

		// Deterministic pseudo-random rejection bucket for this packet slot.
		dropped := ps.dropAt > 0 && ps.dropRatio > 0 && fracHash(ps.seed, i) < ps.dropRatio

		pktPos := func(uu float64) (geometry.Point, color.Color, float64) {
			pt, nrm := ps.at(uu)
			nx, ny := nrm.X, nrm.Y
			pt.X += nx * laneJitter
			pt.Y += ny * laneJitter
			c := ps.color
			o := op * fadeEnds(uu)
			if dropped && uu >= ps.dropAt {
				after := (uu - ps.dropAt) / math.Max(0.05, 1.0-ps.dropAt)
				if after > 1 {
					after = 1
				}
				bouncePt, _ := ps.at(ps.dropAt)
				pt.X = bouncePt.X - after*45*ps.scale + nx*laneJitter
				pt.Y = bouncePt.Y - after*after*95*ps.scale - after*18*ps.scale + ny*laneJitter
				c = ps.dropColor
				o = op * (1 - after)
			}
			return pt, c, o
		}

		// 3-dot comet motion trail behind each packet
		for tail := 3; tail >= 1; tail-- {
			tu := math.Mod(u-float64(tail)*0.020+1.0, 1.0)
			if tu > u && u < 0.06 {
				continue
			}
			tpt, tc, to := pktPos(tu)
			tAlpha := to * (0.45 / float64(tail))
			if tAlpha <= 0.02 {
				continue
			}
			tr := rad * (1.0 - 0.18*float64(tail))
			r.DrawPath(geometry.EllipsePath(tpt.X, tpt.Y, tr, tr), render.PathStyle{
				Fill: style.ApplyOpacity(tc, tAlpha),
			})
		}

		pt, col, pktOp := pktPos(u)
		if pktOp <= 0.02 {
			continue
		}
		r.DrawPath(geometry.EllipsePath(pt.X, pt.Y, rad, rad), render.PathStyle{
			Fill:       style.ApplyOpacity(col, pktOp),
			GlowColor:  style.ApplyOpacity(col, pktOp),
			GlowRadius: rad * 1.1,
		})
	}
}

func quadBezier(p0, p1, p2 geometry.Point, t float64) geometry.Point {
	inv := 1 - t
	return geometry.Pt(
		inv*inv*p0.X+2*inv*t*p1.X+t*t*p2.X,
		inv*inv*p0.Y+2*inv*t*p1.Y+t*t*p2.Y,
	)
}

func fadeEnds(u float64) float64 {
	if u < 0.08 {
		return u / 0.08
	}
	if u > 0.92 {
		return (1 - u) / 0.08
	}
	return 1
}

func fracHash(seed int64, i int) float64 {
	h := uint64(seed)*6364136223846793005 + uint64(i)*1442695040888963407
	h ^= h >> 33
	return float64(h%1000) / 1000.0
}
