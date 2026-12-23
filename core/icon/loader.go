package icon

import (
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers/rasterizer"
)

// LoadOptions configures a custom-asset icon load.
type LoadOptions struct {
	// Size is the body width (height is derived from the asset's aspect
	// ratio). Default 120.
	Size float64
	// Label is the icon's text label.
	Label string
}

// LoadPNG embeds a PNG or JPEG file as an icon — useful for branded
// service logos that should keep their original colors. The asset is
// drawn at the requested Size, preserving aspect ratio.
func LoadPNG(path string, opts LoadOptions) (*IconBase, error) {
	if opts.Size <= 0 {
		opts.Size = 120
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	b := img.Bounds()
	if b.Dx() == 0 || b.Dy() == 0 {
		return nil, errors.New("icon.LoadPNG: empty image")
	}
	aspect := float64(b.Dy()) / float64(b.Dx())
	bodyH := opts.Size * aspect
	ic := New(0, opts.Size, bodyH, opts.Label)
	ic.Add(&imageMobject{img: img, w: opts.Size, h: bodyH, reveal: 1, scale: 1})
	return ic, nil
}

// LoadSVG parses an SVG file, rasterizes it cleanly at 2x target
// resolution into an in-memory image, and wraps it in an IconBase.
func LoadSVG(path string, opts LoadOptions) (*IconBase, error) {
	if opts.Size <= 0 {
		opts.Size = 120
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	c, err := canvas.ParseSVG(f)
	if err != nil {
		return nil, err
	}
	svgW, svgH := c.Size()
	if svgW <= 0 || svgH <= 0 {
		return nil, errors.New("icon.LoadSVG: empty SVG dimensions")
	}
	targetResW := opts.Size * 2
	scale := targetResW / svgW
	img := rasterizer.Draw(c, canvas.DPMM(scale), canvas.DefaultColorSpace)
	bodyH := opts.Size * (svgH / svgW)
	ic := New(0, opts.Size, bodyH, opts.Label)
	ic.Add(&imageMobject{img: img, w: opts.Size, h: bodyH, reveal: 1, scale: 1})
	return ic, nil
}

// imageMobject draws a raster image centered at (cx, cy) scaled to (w*scale, h*scale).
type imageMobject struct {
	img    image.Image
	w, h   float64
	cx, cy float64
	reveal float64
	scale  float64
}

func (im *imageMobject) Children() []mobject.Mobject  { return nil }
func (im *imageMobject) Seed() int64                  { return 0 }
func (im *imageMobject) Style() *style.Style          { return &style.Style{} }
func (im *imageMobject) SetStyle(style.Style)         {}
func (im *imageMobject) Position() (float64, float64) { return im.cx, im.cy }
func (im *imageMobject) SetPosition(x, y float64)     { im.cx, im.cy = x, y }
func (im *imageMobject) SetReveal(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	im.reveal = v
}
func (im *imageMobject) SetVisualScale(s float64) { im.scale = s }
func (im *imageMobject) Render(r render.Renderer, ctx style.Context) {
	if im.img == nil || im.reveal <= 0 || im.scale <= 0 {
		return
	}
	eff := ctx.Resolve(style.Style{})
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * im.reveal
	if op <= 0 {
		return
	}
	r.DrawImage(im.img, render.ImageOptions{
		X:       im.cx,
		Y:       im.cy,
		Width:   im.w * im.scale,
		Height:  im.h * im.scale,
		Opacity: op,
	})
}
func (im *imageMobject) Bounds() geometry.Rect {
	s := im.scale
	if s <= 0 {
		s = 1
	}
	return geometry.RectFromCenter(geometry.Pt(im.cx, im.cy), im.w*s, im.h*s)
}
