package direction

import (
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
)

// FrameRect smoothly pans and zooms the camera so rect occupies
// (1 - 2*marginFrac) of the viewport (zoom clamped to [0.5, 3.0]).
func (c *Camera) FrameRect(rect geometry.Rect, sceneW, sceneH int, marginFrac float64, dur time.Duration) animation.Animation {
	if c == nil || rect.Empty() || sceneW <= 0 || sceneH <= 0 {
		return animation.Wait(dur)
	}
	if marginFrac < 0 {
		marginFrac = 0
	} else if marginFrac > 0.45 {
		marginFrac = 0.45
	}
	usableW := float64(sceneW) * (1 - 2*marginFrac)
	usableH := float64(sceneH) * (1 - 2*marginFrac)
	zx := usableW / rect.Width()
	zy := usableH / rect.Height()
	zoom := math.Min(zx, zy)
	if zoom < 0.5 {
		zoom = 0.5
	} else if zoom > 3.0 {
		zoom = 3.0
	}
	center := rect.Center()
	return &camMove{
		cam:    c,
		toCx:   center.X,
		toCy:   center.Y,
		toZoom: zoom,
		dur:    dur,
		ease:   easing.InOutCubic,
	}
}

// FrameMobjects computes the union bounds of targets (accounting for VisualScale
// when implemented) and frames them tightly with FrameRect.
func (c *Camera) FrameMobjects(targets []mobject.Mobject, sceneW, sceneH int, marginFrac float64, dur time.Duration) animation.Animation {
	if c == nil || len(targets) == 0 {
		return animation.Wait(dur)
	}
	var union geometry.Rect
	first := true
	for _, m := range targets {
		if m == nil {
			continue
		}
		b := effectiveMobjectBounds(m)
		if b.Empty() {
			continue
		}
		if first {
			union = b
			first = false
		} else {
			union = union.Union(b)
		}
	}
	if first || union.Empty() {
		return animation.Wait(dur)
	}
	return c.FrameRect(union, sceneW, sceneH, marginFrac, dur)
}

func effectiveMobjectBounds(m mobject.Mobject) geometry.Rect {
	b := m.Bounds()
	// Shapes like Rectangle/Ellipse return natural unscaled bounds from Bounds(),
	// so scale them around their center when VisualScale != 1.
	if vs, ok := m.(interface{ VisualScale() float64 }); ok {
		s := vs.VisualScale()
		if s > 0 && s != 1 {
			switch m.(type) {
			case *mobject.Rectangle, *mobject.Ellipse:
				return geometry.RectFromCenter(b.Center(), b.Width()*s, b.Height()*s)
			}
		}
	}
	return b
}
