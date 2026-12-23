package sysviz

import (
	"fmt"
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/render"
)

// Gate is a barrier arm in front of the system: a rate limiter.
type Gate struct {
	Base[Gate]
	label string
	open  float64
}

// NewGate constructs a closed gate.
func NewGate(seed int64, label string) *Gate {
	g := &Gate{label: label}
	g.init(g, seed, 110, 136, g.paint)
	return g
}

// OpenTo raises (1) or lowers (0) the arm.
func (g *Gate) OpenTo(v float64, dur time.Duration) animation.Animation {
	return valueTo(g, dur, &g.open, clamp01(v))
}

func (g *Gate) paint(p *pen) {
	for _, x := range []float64{-42, 42} {
		p.rect(x, -8, 18, 120, 3, ink{fill: Panel, stroke: Amber, w: 2.8})
	}
	p.rect(0, 56, 110, 24, 5, ink{fill: tint(Amber, .3), stroke: Amber, w: 2.8})
	p.circle(0, 56, 5, ink{fill: mix(Red, Green, g.open)})
	// The arm pivots on the left post; its stripes are drawn along it.
	s, c := math.Sincos(g.open * 72 * math.Pi / 180)
	at := func(d, o float64) (float64, float64) { return -40 + d*c - o*s, 6 + d*s + o*c }
	const n, l = 6, 84.0
	for i := 0; i < n; i++ {
		a, b := l*float64(i)/n, l*float64(i+1)/n
		x1, y1 := at(a, -6)
		x2, y2 := at(b, -6)
		x3, y3 := at(b, 6)
		x4, y4 := at(a, 6)
		col := Red
		if i%2 == 1 {
			col = Ink
		}
		p.poly(ink{fill: col}, true, x1, y1, x2, y2, x3, y3, x4, y4)
	}
	p.circle(-40, 6, 7, ink{fill: Panel, stroke: Amber})
	p.text(g.label, 0, 86, 20, serif, Amber, render.AlignCenter, false)
}

// TokenBucket holds a client's remaining request allowance.
type TokenBucket struct {
	Base[TokenBucket]
	label  string
	tokens float64
	max    int
}

// NewTokenBucket constructs a bucket holding tokens of max.
func NewTokenBucket(seed int64, label string, tokens, max int) *TokenBucket {
	b := &TokenBucket{label: label, tokens: float64(tokens), max: max}
	b.init(b, seed, 130, 150, b.paint)
	return b
}

// TokensTo drains or refills the bucket. Tokens drop in from above.
func (b *TokenBucket) TokensTo(n int, dur time.Duration) animation.Animation {
	return valueTo(b, dur, &b.tokens, clampf(float64(n), 0, float64(b.max)))
}

func (b *TokenBucket) paint(p *pen) {
	p.path(arcPath(0, 58, 50, 20, 160), ink{stroke: Muted, w: 2.4})
	p.poly(ink{fill: PanelDeep, stroke: Ink, w: 3}, true, -60, 60, 60, 60, 43, -72, -43, -72)
	rows := int(math.Ceil(float64(b.max) / 3))
	step := math.Min(26, 118/float64(max(1, rows)))
	for i := 0; i < b.max && float64(i) < b.tokens; i++ {
		v := clamp01(b.tokens - float64(i))
		y := -72 + step*(float64(i/3)+.62)
		p.circle(26*float64(i%3-1), y+(1-v)*80, step*.45*math.Min(1, .5+v), ink{fill: tint(Amber, .55), stroke: Amber, w: 2.2})
	}
	p.ellipse(0, 60, 60, 9, ink{stroke: Ink, w: 3})
	n := int(b.tokens + .5)
	c := Amber
	if n == 0 {
		c = Red
	}
	lw, num := p.measure(b.label+"  ", 20, serif, false), fmt.Sprintf("%d / %d", n, b.max)
	nw := p.measure(num, 19, mono, false)
	p.text(b.label, -(lw+nw)/2, -94, 20, serif, Ink, render.AlignLeft, false)
	p.text(num, -(lw+nw)/2+lw, -94, 19, mono, c, render.AlignLeft, false)
}

// Breaker is a knife switch between a caller and a dependency.
// Closed lets calls through; open fails fast.
type Breaker struct {
	Base[Breaker]
	label string
	open  float64
}

