package icon

import (
	"testing"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

type widthRecorder struct {
	render.Renderer
	b geometry.Rect
}

func (w *widthRecorder) DrawPath(p *geometry.Path, _ render.PathStyle) { w.b = w.b.Union(p.Bounds()) }

// Details used to keep their natural size when the icon was scaled.
func TestVisualScaleScalesDetails(t *testing.T) {
	ib := New(1, 200, 100, "")
	ib.AddDetail(mobject.NewRectangle(2, 180, 80))
	ib.MoveTo(300, 100)
	ib.SetVisualScale(0.5)
	rec := &widthRecorder{b: geometry.Rect{Min: geometry.Pt(1, 1), Max: geometry.Pt(-1, -1)}}
	ctx := style.NewContext()
	ctx.SceneDefault = style.PresetCrisp
	ib.Render(rec, ctx)
	if w := rec.b.Width(); w < 89 || w > 91 {
		t.Fatalf("detail drew %v wide at scale 0.5, want 90", w)
	}
	if c := rec.b.Center(); c.Distance(geometry.Pt(300, 100)) > 1 {
		t.Fatalf("scaled about %v, want icon center", c)
	}
}
