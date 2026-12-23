package sysviz

import (
	"fmt"
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/scene"
)

// Component is what a Board can hold: any mobject that can be moved
// and scaled. Everything in sysviz qualifies.
type Component interface {
	mobject.Mobject
	animation.Positioner
	animation.Scaler
}

// Board keeps one diagram on screen for a whole video. Reserve dashed
// slots up front, Place components into them as each problem demands
// one, and use Spotlight to talk about part of the picture.
//
//	b := sysviz.NewBoard(s)
//	b.Reserve("cache", 700, -300, 320, 200)
//	...
//	st.Play(b.Place("cache", cache, 600*time.Millisecond))
//	st.Play(b.Connect("web-cache", "web", "cache", 400*time.Millisecond))
//
// Names are shared by components and links. Using an unknown name is a
// programming error and panics with that name.
type Board struct {
	s     *scene.Scene
	seed  int64
	slots map[string]*Slot
	items map[string]mobject.Mobject
	order []string
}

// NewBoard constructs an empty board on s.
func NewBoard(s *scene.Scene) *Board {
	return &Board{s: s, seed: 900000, slots: map[string]*Slot{}, items: map[string]mobject.Mobject{}}
}

func (b *Board) nextSeed() int64 { b.seed++; return b.seed }

// Reserve draws an empty dashed slot at (x, y).
func (b *Board) Reserve(name string, x, y, w, h float64) *Slot {
	if _, dup := b.slots[name]; dup {
		panic(fmt.Sprintf("sysviz: Board slot %q reserved twice", name))
	}
	sl := NewSlot(b.nextSeed(), w, h, "").MoveTo(x, y).WithZ(-2)
	b.slots[name] = sl
	b.s.Add(sl)
	return sl
}

// Add puts m on the board where it already stands, without animation.
func (b *Board) Add(name string, m mobject.Mobject) {
	if _, dup := b.items[name]; dup {
		panic(fmt.Sprintf("sysviz: Board already has %q", name))
	}
	b.items[name] = m
	b.order = append(b.order, name)
	b.s.Add(m)
}

// Place pops m into the slot called name, shrinking it to fit if it is
// larger, and dissolves the dashed outline. Without a slot of that name
// it pops in where it stands.
func (b *Board) Place(name string, m Component, dur time.Duration) animation.Animation {
	fit := 1.0
	if s, ok := m.(interface{ VisualScale() float64 }); ok {
		fit = s.VisualScale()
	}
	slot := b.slots[name]
	if slot != nil {
		m.SetPosition(slot.x, slot.y)
		r := m.Bounds()
		fit *= math.Min(1, math.Min(slot.w/math.Max(r.Width(), 1), slot.h/math.Max(r.Height(), 1)))
	}
	m.SetVisualScale(0)
	b.Add(name, m)
	return tween(m, dur, func() func(float64) {
		return func(p float64) {
			// Overshoot slightly, then settle on the fitted size.
			m.SetVisualScale(fit * (p + .12*math.Sin(math.Pi*p)))
			if slot != nil {
				slot.reveal = 1 - p
				if p >= 1 {
					b.s.Remove(slot)
				}
			}
		}
	})
}

// Connect draws a link between two named components and stores it as
// name. Style the link through Link afterwards, or build one yourself
// and pass it to AddLink.
func (b *Board) Connect(name, from, to string, dur time.Duration) animation.Animation {
	return b.AddLink(name, NewLink(b.nextSeed(), b.Get(from), b.Get(to)), dur)
}

// AddLink draws in an existing link and stores it as name.
func (b *Board) AddLink(name string, l *Link, dur time.Duration) animation.Animation {
	l.reveal = 0
	b.Add(name, l)
	return valueTo(l, dur, &l.reveal, 1)
}

// Get returns the named component or link.
func (b *Board) Get(name string) mobject.Mobject {
	m, ok := b.items[name]
	if !ok {
		panic(fmt.Sprintf("sysviz: Board has no %q", name))
	}
	return m
}

// Link returns the named link.
func (b *Board) Link(name string) *Link {
	l, ok := b.Get(name).(*Link)
	if !ok {
		panic(fmt.Sprintf("sysviz: Board item %q is not a link", name))
	}
	return l
}

// Remove fades the named item out and takes it off the board.
func (b *Board) Remove(name string, dur time.Duration) animation.Animation {
	m := b.Get(name)
	delete(b.items, name)
	for i, n := range b.order {
		if n == name {
			b.order = append(b.order[:i:i], b.order[i+1:]...)
			break
		}
	}
	return tween(m, dur, func() func(float64) {
		from := opacityOf(m)
		return func(p float64) {
			setOpacity(m, from*(1-p))
			if p >= 1 {
				b.s.Remove(m)
			}
		}
	})
}

// Spotlight dims everything on the board except names. Call it with no
// names to bring the whole board back.
func (b *Board) Spotlight(dur time.Duration, names ...string) animation.Animation {
	keep := map[string]bool{}
	for _, n := range names {
		b.Get(n)
		keep[n] = true
	}
	var anims []animation.Animation
	for _, n := range b.order {
		m, to := b.items[n], 0.22
		if len(names) == 0 || keep[n] {
			to = 1
		}
		anims = append(anims, tween(m, dur, func() func(float64) {
			from := opacityOf(m)
			return func(p float64) { setOpacity(m, lerp(from, to, p)) }
		}))
	}
	if len(anims) == 0 {
		return animation.Wait(dur)
	}
	return animation.Parallel(anims...)
}

// Region returns the bounds of the named items plus a margin, for
// framing them with a camera.
func (b *Board) Region(margin float64, names ...string) geometry.Rect {
	var r geometry.Rect
	for i, n := range names {
		if i == 0 {
			r = b.Get(n).Bounds()
		} else {
			r = r.Union(b.Get(n).Bounds())
		}
	}
	return r.Inset(-margin)
}

func opacityOf(m mobject.Mobject) float64 {
	if o := m.Style().Opacity; o != nil {
		return *o
	}
	return 1
}

func setOpacity(m mobject.Mobject, v float64) { m.Style().Opacity = &v }
