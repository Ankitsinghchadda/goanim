package sysviz

import (
	"image/color"
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/render"
)

// Title is the running header: a bright topic and a muted gloss,
// "Sharding · shard = group % 4". It is anchored by its left edge.
type Title struct {
	Base[Title]
	topic, gloss string
}

// NewTitle constructs a header; MoveTo places its left end.
func NewTitle(seed int64, topic, gloss string) *Title {
	t := &Title{topic: topic, gloss: gloss}
	t.init(t, seed, 0, 60, func(p *pen) {
		p.text(t.topic, 0, 0, 44, serif, Ink, render.AlignLeft, false)
		p.text(t.gloss, p.measure(t.topic+" ", 44, serif, false), 0, 44, serif, Muted, render.AlignLeft, false)
	})
	return t
}

// NewTitleAt is NewTitle placed at the standard top-left position of a
// 1920x1080 frame.
func NewTitleAt(seed int64, topic, gloss string) *Title {
	return NewTitle(seed, topic, "· "+gloss).MoveTo(-860, 460)
}

// Bounds spans the text, measured with the bundled serif.
func (t *Title) Bounds() geometry.Rect {
	w, _ := render.MeasureText(render.DefaultSerif(), t.topic+" "+t.gloss, 44*ptPerPx*t.scale)
	return geometry.Rect{Min: geometry.Pt(t.x, t.y-30*t.scale), Max: geometry.Pt(t.x+w, t.y+30*t.scale)}
}

// Slot is a dashed placeholder for a component that has not arrived.
type Slot struct {
	Base[Slot]
	label string
}

// NewSlot constructs an empty w x h slot.
func NewSlot(seed int64, w, h float64, label string) *Slot {
	s := &Slot{label: label}
	s.init(s, seed, w, h, func(p *pen) {
		p.rect(0, 0, s.w, s.h, 10, ink{stroke: mix(Background, Border, .75), w: 2, dash: []float64{5, 4}, butt: true})
		p.text(s.label, 0, 0, 20, serif, mix(Background, Muted, .7), render.AlignCenter, false)
	})
	return s
}

// Chip is a small pill for codes, keys and states: "503", "TTL 5 s".
type Chip struct {
	Base[Chip]
	text  string
	color color.RGBA
	glyph Glyph
	mono  bool
	size  float64
}

// NewChip constructs a chip sized to its text.
func NewChip(seed int64, text string, c color.RGBA) *Chip {
	h := &Chip{color: c, size: 22}
	h.init(h, seed, 0, 0, h.paint)
	h.SetText(text)
	return h
}

// WithMono uses the code font.
func (c *Chip) WithMono() *Chip { c.mono = true; c.SetText(c.text); return c }

// WithSize sets the text height.
func (c *Chip) WithSize(px float64) *Chip { c.size = px; c.SetText(c.text); return c }

// WithGlyph adds a pictogram before the text.
func (c *Chip) WithGlyph(g Glyph) *Chip { c.glyph = g; c.SetText(c.text); return c }

// SetText replaces the text and resizes the chip.
func (c *Chip) SetText(s string) {
	c.text = s
	f := render.DefaultSerif()
	if c.mono {
		f = render.DefaultMono()
	}
	w, _ := render.MeasureText(f, s, c.size*ptPerPx)
	c.w, c.h = w+c.size*1.1, c.size*1.7
	if c.glyph != GlyphNone {
		c.w += c.size * 1.4
	}
}

func (c *Chip) paint(p *pen) {
	p.rect(0, 0, c.w, c.h, c.h*.22, ink{fill: tint(c.color, .28), stroke: c.color, w: 2.2})
	f, x := serif, 0.0
	if c.mono {
		f = mono
	}
	if c.glyph != GlyphNone {
		x = c.size * .7
		drawGlyph(p, c.glyph, -c.w/2+c.size*1.1, 0, c.size*1.1, c.color)
	}
	p.text(c.text, x, 0, c.size, f, mix(c.color, Ink, .4), render.AlignCenter, false)
}

// Entry is one row of a Store.
type Entry struct {
	Glyph Glyph
	Text  string
	Chip  string // small outlined note at the right, e.g. "TTL 5 s"
	Color color.RGBA
	v     float64
}

// Store is a titled panel of rows for keyed data: a cache, a session
// store, idempotency keys, breaker states.
type Store struct {
	Base[Store]
	title, note string
	icon        Glyph
	accent      color.RGBA
	entries     []*Entry
	rowH        float64
	active      float64
	activeV     float64
}

// NewStore constructs a w x h panel.
func NewStore(seed int64, title, note string, w, h float64, entries ...Entry) *Store {
	s := &Store{title: title, note: note, accent: Amber, rowH: 44}
	for _, e := range entries {
		e := e
		e.v = 1
		s.entries = append(s.entries, &e)
	}
	s.init(s, seed, w, h, s.paint)
	return s
}

