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

// AppRow is one line of the mock app: a pictogram, a value and an
// optional button.
type AppRow struct {
	Glyph  Glyph
	Name   string  // optional text beside the glyph
	Count  float64 // shown when ShowCount is set
	Button string  // empty = no button

	ShowCount bool
	press     float64
	gray      float64
}

// Phone is a handset running a small mock app.
type Phone struct {
	Base[Phone]
	label   string
	app     string
	appIcon Glyph
	rows    []*AppRow
	toast   string
	toastC  color.RGBA
	toastV  float64
	spin    float64
	spinV   float64
	accent  color.RGBA
	badge   float64
	badgeOK bool
	signal  float64
}

// NewPhone constructs a phone showing an app named app.
func NewPhone(seed int64, label, app string, rows ...AppRow) *Phone {
	ph := &Phone{label: label, app: app, accent: Ink, signal: 1}
	for _, r := range rows {
		r := r
		ph.rows = append(ph.rows, &r)
	}
	ph.init(ph, seed, 224, 396, ph.paint)
	return ph
}

// WithAppIcon sets the pictogram beside the app name.
func (ph *Phone) WithAppIcon(g Glyph) *Phone { ph.appIcon = g; return ph }

// WithAccent recolors the case.
func (ph *Phone) WithAccent(c color.RGBA) *Phone { ph.accent = c; return ph }

// Row returns row i (0-based) for direct edits between beats.
func (ph *Phone) Row(i int) *AppRow { return ph.rows[i] }

// CountTo animates row i's number.
func (ph *Phone) CountTo(i int, v float64, dur time.Duration) animation.Animation {
	return valueTo(ph, dur, &ph.rows[i].Count, v)
}

// Press taps row i's button: it depresses, lights up, and releases.
func (ph *Phone) Press(i int, dur time.Duration) animation.Animation {
	return tween(ph, dur, func() func(float64) {
		return func(p float64) { ph.rows[i].press = math.Sin(math.Pi * p) }
	})
}

// GrayTo replaces row i with a loading placeholder (1) or restores it (0).
func (ph *Phone) GrayTo(i int, v float64, dur time.Duration) animation.Animation {
	return valueTo(ph, dur, &ph.rows[i].gray, clamp01(v))
}

// ToastIn shows a message bar at the bottom of the screen.
func (ph *Phone) ToastIn(msg string, c color.RGBA, dur time.Duration) animation.Animation {
	return tween(ph, dur, func() func(float64) {
		ph.toast, ph.toastC = msg, c
		return func(p float64) { ph.toastV = p }
	})
}

// ToastOut hides the message bar.
func (ph *Phone) ToastOut(dur time.Duration) animation.Animation {
	return valueTo(ph, dur, &ph.toastV, 0)
}

// Loading shows a spinner that turns for the whole duration, then hides.
func (ph *Phone) Loading(turns float64, dur time.Duration) animation.Animation {
	return tween(ph, dur, func() func(float64) {
		return func(p float64) {
			ph.spin = p * turns
			ph.spinV = clamp01(math.Min(p, 1-p) * 12)
		}
	})
}

// SignalTo sets reception strength (0 = none, shown as a crossed meter).
func (ph *Phone) SignalTo(v float64, dur time.Duration) animation.Animation {
	return valueTo(ph, dur, &ph.signal, clamp01(v))
}

// BadgeIn pops a green check (ok) or red cross onto the corner.
func (ph *Phone) BadgeIn(ok bool, dur time.Duration) animation.Animation {
	return tween(ph, dur, func() func(float64) {
		ph.badgeOK = ok
		return func(p float64) { ph.badge = p }
	})
}

