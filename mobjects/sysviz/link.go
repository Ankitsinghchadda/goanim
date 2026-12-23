package sysviz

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

// Shape picks how a Link travels between its ends.
type Shape uint8

const (
	Smooth   Shape = iota // S-curve leaving and entering perpendicular to the edges
	Straight              // one segment
	Elbow                 // right angles with rounded corners
)

// Link connects two mobjects and carries traffic along its own path.
// It re-reads both ends every frame, so it stays attached while they
// move or scale.
type Link struct {
	seed             int64
	from, to         mobject.Mobject
	fromSide, toSide mobject.Side
	fromOff, toOff   float64
	shape            Shape
	bend             float64
	color            color.RGBA
	width            float64
	dashed           bool
	head             bool
	packets          int
	packetColors     []color.RGBA
	phase            float64
	jitter           float64
	glow             float64
	cut              float64
	reveal           float64
	z                int
	st               style.Style
}

// NewLink connects from and to with a smooth curve.
func NewLink(seed int64, from, to mobject.Mobject) *Link {
	return &Link{seed: seed, from: from, to: to, color: Teal, width: 3, reveal: 1, z: -1}
}

// WithColor sets the line color.
func (l *Link) WithColor(c color.RGBA) *Link { l.color = c; return l }

// WithShape sets the route shape.
func (l *Link) WithShape(s Shape) *Link { l.shape = s; return l }

// WithBend bows a Straight link sideways by d units, for map routes.
func (l *Link) WithBend(d float64) *Link { l.shape, l.bend = Straight, d; return l }

// WithSides pins which edges the link leaves and enters.
func (l *Link) WithSides(from, to mobject.Side) *Link { l.fromSide, l.toSide = from, to; return l }

// WithOffsets slides the ends along their edges, so several links can
// share one edge without overlapping.
func (l *Link) WithOffsets(from, to float64) *Link { l.fromOff, l.toOff = from, to; return l }

// WithDashes draws a dashed line.
func (l *Link) WithDashes() *Link { l.dashed = true; return l }

// WithArrowhead adds an arrowhead at the far end.
func (l *Link) WithArrowhead() *Link { l.head = true; return l }

// WithZ sets the draw order. Links default to -1, just under components.
func (l *Link) WithZ(z int) *Link { l.z = z; return l }

// WithTraffic puts n packets on the link, cycling through colors. Flow
// moves them.
func (l *Link) WithTraffic(n int, colors ...color.RGBA) *Link {
	l.packets, l.packetColors = n, colors
	return l
}

// WithJitter spreads packets across d units for a congested look.
func (l *Link) WithJitter(d float64) *Link { l.jitter = d; return l }

// SetTraffic changes the packet count between beats.
func (l *Link) SetTraffic(n int) { l.packets = n }

func (l *Link) Seed() int64                 { return l.seed }
func (l *Link) Children() []mobject.Mobject { return nil }
func (l *Link) Style() *style.Style         { return &l.st }
func (l *Link) SetStyle(s style.Style)      { l.st = s }
func (l *Link) ZIndex() int                 { return l.z }
func (l *Link) Reveal() float64             { return l.reveal }
func (l *Link) SetReveal(v float64)         { l.reveal = clamp01(v) }
func (l *Link) Bounds() geometry.Rect       { return l.Path().Bounds() }

// Flow moves the packets by cycles full trips. A negative value sends
// them backwards, for replies.
func (l *Link) Flow(cycles float64, dur time.Duration) animation.Animation {
	return loop(l, dur, &l.phase, cycles)
}

// GlowTo highlights the link (1) or returns it to normal (0).
func (l *Link) GlowTo(v float64, dur time.Duration) animation.Animation {
	return valueTo(l, dur, &l.glow, clamp01(v))
}

// CutTo breaks the link with a red cross at its midpoint (1) or repairs
// it (0). Packets stop at the break.
func (l *Link) CutTo(v float64, dur time.Duration) animation.Animation {
	return valueTo(l, dur, &l.cut, clamp01(v))
}

// Send moves payload along the link once.
func (l *Link) Send(payload animation.Positioner, dur time.Duration) animation.Animation {
	return l.travel(payload, dur, 0, 1)
}

// Return moves payload back along the link once.
func (l *Link) Return(payload animation.Positioner, dur time.Duration) animation.Animation {
	return l.travel(payload, dur, 1, 0)
}

func (l *Link) travel(payload animation.Positioner, dur time.Duration, a, b float64) animation.Animation {
	return tween(payload, dur, func() func(float64) {
		return func(p float64) {
			g := l.Path() // resolved per frame so moving ends are followed
			pt := geometry.PointAlongPath(g, (a+(b-a)*p)*geometry.PathLength(g))
			payload.SetPosition(pt.X, pt.Y)
		}
	})
}

func attach(m mobject.Mobject, s mobject.Side, off float64) geometry.Point {
	var pt geometry.Point
	if a, ok := m.(mobject.Attachable); ok {
		pt = a.AttachmentPoint(s)
	} else {
		pt = mobject.AttachToBoundsEdge(m.Bounds(), s)
	}
	if s == mobject.SideLeft || s == mobject.SideRight {
		pt.Y += off
	} else {
		pt.X += off
	}
	return pt
}