// WithAccent sets the border color.
func (s *Store) WithAccent(c color.RGBA) *Store { s.accent = c; return s }

// WithIcon draws a pictogram in the header.
func (s *Store) WithIcon(g Glyph) *Store { s.icon = g; return s }

// WithRowHeight sets row spacing.
func (s *Store) WithRowHeight(h float64) *Store { s.rowH = h; return s }

// Entry returns row i (0-based) for direct edits between beats.
func (s *Store) Entry(i int) *Entry { return s.entries[i] }

// Put adds a row, or replaces the row whose Text begins with key.
// Pass key "" to always append.
func (s *Store) Put(key string, e Entry, dur time.Duration) animation.Animation {
	return tween(s, dur, func() func(float64) {
		var row *Entry
		for _, x := range s.entries {
			if key != "" && len(x.Text) >= len(key) && x.Text[:len(key)] == key {
				row = x
			}
		}
		if row == nil {
			row = &Entry{}
			s.entries = append(s.entries, row)
		}
		*row = e
		return func(p float64) { row.v = p }
	})
}

// Evict fades out row i and removes it.
func (s *Store) Evict(i int, dur time.Duration) animation.Animation {
	return tween(s, dur, func() func(float64) {
		row := s.entries[i]
		return func(p float64) {
			row.v = 1 - p
			if p >= 1 {
				for k, x := range s.entries {
					if x == row {
						s.entries = append(s.entries[:k:k], s.entries[k+1:]...)
						break
					}
				}
			}
		}
	})
}

// ActivateRow slides a highlight onto row i, for state machines.
func (s *Store) ActivateRow(i int, dur time.Duration) animation.Animation {
	return tween(s, dur, func() func(float64) {
		from, v := s.active, s.activeV
		if v == 0 {
			from = float64(i)
		}
		return func(p float64) { s.active, s.activeV = from+(float64(i)-from)*p, v+(1-v)*p }
	})
}

func (s *Store) paint(p *pen) {
	const head = 44.0
	top := s.h / 2
	p.rect(0, 0, s.w, s.h, 10, ink{fill: Panel, stroke: s.accent, w: 3})
	p.text(s.title, -s.w/2+18, top-head/2-2, 23, serif, Ink, render.AlignLeft, true)
	p.text(s.note, -s.w/2+30+p.measure(s.title, 23, serif, true), top-head/2-2, 19, serif, Muted, render.AlignLeft, false)
	if s.icon != GlyphNone {
		drawGlyph(p, s.icon, s.w/2-28, top-head/2-2, 28, s.accent)
	}
	ih := s.h - head - 12
	p.rect(0, -s.h/2+12+ih/2, s.w-24, ih, 7, ink{fill: PanelDeep, stroke: mix(Panel, s.accent, .25), w: 1.5})
	y0 := top - head - 6 - s.rowH/2
	if s.activeV > 0 && len(s.entries) > 0 {
		c := s.accent
		if e := s.entries[int(clampf(s.active+.5, 0, float64(len(s.entries)-1)))]; e.Color.A > 0 {
			c = e.Color
		}
		p.rect(0, y0-s.active*s.rowH, s.w-28, s.rowH-6, 4, ink{fill: mix(PanelDeep, c, .35*s.activeV)})
	}
	for i, e := range s.entries {
		q := &pen{r: render.Fade(p.r, e.v), ctx: p.ctx}
		y := y0 - float64(i)*s.rowH
		if y < -s.h/2+12 {
			break
		}
		x := -s.w/2 + 26
		if e.Glyph != GlyphNone {
			drawGlyph(q, e.Glyph, x+12, y, 27, Ink)
			x += 36
		}
		c := Ink
		if e.Color.A > 0 {
			c = mix(e.Color, Ink, .35)
		}
		right := s.w/2 - 22
		if e.Chip != "" {
			cw := q.measure(e.Chip, 15, mono, false) + 16
			q.rect(right-cw/2, y, cw, 24, 5, ink{stroke: Muted, w: 1.5})
			q.text(e.Chip, right-cw/2, y, 15, mono, Muted, render.AlignCenter, false)
			right -= cw + 8
		}
		size := 19.0
		if w := q.measure(e.Text, size, mono, false); w > right-x {
			size *= (right - x) / w
		}
		q.text(e.Text, x, y, size, mono, c, render.AlignLeft, false)
	}
}