func (ph *Phone) paint(p *pen) {
	p.rect(0, 0, 224, 396, 26, ink{fill: Panel, stroke: ph.accent, w: 3.5})
	p.line(-22, 181, 22, 181, mix(Border, Ink, .3), 4)
	p.line(-26, -181, 26, -181, mix(Border, Ink, .3), 4)
	p.rect(0, 0, 196, 336, 9, ink{fill: PanelDeep, stroke: Border, w: 1.8})
	for i := 0; i < 4; i++ {
		c := Border
		if ph.signal*4 > float64(i)+0.01 {
			c = Green
		}
		h := 4 + 3*float64(i)
		p.rect(66+float64(i)*6, 180+h/2-7, 4, h, 1, ink{fill: c})
	}
	if ph.signal < 0.05 {
		p.line(62, 174, 88, 190, Red, 2.5)
	}

	x := -84.0
	if ph.appIcon != GlyphNone {
		drawGlyph(p, ph.appIcon, -74, 146, 26, Ink)
		x = -56
	}
	size := 19.0
	if w := p.measure(ph.app, size, serif, true); w > 84-x {
		size *= (84 - x) / w
	}
	p.text(ph.app, x, 146, size, serif, Ink, render.AlignLeft, true)
	p.line(-90, 126, 90, 126, Border, 1.5)

	top, bottom := 116.0, -160.0
	n := len(ph.rows)
	if n > 0 {
		h := math.Min(76, (top-bottom-44)/float64(n))
		for i, r := range ph.rows {
			ph.row(p, r, top-h*(float64(i)+0.5), h-9)
		}
	}
	if ph.spinV > 0 {
		for i := 0; i < 10; i++ {
			a := float64(i) * math.Pi / 5
			b := math.Mod(float64(i)/10+ph.spin, 1)
			p.circle(20*math.Cos(a), -104+20*math.Sin(a), 3.4, ink{fill: mix(PanelDeep, Ink, b*ph.spinV)})
		}
	}
	if v := ph.toastV; v > 0 {
		q := &pen{r: render.Fade(p.r, v), ctx: p.ctx}
		y := -142 - 16*(1-v)
		q.rect(0, y, 180, 36, 7, ink{fill: tint(ph.toastC, .3), stroke: ph.toastC, w: 2})
		ts := 16.0
		if w := q.measure(ph.toast, ts, serif, false); w > 166 {
			ts *= 166 / w
		}
		q.text(ph.toast, 0, y, ts, serif, mix(ph.toastC, Ink, .45), render.AlignCenter, false)
	}
	p.caption(ph.label, -220)
	p.badge(110, 194, ph.badgeOK, ph.badge)
}

func (ph *Phone) row(p *pen, r *AppRow, y, h float64) {
	p.rect(0, y, 180, h, 7, ink{fill: Panel, stroke: mix(Border, Panel, .4), w: 1.5})
	if r.gray > 0 {
		q := &pen{r: render.Fade(p.r, r.gray), ctx: p.ctx}
		q.rect(-62, y, 34, h*.6, 5, ink{fill: Border})
		q.rect(22, y+h*.12, 104, 9, 4, ink{fill: Border})
		q.rect(4, y-h*.16, 68, 9, 4, ink{fill: mix(Border, Panel, .4)})
		p = &pen{r: render.Fade(p.r, 1-r.gray), ctx: p.ctx}
	}
	drawGlyph(p, r.Glyph, -64, y, math.Min(40, h*.85), Ink)
	x := -38.0
	right := 84.0
	if r.Button != "" {
		bw := math.Min(92, p.measure(r.Button, 16, serif, false)+22)
		bh := math.Min(30, h*.72) * (1 - .1*r.press)
		right -= bw + 6
		p.rect(84-bw/2, y, bw*(1-.1*r.press), bh, 6, ink{fill: mix(tint(Orange, .35), Orange, r.press), stroke: Orange, w: 2})
		p.text(r.Button, 84-bw/2, y, 16, serif, mix(mix(Orange, Ink, .5), Background, r.press), render.AlignCenter, false)
	}
	if r.ShowCount {
		s := fmt.Sprintf("%.0f", r.Count)
		p.text(s, right-4, y, 20, serif, Ink, render.AlignRight, false)
		right -= p.measure(s, 20, serif, false) + 10
	}
	if r.Name != "" {
		size := 17.0
		if w := p.measure(r.Name, size, serif, false); w > right-x {
			size *= (right - x) / w
		}
		p.text(r.Name, x, y, size, serif, Ink, render.AlignLeft, false)
	}
}

// Dial is a compact round telemetry meter. The number reads from the
// center; the ring (or needle) shows it against a scale.
type Dial struct {
	Base[Dial]
	label  string
	value  float64
	max    float64
	limit  float64
	needle bool
	watch  bool
	format func(v float64) string
	good   func(v float64) float64
	was    string
	wasV   float64
}

// NewLatencyDial shows a duration in milliseconds, switching to seconds
// from 1000 up. It turns from green to red between 400 ms and 3 s.
func NewLatencyDial(seed int64, label string, ms float64) *Dial {
	d := &Dial{label: label, value: ms, max: 8000, watch: true}
	d.format = FormatMillis
	d.good = func(v float64) float64 { return clamp01(1 - math.Log(math.Max(v, 400)/400)/math.Log(7.5)) }
	d.init(d, seed, 128, 128, d.paint)
	return d
}