// Path returns the current route.
func (l *Link) Path() *geometry.Path {
	fs, ts := l.fromSide, l.toSide
	if fs == mobject.SideAuto {
		fs = mobject.AutoAttach(l.from.Bounds().Center(), l.to.Bounds().Center())
	}
	if ts == mobject.SideAuto {
		ts = mobject.FlipSide(fs)
	}
	a, b := attach(l.from, fs, l.fromOff), attach(l.to, ts, l.toOff)
	g := geometry.NewPath().MoveTo(a.X, a.Y)
	switch l.shape {
	case Straight:
		if l.bend == 0 {
			return g.LineTo(b.X, b.Y)
		}
		n := b.Sub(a).Normalize().Perp().Scale(l.bend * 4 / 3)
		c1, c2 := a.Lerp(b, 0.25).Add(n), a.Lerp(b, 0.75).Add(n)
		return g.CurveTo(c1.X, c1.Y, c2.X, c2.Y, b.X, b.Y)
	case Elbow:
		return elbow(a, b, fs, ts)
	}
	h := math.Max(30, a.Distance(b)*0.42)
	c1 := a.Add(mobject.SideNormal(fs).Scale(h))
	c2 := b.Add(mobject.SideNormal(ts).Scale(h))
	return g.CurveTo(c1.X, c1.Y, c2.X, c2.Y, b.X, b.Y)
}

func elbow(a, b geometry.Point, fs, ts mobject.Side) *geometry.Path {
	horiz := func(s mobject.Side) bool { return s == mobject.SideLeft || s == mobject.SideRight }
	pts := []geometry.Point{a}
	switch {
	case horiz(fs) && horiz(ts):
		m := (a.X + b.X) / 2
		pts = append(pts, geometry.Pt(m, a.Y), geometry.Pt(m, b.Y))
	case !horiz(fs) && !horiz(ts):
		m := (a.Y + b.Y) / 2
		pts = append(pts, geometry.Pt(a.X, m), geometry.Pt(b.X, m))
	case horiz(fs):
		pts = append(pts, geometry.Pt(b.X, a.Y))
	default:
		pts = append(pts, geometry.Pt(a.X, b.Y))
	}
	pts = append(pts, b)
	g := geometry.NewPath().MoveTo(a.X, a.Y)
	for i := 1; i < len(pts)-1; i++ {
		c := pts[i]
		r := math.Min(16, math.Min(c.Distance(pts[i-1]), c.Distance(pts[i+1]))/2)
		in := c.Add(pts[i-1].Sub(c).Normalize().Scale(r))
		out := c.Add(pts[i+1].Sub(c).Normalize().Scale(r))
		g.LineTo(in.X, in.Y).CurveTo(c.X, c.Y, c.X, c.Y, out.X, out.Y)
	}
	return g.LineTo(b.X, b.Y)
}

// Render draws the line, then its traffic.
func (l *Link) Render(r render.Renderer, ctx style.Context) {
	op := style.TokensFor(ctx.Resolve(l.st)).OpacityScale
	if op <= 0 || l.reveal <= 0 {
		return
	}
	p := &pen{r: render.Fade(r, op), ctx: ctx}
	g := l.Path()
	n := geometry.PathLength(g)
	if n < 1 {
		return
	}
	drawn := g
	if l.reveal < 1 {
		drawn = geometry.PathPrefix(g, n*l.reveal)
	}
	k := ink{stroke: mix(l.color, Red, 0.6*l.cut), w: l.width}
	if l.dashed {
		k.dash, k.butt = []float64{4, 3}, true
	}
	if l.glow > 0 {
		p.path(drawn, ink{stroke: mix(Background, l.color, 0.45*l.glow), w: l.width + 9*l.glow})
		k.w += 1.5 * l.glow
	}
	p.path(drawn, k)
	end := geometry.PointAlongPath(g, n)
	if l.head && l.reveal > 0.95 {
		d := end.Sub(geometry.PointAlongPath(g, n-6)).Normalize()
		q := d.Perp()
		a, b := end.Sub(d.Scale(14)).Add(q.Scale(8)), end.Sub(d.Scale(14)).Sub(q.Scale(8))
		p.poly(ink{stroke: k.stroke, w: l.width}, false, a.X, a.Y, end.X, end.Y, b.X, b.Y)
	}
	if l.reveal >= 1 {
		for i := 0; i < l.packets; i++ {
			c := Blue
			if len(l.packetColors) > 0 {
				c = l.packetColors[i%len(l.packetColors)]
			}
			u := math.Mod(l.phase+(float64(i)+0.5)/float64(l.packets), 1)
			if u < 0 {
				u++
			}
			if l.cut > 0.5 && u > 0.5 {
				continue
			}
			pt := geometry.PointAlongPath(g, u*n)
			pt.Y += (hash01(l.seed, i) - 0.5) * l.jitter
			fade := math.Min(1, math.Min(u, 1-u)*14)
			p.circle(pt.X, pt.Y, 6*fade, ink{fill: c})
		}
	}
	if l.cut > 0 {
		m := geometry.PointAlongPath(g, n/2)
		s := 13 * l.cut
		p.circle(m.X, m.Y, s*1.5, ink{fill: Background})
		p.line(m.X-s, m.Y-s, m.X+s, m.Y+s, Red, 5)
		p.line(m.X-s, m.Y+s, m.X+s, m.Y-s, Red, 5)
	}
}
