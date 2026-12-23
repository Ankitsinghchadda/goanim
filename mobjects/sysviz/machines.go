package sysviz

import (
	"fmt"
	"image/color"
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/render"
)

// Status is a component's visible condition.
type Status uint8

const (
	Healthy    Status = iota // neutral outline, green lights
	Overloaded               // red outline and lights, heat rising
	Dead                     // dark, crossed out
	Idle                     // present but unlit
)

// condition holds the animatable form of Status.
type condition struct{ hot, dead, idle float64 }

func conditionOf(s Status) condition {
	switch s {
	case Overloaded:
		return condition{hot: 1}
	case Dead:
		return condition{dead: 1}
	case Idle:
		return condition{idle: 1}
	}
	return condition{}
}

func (c condition) lerp(d condition, p float64) condition {
	return condition{lerp(c.hot, d.hot, p), lerp(c.dead, d.dead, p), lerp(c.idle, d.idle, p)}
}

func (c condition) outline(base color.RGBA) color.RGBA {
	return mix(mix(base, Red, c.hot), Border, math.Max(c.dead, c.idle*0.8))
}

func (c condition) body() color.RGBA { return mix(mix(Panel, Red, 0.28*c.hot), PanelDeep, c.dead) }

// Server is a three-unit rack server with activity lights, a load
// readout and a health badge.
type Server struct {
	Base[Server]
	label     string
	labelLeft bool
	cond      condition
	accent    color.RGBA
	cpu       float64
	showCPU   float64
	phase     float64
	badge     float64
	badgeOK   bool
}

// NewServer constructs a healthy server.
func NewServer(seed int64, label string) *Server {
	s := &Server{label: label, accent: Ink}
	s.init(s, seed, 118, 150, s.paint)
	return s
}

// WithLabelLeft puts the label at the top left instead of underneath,
// for stacked servers.
func (s *Server) WithLabelLeft() *Server { s.labelLeft = true; return s }

// WithAccent recolors the outline, e.g. Amber for "the one we follow".
func (s *Server) WithAccent(c color.RGBA) *Server { s.accent = c; return s }

// SetStatus switches condition immediately.
func (s *Server) SetStatus(st Status) *Server { s.cond = conditionOf(st); return s }

// StatusTo animates to a new condition.
func (s *Server) StatusTo(st Status, dur time.Duration) animation.Animation {
	return tween(s, dur, func() func(float64) {
		from := s.cond
		return func(p float64) { s.cond = from.lerp(conditionOf(st), p) }
	})
}

// SetCPU shows the CPU readout at v (0..1).
func (s *Server) SetCPU(v float64) *Server { s.cpu, s.showCPU = clamp01(v), 1; return s }

// CPUTo animates the CPU readout to v (0..1), fading it in if hidden.
func (s *Server) CPUTo(v float64, dur time.Duration) animation.Animation {
	return tween(s, dur, func() func(float64) {
		from, show := s.cpu, s.showCPU
		return func(p float64) {
			s.cpu = lerp(from, clamp01(v), p)
			s.showCPU = show + (1-show)*math.Min(1, p*3)
		}
	})
}

// BadgeIn pops a green check (ok) or red cross onto the corner.
func (s *Server) BadgeIn(ok bool, dur time.Duration) animation.Animation {
	return tween(s, dur, func() func(float64) {
		s.badgeOK = ok
		return func(p float64) { s.badge = p }
	})
}

// BadgeOut removes the badge.
func (s *Server) BadgeOut(dur time.Duration) animation.Animation {
	return valueTo(s, dur, &s.badge, 0)
}

// Activity blinks the lights (and drifts the heat) for `cycles` loops.
func (s *Server) Activity(cycles float64, dur time.Duration) animation.Animation {
	return loop(s, dur, &s.phase, cycles)
}