// NewBreaker constructs a closed breaker.
func NewBreaker(seed int64, label string) *Breaker {
	b := &Breaker{label: label}
	b.init(b, seed, 164, 84, b.paint)
	return b
}

// OpenTo trips (1), half-opens (0.5) or resets (0) the switch.
func (b *Breaker) OpenTo(v float64, dur time.Duration) animation.Animation {
	return valueTo(b, dur, &b.open, clamp01(v))
}

func (b *Breaker) paint(p *pen) {
	c := mix(Green, Red, b.open)
	p.rect(0, 0, 164, 84, 10, ink{fill: Panel, stroke: Ink, w: 3})
	p.line(-82, -10, -52, -10, c, 3.5)
	p.line(52, -10, 82, -10, c, 3.5)
	p.circle(66, 28, 5, ink{fill: c})
	p.poly(ink{stroke: Muted, w: 3}, false, 44, 4, 44, -10, 60, -10, 60, 4)
	s, k := math.Sincos(b.open * 58 * math.Pi / 180)
	x, y := -52+108*k, -10+108*s
	p.line(-52, -10, x, y, Ink, 6)
	p.circle(-52, -10, 9, ink{fill: Panel, stroke: Ink, w: 3})
	h := geometry.RectanglePath(-15, -9, 30, 18, 4).
		Transform(geometry.Translate(x, y).Compose(geometry.Rotate(b.open * 58 * math.Pi / 180)))
	p.path(h, ink{fill: tint(c, .6), stroke: c, w: 2.5})
	p.caption(b.label, -62)
}

// Service is a wide box for a dependency owned by someone else, with a
// row of pictograms for what it does.
type Service struct {
	Base[Service]
	label  string
	glyphs []Glyph
	cond   condition
}

// NewService constructs a healthy service box.
func NewService(seed int64, label string, glyphs ...Glyph) *Service {
	s := &Service{label: label, glyphs: glyphs}
	s.init(s, seed, math.Max(130, 64*float64(len(glyphs))+36), 104, s.paint)
	return s
}

// SetStatus switches condition immediately.
func (s *Service) SetStatus(st Status) *Service { s.cond = conditionOf(st); return s }

// StatusTo animates to a new condition.
func (s *Service) StatusTo(st Status, dur time.Duration) animation.Animation {
	return tween(s, dur, func() func(float64) {
		from := s.cond
		return func(p float64) { s.cond = from.lerp(conditionOf(st), p) }
	})
}

func (s *Service) paint(p *pen) {
	c := s.cond.outline(Ink)
	p.rect(0, 0, s.w, s.h, 10, ink{fill: s.cond.body(), stroke: c, w: 3})
	for i, g := range s.glyphs {
		drawGlyph(p, g, (float64(i)-float64(len(s.glyphs)-1)/2)*64, 0, 44, mix(Muted, c, .5))
	}
	if d := s.cond.dead; d > 0 {
		p.line(-42, 42, -42+84*d, 42-84*d, Red, 6)
		p.line(42, 42, 42-84*d, 42-84*d, Red, 6)
	}
	p.caption(s.label, -72)
}

// RequestSlots is a server's fixed pool of in-flight requests. A slow
// dependency fills it, and then nothing else gets through.
type RequestSlots struct {
	Base[RequestSlots]
	label string
	n     int
	used  float64
}

// NewRequestSlots constructs n slots with used of them busy.
func NewRequestSlots(seed int64, label string, used, n int) *RequestSlots {
	s := &RequestSlots{label: label, n: n, used: float64(used)}
	s.init(s, seed, 68*float64(n)-6, 62, s.paint)
	return s
}

// UsedTo fills or frees slots.
func (s *RequestSlots) UsedTo(n int, dur time.Duration) animation.Animation {
	return valueTo(s, dur, &s.used, float64(n))
}

func (s *RequestSlots) paint(p *pen) {
	full := s.used >= float64(s.n)-.01
	for i := 0; i < s.n; i++ {
		v := clamp01(s.used - float64(i))
		c := Blue
		if full {
			c = Red
		}
		x := -s.w/2 + 31 + float64(i)*68
		p.rect(x, 0, 62, 62, 8, ink{fill: mix(PanelDeep, c, .35*v), stroke: mix(Border, c, v), w: 2.4})
		if v > 0 {
			drawGlyph(&pen{r: render.Fade(p.r, v), ctx: p.ctx}, GlyphClock, x, 0, 34, c)
		}
	}
	p.caption(s.label, -52)
}