// NewRateDial shows a rate per second against max with a needle.
func NewRateDial(seed int64, label string, perSec, max float64) *Dial {
	d := &Dial{label: label, value: perSec, max: max, needle: true}
	d.format = func(v float64) string { return FormatCount(v) + " / s" }
	d.good = func(v float64) float64 {
		if d.limit <= 0 {
			return 1
		}
		return clamp01((d.limit - v) / (d.limit * 0.1))
	}
	d.init(d, seed, 128, 128, d.paint)
	return d
}

// FormatMillis renders 200 as "200 ms" and 8000 as "8.0 s".
func FormatMillis(v float64) string {
	if v >= 999.5 {
		return fmt.Sprintf("%.1f s", v/1000)
	}
	return fmt.Sprintf("%.0f ms", v)
}

// FormatCount renders 1500 as "1,500".
func FormatCount(v float64) string {
	s := fmt.Sprintf("%.0f", math.Abs(v))
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	if v <= -0.5 {
		s = "-" + s
	}
	return s
}

// WithLimit marks a capacity on the scale. Rate dials redden as they
// reach it.
func (d *Dial) WithLimit(v float64) *Dial { d.limit = v; return d }

// WithFormat overrides the number formatting.
func (d *Dial) WithFormat(f func(v float64) string) *Dial { d.format = f; return d }

// Value and SetValue make Dial work with animation.CountTo.
func (d *Dial) Value() float64     { return d.value }
func (d *Dial) SetValue(v float64) { d.value = v }

// Remember shows the current reading crossed out to the left, so a
// change reads as before and after.
func (d *Dial) Remember(dur time.Duration) animation.Animation {
	return tween(d, dur, func() func(float64) {
		d.was = d.format(d.value)
		return func(p float64) { d.wasV = p }
	})
}

// Forget removes the crossed-out reading.
func (d *Dial) Forget(dur time.Duration) animation.Animation { return valueTo(d, dur, &d.wasV, 0) }

func (d *Dial) frac(v float64) float64 {
	if d.watch { // latency spans orders of magnitude, so use a square-root scale
		return clamp01(math.Sqrt(v / d.max))
	}
	return clamp01(v / d.max)
}

func (d *Dial) paint(p *pen) {
	c := mix(Red, Green, d.good(d.value))
	p.circle(0, 0, 62, ink{fill: Panel, stroke: Border, w: 2})
	const a0, a1 = 225.0, -45.0
	p.arc(0, 0, 47, a0, a1, ink{stroke: mix(Panel, Border, .55), w: 11, butt: true})
	f := d.frac(d.value)
	if f > 0.004 {
		p.arc(0, 0, 47, a0, a0+(a1-a0)*f, ink{stroke: c, w: 11, butt: true})
	}
	if d.limit > 0 {
		s, k := math.Sincos((a0 + (a1-a0)*d.frac(d.limit)) * math.Pi / 180)
		p.line(38*k, 38*s, 72*k, 72*s, Red, 3.5)
		p.text("limit", 72*k+22*math.Copysign(1, k), 72*s+11*s, 17, serif, Red, render.AlignCenter, false)
	}
	txt := d.format(d.value)
	y := 0.0
	size, room := 25.0, 74.0
	if d.needle {
		s, k := math.Sincos((a0 + (a1-a0)*f) * math.Pi / 180)
		p.line(0, 4, 34*k, 4+34*s, Ink, 3)
		p.circle(0, 4, 5, ink{fill: Ink})
		y, size, room = -40, 17, 58
	}
	if w := p.measure(txt, size, serif, false); w > room {
		size *= room / w
	}
	p.text(txt, 0, y, size, serif, mix(Ink, c, .55), render.AlignCenter, false)
	if d.watch {
		p.path(arcPath(-46, 48, 11, 0, 360), ink{fill: Background, stroke: Ink, w: 2.2})
		p.line(-46, 48, -46, 55, Ink, 2)
		p.line(-46, 60, -46, 63, Ink, 3.5)
	}
	p.text(d.label, 0, -82, 20, serif, Amber, render.AlignCenter, false)
	if d.wasV > 0 {
		q := &pen{r: render.Fade(p.r, d.wasV), ctx: p.ctx}
		w := q.measure(d.was, 20, serif, false)
		q.text(d.was, -74, 0, 20, serif, Muted, render.AlignRight, false)
		q.path(geometry.LinePath(geometry.Pt(-78-w, 0), geometry.Pt(-78-w+(w+8)*d.wasV, 0)), ink{stroke: Muted, w: 2})
	}
}