func (s *Server) paint(p *pen) {
	c := s.cond.outline(s.accent)
	p.rect(0, 0, 118, 150, 9, ink{fill: s.cond.body(), stroke: c, w: 3})
	p.line(-44, 62, -18, 62, c, 2.5)
	p.circle(45, 62, 3.5, ink{fill: mix(mix(Green, Red, s.cond.hot), Border, math.Max(s.cond.dead, s.cond.idle))})
	for u := 0; u < 3; u++ {
		y := 33 - float64(u)*41
		p.rect(0, y, 94, 32, 5, ink{fill: mix(PanelDeep, Red, 0.12*s.cond.hot), stroke: mix(Border, c, 0.35), w: 1.8})
		for i := 0; i < 5; i++ {
			k := u*5 + i
			lit := 0.5 + 0.5*math.Sin(2*math.Pi*(s.phase*float64(1+k%3)+hash01(s.seed, k)))
			lit = math.Max(lit, s.cond.hot)
			on := mix(Green, Red, s.cond.hot)
			p.circle(-35+float64(i)*10, y, 2.8, ink{fill: mix(Border, on, lit*(1-s.cond.dead)*(1-s.cond.idle))})
		}
		for i := 0; i < 3; i++ {
			x := 24 + float64(i)*7
			p.line(x, y-7, x, y+7, mix(Border, c, 0.3), 1.8)
		}
	}
	if h := s.cond.hot; h > 0 { // heat wisps
		for i := -1; i <= 1; i++ {
			x := float64(i) * 18
			g := geometry.NewPath()
			for k := 0; k <= 14; k++ {
				t := float64(k) / 14
				px, py := x+4*math.Sin(t*7+float64(i)+2*math.Pi*s.phase), 84+t*34
				if k == 0 {
					g.MoveTo(px, py)
				} else {
					g.LineTo(px, py)
				}
			}
			p.path(g, ink{stroke: mix(Background, Red, 0.55*h), w: 2})
		}
	}
	if d := s.cond.dead; d > 0 {
		p.line(-50, 65, -50+100*d, 65-130*d, Red, 5)
		p.line(50, 65, 50-100*d, 65-130*d, Red, 5)
	}
	if s.labelLeft {
		p.text(s.label, -66, 66, 20, serif, Ink, render.AlignRight, false)
	} else {
		p.caption(s.label, -94)
	}
	if v := s.showCPU; v > 0 {
		lc := loadColor(s.cpu)
		q := &pen{r: render.Fade(p.r, v), ctx: p.ctx}
		q.text("CPU", 74, 52, 21, serif, Ink, render.AlignLeft, false)
		q.text(fmt.Sprintf("%.0f%%", s.cpu*100), 74+q.measure("CPU ", 21, serif, false), 52, 21, serif, lc, render.AlignLeft, false)
		q.bar(132, 32, 116, 8, s.cpu, lc)
	}
	p.badge(66, 72, s.badgeOK, s.badge)
}

// Database is a banded cylinder. It can carry a primary's crown, stand
// in front of its replicas, and show load.
type Database struct {
	Base[Database]
	label    string
	accent   color.RGBA
	cond     condition
	replicas float64
	crown    float64
	load     float64
	showLoad float64
	badge    float64
	badgeOK  bool
	glyph    Glyph
	rows     int
}

// NewDatabase constructs a healthy database.
func NewDatabase(seed int64, label string) *Database {
	d := &Database{label: label, accent: Ink, rows: 5}
	d.init(d, seed, 152, 178, d.paint)
	return d
}

// WithAccent recolors the outline and rows, e.g. one of ShardColors.
func (d *Database) WithAccent(c color.RGBA) *Database { d.accent = c; return d }

// WithCrown marks this database as the primary.
func (d *Database) WithCrown() *Database { d.crown = 1; return d }

// WithReplicas stands n copies behind the database.
func (d *Database) WithReplicas(n int) *Database { d.replicas = float64(n); return d }

// WithGlyph draws a small pictogram on the body.
func (d *Database) WithGlyph(g Glyph) *Database { d.glyph = g; return d }

// SetStatus switches condition immediately.
func (d *Database) SetStatus(st Status) *Database { d.cond = conditionOf(st); return d }

// SetLoad shows the load bar at v (0..1).
func (d *Database) SetLoad(v float64) *Database { d.load, d.showLoad = clamp01(v), 1; return d }

// StatusTo animates to a new condition.
func (d *Database) StatusTo(st Status, dur time.Duration) animation.Animation {
	return tween(d, dur, func() func(float64) {
		from := d.cond
		return func(p float64) { d.cond = from.lerp(conditionOf(st), p) }
	})
}

// LoadTo animates the load bar to v (0..1), fading it in if hidden.
func (d *Database) LoadTo(v float64, dur time.Duration) animation.Animation {
	return tween(d, dur, func() func(float64) {
		from, show := d.load, d.showLoad
		return func(p float64) {
			d.load = lerp(from, clamp01(v), p)
			d.showLoad = show + (1-show)*math.Min(1, p*3)
		}
	})
}

// ReplicasTo slides replicas out from (or back behind) the primary.
func (d *Database) ReplicasTo(n int, dur time.Duration) animation.Animation {
	return valueTo(d, dur, &d.replicas, float64(n))
}

// CrownTo shows or hides the primary's crown, for failover beats.
func (d *Database) CrownTo(on bool, dur time.Duration) animation.Animation {
	to := 0.0
	if on {
		to = 1
	}
	return valueTo(d, dur, &d.crown, to)
}

// BadgeIn pops a green check (ok) or red cross onto the corner.
func (d *Database) BadgeIn(ok bool, dur time.Duration) animation.Animation {
	return tween(d, dur, func() func(float64) {
		d.badgeOK = ok
		return func(p float64) { d.badge = p }
	})
}

