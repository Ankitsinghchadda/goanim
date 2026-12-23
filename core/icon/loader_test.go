package icon_test

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/ankitsinghchadda/goanim/core/icon"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

func TestLoadSVGIconRenders(t *testing.T) {
	dir := t.TempDir()
	svgPath := filepath.Join(dir, "badge.svg")
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100"><rect x="10" y="10" width="80" height="80" fill="#2563EB"/></svg>`
	if err := os.WriteFile(svgPath, []byte(svg), 0o644); err != nil {
		t.Fatal(err)
	}
	ic, err := icon.LoadSVG(svgPath, icon.LoadOptions{Size: 80})
	if err != nil {
		t.Fatalf("LoadSVG: %v", err)
	}
	r := render.NewCanvasRenderer(render.Options{Supersample: 1})
	r.BeginFrame(160, 160, color.RGBA{0xFF, 0xFF, 0xFF, 0xFF})
	ic.Render(r, style.NewContext())
	out := r.Image().(*image.RGBA)
	mid := out.RGBAAt(80, 80)
	if mid.B < 200 || mid.R > 80 {
		t.Fatalf("expected blue SVG center pixel, got %+v", mid)
	}
}
