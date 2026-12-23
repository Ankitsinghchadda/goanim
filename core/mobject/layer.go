package mobject

import (
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// Standard Z-index layers for deterministic render ordering within Scene.
const (
	LayerBackground = -100
	LayerWorld      = 0
	LayerAnnotation = 100
	LayerHUD        = 200
)

// ZIndexed is optionally implemented by mobjects that control their draw
// order relative to siblings in Scene. Mobjects that do not implement it
// default to ZIndex 0 (LayerWorld).
type ZIndexed interface {
	ZIndex() int
}

// Layered wraps any Mobject to assign a Z-index without altering its behavior.
type Layered struct {
	Inner Mobject
	Z     int
}

// OnLayer wraps m with z-index z (stable-sorted during Scene rendering).
func OnLayer(m Mobject, z int) *Layered {
	return &Layered{Inner: m, Z: z}
}

func (l *Layered) ZIndex() int                                 { return l.Z }
func (l *Layered) Render(r render.Renderer, ctx style.Context) { l.Inner.Render(r, ctx) }
func (l *Layered) Bounds() geometry.Rect                       { return l.Inner.Bounds() }
func (l *Layered) Children() []Mobject                         { return l.Inner.Children() }
func (l *Layered) Seed() int64                                 { return l.Inner.Seed() }
func (l *Layered) Style() *style.Style                         { return l.Inner.Style() }
func (l *Layered) SetStyle(s style.Style)                      { l.Inner.SetStyle(s) }