func (d *Database) cylinder(p *pen, x, y float64, c, body color.RGBA, detail bool) {
	const rx, ry, top, bot = 76.0, 18.0, 71.0, -71.0
	const k = 0.5523
	side := geometry.NewPath().MoveTo(x-rx, y+top).LineTo(x-rx, y+bot).
		CurveTo(x-rx, y+bot-ry*k, x-rx*k, y+bot-ry, x, y+bot-ry).
		CurveTo(x+rx*k, y+bot-ry, x+rx, y+bot-ry*k, x+rx, y+bot).
		LineTo(x+rx, y+top)
	p.path(side, ink{fill: body, stroke: c, w: 3})
	if detail {
		for _, by := range []float64{24, -24} {
			p.path(geometry.NewPath().MoveTo(x-rx, y+by).
				CurveTo(x-rx, y+by-ry*k, x-rx*k, y+by-ry, x, y+by-ry).
				CurveTo(x+rx*k, y+by-ry, x+rx, y+by-ry*k, x+rx, y+by), ink{stroke: mix(Border, c, 0.35), w: 2})
		}
		rowC := mix(mix(Teal, c, 0.7), Border, d.cond.dead)
		if d.accent == Ink {
			rowC = mix(mix(Teal, Red, d.cond.hot), Border, d.cond.dead)
		}
		for i := 0; i < d.rows; i++ {
			ry := 34 - float64(i)*24
			if d.glyph != GlyphNone && i > 0 && i < 4 {
				continue
			}
			p.line(x-42, y+ry-14, x-42+34+34*hash01(d.seed, i), y+ry-14, rowC, 4)
		}
		if d.glyph != GlyphNone {
			drawGlyph(p, d.glyph, x, y-16, 56, mix(Ink, c, 0.4))
		}
	}
	p.ellipse(x, y+top, rx, ry, ink{fill: mix(body, Ink, 0.05), stroke: c, w: 3})
}

func (d *Database) paint(p *pen) {
	c := d.cond.outline(d.accent)
	body := d.cond.body()
	if d.accent != Ink {
		body = mix(body, d.accent, 0.14)
	}
	for i := int(math.Ceil(d.replicas)); i >= 1; i-- {
		off := math.Min(float64(i), d.replicas)
		d.cylinder(p, off*24, off*10, mix(c, Background, 0.35), body, false)
	}
	d.cylinder(p, 0, 0, c, body, true)
	if d.crown > 0 {
		q := &pen{r: render.Fade(p.r, d.crown), ctx: p.ctx}
		drawGlyph(q, GlyphCrown, 0, 104+14*(1-d.crown), 40, Amber)
	}
	if x := d.cond.dead; x > 0 {
		p.line(-58, 58, -58+116*x, 58-116*x, Red, 6)
		p.line(58, 58, 58-116*x, 58-116*x, Red, 6)
	}
	p.caption(d.label, -108)
	if v := d.showLoad; v > 0 {
		q := &pen{r: render.Fade(p.r, v), ctx: p.ctx}
		lc := loadColor(d.load)
		if d.accent != Ink && d.load < 0.85 {
			lc = d.accent
		}
		q.bar(0, -132, 116, 11, d.load, lc)
	}
	p.badge(80, 88, d.badgeOK, d.badge)
}

// LoadBalancer is a hexagonal traffic splitter with a rotating ring.
type LoadBalancer struct {
	Base[LoadBalancer]
	label  string
	accent color.RGBA
	phase  float64
}

// NewLoadBalancer constructs a load balancer.
func NewLoadBalancer(seed int64, label string) *LoadBalancer {
	l := &LoadBalancer{label: label, accent: Violet}
	l.init(l, seed, 104, 104, l.paint)
	return l
}

// Spin rotates the outer ring, suggesting round-robin work.
func (l *LoadBalancer) Spin(turns float64, dur time.Duration) animation.Animation {
	return loop(l, dur, &l.phase, turns)
}

func (l *LoadBalancer) paint(p *pen) {
	g := geometry.NewPath()
	for i := 0; i < 6; i++ {
		s, c := math.Sincos(math.Pi/2 + float64(i)*math.Pi/3)
		if i == 0 {
			g.MoveTo(52*c, 52*s)
		} else {
			g.LineTo(52*c, 52*s)
		}
	}
	for i := 0; i < 3; i++ {
		a := -360*l.phase + float64(i)*120
		p.arc(0, 0, 64, a, a+70, ink{stroke: mix(Background, l.accent, 0.4), w: 2.5})
	}
	p.path(g.Close(), ink{fill: Panel, stroke: Ink, w: 3})
	c := l.accent
	p.line(-24, 0, -6, 0, c, 3.5)
	for _, dy := range []float64{18, 0, -18} {
		p.poly(ink{stroke: c, w: 3.5}, false, -6, 0, 4, dy, 22, dy)
		p.poly(ink{stroke: c, w: 3.5}, false, 15, dy+6, 22, dy, 15, dy-6)
	}
	p.caption(l.label, -82)
}
