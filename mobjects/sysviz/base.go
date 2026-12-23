package sysviz

import (
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// Base implements the mobject contract shared by every sysviz drawing.
// T is the concrete type, so chained setters keep it. Its w and h are
// the natural (scale 1) size of the body, which links attach to.
type Base[T any] struct {
	self   *T
	draw   func(p *pen)
	seed   int64
	x, y   float64
	w, h   float64
	scale  float64
	reveal float64
	z      int
	st     style.Style
}

func (b *Base[T]) init(self *T, seed int64, w, h float64, draw func(p *pen)) {
	b.self, b.draw, b.seed, b.w, b.h, b.scale, b.reveal = self, draw, seed, w, h, 1, 1
}

// MoveTo centers the drawing at (x, y).
func (b *Base[T]) MoveTo(x, y float64) *T { b.x, b.y = x, y; return b.self }

// WithScale sets the scale of the whole drawing.
func (b *Base[T]) WithScale(s float64) *T { b.SetVisualScale(s); return b.self }

// WithZ sets the draw order relative to other mobjects.
func (b *Base[T]) WithZ(z int) *T { b.z = z; return b.self }

func (b *Base[T]) Seed() int64                  { return b.seed }
func (b *Base[T]) Children() []mobject.Mobject  { return nil }
func (b *Base[T]) Style() *style.Style          { return &b.st }
func (b *Base[T]) SetStyle(s style.Style)       { b.st = s }
func (b *Base[T]) ZIndex() int                  { return b.z }
func (b *Base[T]) Position() (float64, float64) { return b.x, b.y }
func (b *Base[T]) SetPosition(x, y float64)     { b.x, b.y = x, y }
func (b *Base[T]) Reveal() float64              { return b.reveal }
func (b *Base[T]) SetReveal(v float64)          { b.reveal = clamp01(v) }
func (b *Base[T]) VisualScale() float64         { return b.scale }
func (b *Base[T]) SetVisualScale(s float64)     { b.scale = math.Max(0, s) }

// Bounds is the body rectangle. Captions outside the body are excluded,
// so links meet the drawing rather than its label.
func (b *Base[T]) Bounds() geometry.Rect {
	return geometry.RectFromCenter(geometry.Pt(b.x, b.y), b.w*b.scale, b.h*b.scale)
}

// AttachmentPoint returns the midpoint of the named body edge.
func (b *Base[T]) AttachmentPoint(side mobject.Side) geometry.Point {
	return mobject.AttachToBoundsEdge(b.Bounds(), side)
}

// Render draws the mobject.
func (b *Base[T]) Render(r render.Renderer, ctx style.Context) {
	op := style.TokensFor(ctx.Resolve(b.st)).OpacityScale * b.reveal
	if op <= 0 || b.scale <= 0 {
		return
	}
	b.draw(&pen{r: render.Fade(render.Scaled(shifted(r, b.x, b.y), 0, 0, b.scale), op), ctx: ctx, seed: b.seed})
}

// shifted translates drawing calls so mobjects can draw around (0, 0).
func shifted(r render.Renderer, dx, dy float64) render.Renderer {
	return &shiftedRenderer{Renderer: r, dx: dx, dy: dy}
}

type shiftedRenderer struct {
	render.Renderer
	dx, dy float64
}

func (s *shiftedRenderer) DrawPath(p *geometry.Path, st render.PathStyle) {
	if g := st.FillGradient; g != nil {
		ng, d := *g, geometry.Pt(s.dx, s.dy)
		ng.Start, ng.End = g.Start.Add(d), g.End.Add(d)
		st.FillGradient = &ng
	}
	s.Renderer.DrawPath(p.Transform(geometry.Translate(s.dx, s.dy)), st)
}

func (s *shiftedRenderer) DrawText(t string, x, y float64, st render.TextStyle) {
	s.Renderer.DrawText(t, x+s.dx, y+s.dy, st)
}

// pen draws in a mobject's local coordinates: origin at its center,
// Y up, natural scale.
type pen struct {
	r    render.Renderer
	ctx  style.Context
	seed int64
}

// ink describes a shape's paint. Zero-alpha colors are skipped.
type ink struct {
	fill, stroke color.RGBA
	w            float64 // stroke width, default 2.5
	dash         []float64
	butt         bool
}

func (p *pen) path(g *geometry.Path, k ink) {
	st := render.PathStyle{StrokeJoin: render.JoinRound, StrokeCap: render.CapRound, DashArray: k.dash}
	if k.butt {
		st.StrokeCap = render.CapButt
	}
	if k.fill.A > 0 {
		st.Fill = k.fill
	}
	if k.stroke.A > 0 {
		st.Stroke, st.StrokeWidth = k.stroke, k.w
		if k.w == 0 {
			st.StrokeWidth = 2.5
		}
	}
	p.r.DrawPath(g, st)
}

// rect is centered at (x, y).
func (p *pen) rect(x, y, w, h, radius float64, k ink) {
	if w <= 0 || h <= 0 {
		return
	}
	p.path(geometry.RectanglePath(x-w/2, y-h/2, w, h, math.Min(radius, math.Min(w, h)/2)), k)
}

func (p *pen) ellipse(x, y, rx, ry float64, k ink) {
	if rx > 0 && ry > 0 {
		p.path(geometry.EllipsePath(x, y, rx, ry), k)
	}
}

func (p *pen) circle(x, y, r float64, k ink) { p.ellipse(x, y, r, r, k) }

func (p *pen) line(x1, y1, x2, y2 float64, c color.RGBA, w float64) {
	p.path(geometry.LinePath(geometry.Pt(x1, y1), geometry.Pt(x2, y2)), ink{stroke: c, w: w})
}

// poly draws straight segments through x,y pairs.
func (p *pen) poly(k ink, closed bool, xy ...float64) { p.path(polyPath(closed, xy...), k) }

func polyPath(closed bool, xy ...float64) *geometry.Path {
	g := geometry.NewPath().MoveTo(xy[0], xy[1])
	for i := 2; i+1 < len(xy); i += 2 {
		g.LineTo(xy[i], xy[i+1])
	}
	if closed {
		g.Close()
	}
	return g
}

// arc draws a circular arc between angles in degrees (0 = right, CCW).
func (p *pen) arc(x, y, r, from, to float64, k ink) { p.path(arcPath(x, y, r, from, to), k) }

func arcPath(x, y, r, from, to float64) *geometry.Path {
	n := int(math.Abs(to-from)/6) + 2
	g := geometry.NewPath()
	for i := 0; i <= n; i++ {
		s, c := math.Sincos((from + (to-from)*float64(i)/float64(n)) * math.Pi / 180)
		if i == 0 {
			g.MoveTo(x+r*c, y+r*s)
		} else {
			g.LineTo(x+r*c, y+r*s)
		}
	}
	return g
}

type face uint8

const (
	serif face = iota
	mono
	sans
)

// ptPerPx converts an em size in scene units to the renderer's points.
const ptPerPx = 72 / 25.4

func (p *pen) face(f face) render.FontFace {
	fam, def := style.FontSerif, render.DefaultSerif
	switch f {
	case mono:
		fam, def = style.FontMono, render.DefaultMono
	case sans:
		fam, def = style.FontSans, render.DefaultInter
	}
	if ff := p.ctx.Fonts[fam]; ff != nil {
		return ff
	}
	return def()
}

func (p *pen) text(s string, x, y, px float64, f face, c color.RGBA, a render.TextAlign, bold bool) {
	if s == "" || c.A == 0 {
		return
	}
	// The bundled faces have no arrow, so it is drawn as a shape.
	if parts := strings.Split(s, "→"); len(parts) > 1 {
		w := p.measure(s, px, f, bold)
		switch a {
		case render.AlignCenter:
			x -= w / 2
		case render.AlignRight:
			x -= w
		}
		for i, part := range parts {
			if i > 0 {
				k := ink{stroke: c, w: px * .085}
				p.poly(k, false, x+px*.1, y, x+px*.9, y)
				p.poly(k, false, x+px*.62, y+px*.22, x+px*.9, y, x+px*.62, y-px*.22)
				x += px
			}
			p.text(part, x, y, px, f, c, render.AlignLeft, bold)
			x += p.measure(part, px, f, bold)
		}
		return
	}
	p.r.DrawText(s, x, y, render.TextStyle{
		Face: p.face(f), Size: px * ptPerPx, Color: c, Bold: bold, Align: a, Baseline: render.BaselineMiddle,
	})
}

func (p *pen) measure(s string, px float64, f face, bold bool) float64 {
	n := strings.Count(s, "→")
	if n > 0 {
		s = strings.ReplaceAll(s, "→", "")
	}
	w, _ := render.MeasureTextBold(p.face(f), s, px*ptPerPx, bold)
	return w + float64(n)*px
}

// caption is the standard label under a component.
func (p *pen) caption(s string, y float64) {
	p.text(s, 0, y, 21, serif, Ink, render.AlignCenter, false)
}

// badge draws a round check or cross, scaled by v for pop-in.
func (p *pen) badge(x, y float64, ok bool, v float64) {
	if v <= 0 {
		return
	}
	c := Red
	if ok {
		c = Green
	}
	r := 15 * v
	p.circle(x, y, r, ink{fill: tint(c, 0.18), stroke: c})
	if ok {
		p.poly(ink{stroke: c, w: 3}, false, x-r*.45, y, x-r*.1, y-r*.4, x+r*.5, y+r*.4)
	} else {
		p.line(x-r*.38, y-r*.38, x+r*.38, y+r*.38, c, 3)
		p.line(x-r*.38, y+r*.38, x+r*.38, y-r*.38, c, 3)
	}
}

// bar draws a small horizontal load meter, value 0..1.
func (p *pen) bar(x, y, w, h, v float64, c color.RGBA) {
	p.rect(x, y, w, h, h/2, ink{fill: PanelDeep, stroke: Border, w: 1.5})
	if v > 0 {
		fw := math.Max(h, w*clamp01(v))
		p.rect(x-w/2+fw/2, y, fw, h, h/2, ink{fill: c})
	}
}

// loadColor runs green → amber → red as load rises.
func loadColor(v float64) color.RGBA {
	if v < 0.6 {
		return Green
	}
	if v < 0.85 {
		return mix(Green, Amber, (v-0.6)/0.25)
	}
	return mix(Amber, Red, (v-0.85)/0.1)
}

// stateAnim tweens values captured when the animation starts, so state
// changes chain correctly inside a Sequence.
type stateAnim struct {
	target mobject.Mobject
	dur    time.Duration
	ease   animation.EasingFunc
	begin  func() func(p float64)
	step   func(p float64)
}

func (a *stateAnim) Apply(t float64) {
	if a.step == nil {
		a.step = a.begin()
	}
	a.step(a.ease(clamp01(t)))
}
func (a *stateAnim) Duration() time.Duration    { return a.dur }
func (a *stateAnim) Targets() []mobject.Mobject { return []mobject.Mobject{a.target} }

func tween(m mobject.Mobject, dur time.Duration, begin func() func(p float64)) animation.Animation {
	return &stateAnim{target: m, dur: dur, ease: easing.InOutCubic, begin: begin}
}

// valueTo tweens *v to `to`.
func valueTo(m mobject.Mobject, dur time.Duration, v *float64, to float64) animation.Animation {
	return tween(m, dur, func() func(float64) {
		from := *v
		return func(p float64) { *v = lerp(from, to, p) }
	})
}

// lerp interpolates and returns exactly b at p = 1, which a+(b-a)*p
// does not.
func lerp(a, b, p float64) float64 { return a*(1-p) + b*p }

// loop advances *v by cycles at constant speed. Whole cycles repeat
// seamlessly, which makes it safe for storyboard ambient motion.
func loop(m mobject.Mobject, dur time.Duration, v *float64, cycles float64) animation.Animation {
	a := valueTo(m, dur, v, 0).(*stateAnim)
	a.ease = easing.Linear
	a.begin = func() func(float64) {
		from := *v
		return func(p float64) { *v = from + cycles*p }
	}
	return a
}

// hash01 is a deterministic per-index random in [0, 1).
func hash01(seed int64, i int) float64 {
	h := uint64(seed)*0x9E3779B97F4A7C15 + uint64(i+1)*0xBF58476D1CE4E5B9
	h ^= h >> 30
	h *= 0x94D049BB133111EB
	h ^= h >> 31
	return float64(h%100003) / 100003
}
