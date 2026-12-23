package mobject

import (
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// Anchor is an invisible Mobject whose Bounds match an arbitrary user-space
// rectangle, letting direction.UnderlineOn, CircleAround, and Callout attach
// directly to a computed token or sub-region without manual proxy shapes.
type Anchor struct {
	rect  geometry.Rect
	style style.Style
}

// NewAnchor constructs an Anchor covering rect.
func NewAnchor(rect geometry.Rect) *Anchor {
	return &Anchor{rect: rect}
}

func (a *Anchor) Bounds() geometry.Rect        { return a.rect }
func (a *Anchor) Children() []Mobject          { return nil }
func (a *Anchor) Seed() int64                  { return 0 }
func (a *Anchor) Style() *style.Style          { return &a.style }
func (a *Anchor) SetStyle(s style.Style)       { a.style = s }
func (a *Anchor) Position() (float64, float64) { c := a.rect.Center(); return c.X, c.Y }
func (a *Anchor) SetPosition(x, y float64) {
	a.rect = geometry.RectFromCenter(geometry.Pt(x, y), a.rect.Width(), a.rect.Height())
}
func (a *Anchor) Render(render.Renderer, style.Context) {}
