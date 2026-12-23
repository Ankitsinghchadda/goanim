package backdrop_test

import (
	"image/color"
	"testing"

	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
	"github.com/ankitsinghchadda/goanim/mobjects/backdrop"
)

func TestStudioBackdropRender(t *testing.T) {
	r := render.NewCanvasRenderer(render.Options{Supersample: 1})
	bg := backdrop.NewStudio(1, 640, 360).WithPattern(backdrop.PatternDots)
	r.BeginFrame(640, 360, color.Black)
	bg.Render(r, style.NewContext())
	if r.Image() == nil {
		t.Fatalf("expected non-nil studio backdrop frame")
	}

	bgGrid := backdrop.NewStudio(2, 640, 360).WithPattern(backdrop.PatternGrid).ClearOrbs().
		WithOrb(0, 0, 260, color.RGBA{0x22, 0xD3, 0xEE, 0xFF}, 0.2)
	r.BeginFrame(640, 360, color.Black)
	bgGrid.Render(r, style.NewContext())
	if r.Image() == nil {
		t.Fatalf("expected non-nil studio grid backdrop frame")
	}
}

func TestStudioThemesRender(t *testing.T) {
	themes := []backdrop.StudioTheme{
		backdrop.ThemeMidnightStudio,
		backdrop.ThemeObsidianEditorial,
		backdrop.ThemeBlueprintSlate,
	}
	r := render.NewCanvasRenderer(render.Options{Supersample: 1})
	for i, th := range themes {
		bg := backdrop.NewStudioWithTheme(int64(10+i), 640, 360, th)
		r.BeginFrame(640, 360, th.TopLeft)
		bg.Render(r, style.NewContext())
		if r.Image() == nil {
			t.Fatalf("expected non-nil frame for theme %q", th.Name)
		}
	}
}