func clampf(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// Table shows database rows under a tab, for "what is stored now".
type Table struct {
	Base[Table]
	name    string
	columns []string
	rows    []*tableRow
	accent  color.RGBA
	rowH    float64
}

type tableRow struct {
	cells []string
	v     float64
	flash float64
	bad   bool
}

// NewTable constructs a table w units wide; its height follows its rows.
func NewTable(seed int64, name string, w float64, columns ...string) *Table {
	t := &Table{name: name, columns: columns, accent: Teal, rowH: 36}
	t.init(t, seed, w, 50, t.paint)
	return t
}

// WithAccent sets the border color.
func (t *Table) WithAccent(c color.RGBA) *Table { t.accent = c; return t }

// WithRow appends a visible row.
func (t *Table) WithRow(cells ...string) *Table {
	t.rows = append(t.rows, &tableRow{cells: cells, v: 1})
	t.fit()
	return t
}

// fit grows downward: the header stays where it is while rows arrive.
func (t *Table) fit() {
	h := 44.0 + 6
	for _, r := range t.rows {
		h += t.rowH * r.v
	}
	t.y -= (h - t.h) / 2 * t.scale
	t.h = h
}

// Insert adds a row with a highlight. Mark duplicates or errors with bad.
func (t *Table) Insert(bad bool, dur time.Duration, cells ...string) animation.Animation {
	return tween(t, dur, func() func(float64) {
		r := &tableRow{cells: cells, bad: bad}
		t.rows = append(t.rows, r)
		return func(p float64) {
			r.v = clamp01(p * 2)
			r.flash = math.Sin(math.Pi*p) + boolf(bad)*p*.6
			t.fit()
		}
	})
}

// Update overwrites row i in place, flashing it: an upsert.
func (t *Table) Update(i int, dur time.Duration, cells ...string) animation.Animation {
	return tween(t, dur, func() func(float64) {
		r := t.rows[i]
		return func(p float64) {
			if p > .3 {
				r.cells, r.bad = cells, false
			}
			r.flash = math.Sin(math.Pi * p)
		}
	})
}

// Remove collapses row i.
func (t *Table) Remove(i int, dur time.Duration) animation.Animation {
	return tween(t, dur, func() func(float64) {
		r := t.rows[i]
		return func(p float64) {
			r.v = 1 - p
			if p >= 1 {
				for k, x := range t.rows {
					if x == r {
						t.rows = append(t.rows[:k:k], t.rows[k+1:]...)
						break
					}
				}
			}
			t.fit()
		}
	})
}

func boolf(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func (t *Table) paint(p *pen) {
	top := t.h / 2
	tw := p.measure(t.name, 17, mono, false) + 24
	p.rect(-t.w/2+10+tw/2, top+10, tw, 40, 6, ink{fill: tint(t.accent, .3), stroke: t.accent, w: 2})
	p.text(t.name, -t.w/2+10+tw/2, top+15, 17, mono, Ink, render.AlignCenter, false)
	p.rect(0, 0, t.w, t.h, 8, ink{fill: tint(t.accent, .06), stroke: t.accent, w: 2.4})
	cw := (t.w - 32) / float64(max(1, len(t.columns)))
	for i, c := range t.columns {
		p.text(c, -t.w/2+20+float64(i)*cw, top-22, 17, serif, t.accent, render.AlignLeft, false)
	}
	p.line(-t.w/2+10, top-41, t.w/2-10, top-41, mix(Panel, t.accent, .6), 1.6)
	y := top - 44
	for _, r := range t.rows {
		h := t.rowH * r.v
		q := &pen{r: render.Fade(p.r, r.v), ctx: p.ctx}
		c := Green
		if r.bad {
			c = Red
		}
		if r.flash > 0 {
			q.rect(0, y-h/2, t.w-12, h-4, 4, ink{fill: mix(Panel, c, .4*clamp01(r.flash))})
		}
		for i, cell := range r.cells {
			q.text(cell, -t.w/2+20+float64(i)*cw, y-h/2, 18, mono, Ink, render.AlignLeft, false)
		}
		y -= h
	}
}

// Queue is a pipe of waiting messages. Messages enter at the left and
// leave at the right.
type Queue struct {
	Base[Queue]
	label string
	count float64
	cap   int
	glyph Glyph
	color color.RGBA
	phase float64
}

// NewQueue constructs a queue holding n of capacity messages.
func NewQueue(seed int64, label string, n, capacity int) *Queue {
	q := &Queue{label: label, count: float64(n), cap: max(1, capacity), glyph: GlyphEnvelope, color: Ink}
	q.init(q, seed, 52*float64(q.cap)+36, 58, q.paint)
	return q
}

// WithAccent colors the pipe, e.g. Red for a dead letter queue.
func (q *Queue) WithAccent(c color.RGBA) *Queue { q.color = c; return q }

// WithGlyph changes the message pictogram.
func (q *Queue) WithGlyph(g Glyph) *Queue { q.glyph = g; return q }

// CountTo grows or drains the queue.
func (q *Queue) CountTo(n int, dur time.Duration) animation.Animation {
	return valueTo(q, dur, &q.count, float64(n))
}

// Advance shifts messages toward the exit by n places while the length
// stays constant: work arriving as fast as it leaves.
func (q *Queue) Advance(n float64, dur time.Duration) animation.Animation {
	return loop(q, dur, &q.phase, n)
}

func (q *Queue) paint(p *pen) {
	p.rect(0, 0, q.w, q.h, 12, ink{fill: Panel, stroke: q.color, w: 3})
	for i := 1; i < q.cap; i++ {
		x := q.w/2 - 18 - float64(i)*52
		p.line(x, -20, x, 20, mix(Panel, Border, .6), 1.5)
	}
	slide := q.phase - math.Floor(q.phase)
	for i := 0; i < q.cap && float64(i) < q.count; i++ {
		v := clamp01(q.count - float64(i))
		x := q.w/2 - 44 - (float64(i)-slide)*52
		if i == 0 {
			v *= 1 - slide
		}
		drawGlyph(&pen{r: render.Fade(p.r, v), ctx: p.ctx}, q.glyph, x, 0, 36, Ink)
	}
	if extra := int(q.count+.5) - q.cap; extra > 0 {
		p.text("+"+FormatCount(float64(extra)), -q.w/2-12, 0, 19, serif, Amber, render.AlignRight, false)
	}
	p.caption(q.label, -q.h/2-19)
}

// Whiteboard is a framed board of numbered questions for hooks and
// closing checklists.
type Whiteboard struct {
	Base[Whiteboard]
	title string
	items []*boardItem
}

type boardItem struct {
	glyph                 Glyph
	question, tag, answer string
	v, a                  float64
}

// NewWhiteboard constructs an empty w x h board.
func NewWhiteboard(seed int64, title string, w, h float64) *Whiteboard {
	b := &Whiteboard{title: title}
	b.init(b, seed, w, h, b.paint)
	return b
}

// WithItem appends a hidden question; AskAnim and AnswerAnim reveal it.
func (b *Whiteboard) WithItem(g Glyph, question, tag, answer string) *Whiteboard {
	b.items = append(b.items, &boardItem{glyph: g, question: question, tag: tag, answer: answer})
	return b
}

// ShowAll reveals every question and answer immediately.
func (b *Whiteboard) ShowAll() *Whiteboard {
	for _, it := range b.items {
		it.v, it.a = 1, 1
	}
	return b
}

// AskAnim writes question i.
func (b *Whiteboard) AskAnim(i int, dur time.Duration) animation.Animation {
	return valueTo(b, dur, &b.items[i].v, 1)
}

// AnswerAnim reveals question i's tag and answer.
func (b *Whiteboard) AnswerAnim(i int, dur time.Duration) animation.Animation {
	return valueTo(b, dur, &b.items[i].a, 1)
}

func (b *Whiteboard) paint(p *pen) {
	p.rect(0, 0, b.w, b.h, 12, ink{fill: mix(Background, Panel, .8), stroke: Ink, w: 6})
	p.rect(0, 0, b.w-30, b.h-30, 5, ink{stroke: mix(Panel, Border, .4), w: 1.5})
	p.rect(0, -b.h/2, b.w*.36, 22, 9, ink{fill: Panel, stroke: Ink, w: 3})
	x := -b.w / 2
	p.text(b.title, x+80, b.h/2-85, 42, serif, Ink, render.AlignLeft, false)
	if len(b.items) == 0 {
		return
	}
	step := math.Min(120, (b.h-190)/float64(len(b.items)))
	fit := func(s string, size, w float64) float64 {
		if m := p.measure(s, size, serif, false); m > w {
			return size * w / m
		}
		return size
	}
	for i, it := range b.items {
		y := b.h/2 - 150 - step*(float64(i)+.5)
		q := &pen{r: render.Fade(p.r, it.v), ctx: p.ctx}
		q.circle(x+82, y, 24, ink{stroke: Ink, w: 2.6})
		q.text(string(rune('1'+i)), x+82, y, 25, serif, Ink, render.AlignCenter, false)
		drawGlyph(q, it.glyph, x+148, y, 44, Muted)
		q.text(it.question, x+192, y, fit(it.question, 32, b.w*.4-192), serif, Ink, render.AlignLeft, false)
		a := &pen{r: render.Fade(p.r, it.a), ctx: p.ctx}
		if it.tag != "" {
			tw := a.measure(it.tag, 22, serif, false) + 30
			tx := x + b.w*.5
			a.rect(tx, y, tw, 40, 8, ink{fill: tint(Amber, .3), stroke: Amber, w: 2.2})
			a.text(it.tag, tx, y, 22, serif, mix(Amber, Ink, .3), render.AlignCenter, false)
		}
		a.text(it.answer, x+b.w*.6, y, fit(it.answer, 27, b.w*.37), serif, Green, render.AlignLeft, false)
	}
}
