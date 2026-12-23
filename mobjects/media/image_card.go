// Package media provides real-world documentary proof mobjects for goanim:
// framed image cards (with drop shadows, rounded corners, tilt, source
// citations, and Ken Burns pans), animated highlighter sweeps, and pop-out
// quote magnifiers.
package media

import (
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// ImageCard displays a real-world raster image (book scan, RFC, paper
// screenshot, blog quote, or photo) in full video-editor presentation style:
// rounded corners, layered soft drop shadow, optional border/tilt, source
// crop, Ken Burns motion, and a frosted source citation tag.
type ImageCard struct {
	seed         int64
	img          image.Image
	cx, cy       float64
	w, h         float64
	cornerRadius float64
	shadow       bool
	borderColor  color.Color
	borderWidth  float64
	rotationDeg  float64
	crop         image.Rectangle
	citation     string
	ignoreCamera bool
	zIndex       int
	reveal       float64
	scale        float64
	style        style.Style
}

// NewImageCard constructs a framed image card centered at (0, 0).
// If h <= 0 and img has non-empty bounds, height is derived from aspect ratio.
func NewImageCard(seed int64, img image.Image, w, h float64) *ImageCard {
	if h <= 0 && img != nil {
		b := img.Bounds()
		if b.Dx() > 0 && b.Dy() > 0 {
			h = w * float64(b.Dy()) / float64(b.Dx())
		}
	}
	return &ImageCard{
		seed:         seed,
		img:          img,
		w:            w,
		h:            h,
		cornerRadius: 14,
		shadow:       true,
		borderColor:  color.RGBA{0x94, 0xA3, 0xB8, 0xFF},
		borderWidth:  2,
		reveal:       1,
		scale:        1,
	}
}

// LoadImageCard decodes a PNG or JPEG file from path and returns an ImageCard.
func LoadImageCard(seed int64, path string, w, h float64) (*ImageCard, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return NewImageCard(seed, img, w, h), nil
}

func (c *ImageCard) MoveTo(x, y float64) *ImageCard        { c.cx, c.cy = x, y; return c }
func (c *ImageCard) SetPosition(x, y float64)              { c.cx, c.cy = x, y }
func (c *ImageCard) Position() (float64, float64)          { return c.cx, c.cy }
func (c *ImageCard) Size() (float64, float64)              { return c.w, c.h }
func (c *ImageCard) WithCornerRadius(r float64) *ImageCard { c.cornerRadius = r; return c }
func (c *ImageCard) WithShadow(enabled bool) *ImageCard    { c.shadow = enabled; return c }
func (c *ImageCard) WithBorder(col color.Color, width float64) *ImageCard {
	c.borderColor = col
	c.borderWidth = width
	return c
}
func (c *ImageCard) WithRotation(deg float64) *ImageCard      { c.rotationDeg = deg; return c }
func (c *ImageCard) WithCrop(rect image.Rectangle) *ImageCard { c.crop = rect; return c }
func (c *ImageCard) Crop() image.Rectangle                    { return c.crop }
func (c *ImageCard) WithCitation(text string) *ImageCard      { c.citation = text; return c }
func (c *ImageCard) WithIgnoreCamera(ignore bool) *ImageCard  { c.ignoreCamera = ignore; return c }
func (c *ImageCard) WithZIndex(z int) *ImageCard              { c.zIndex = z; return c }
func (c *ImageCard) ZIndex() int                              { return c.zIndex }
func (c *ImageCard) Children() []mobject.Mobject              { return nil }
func (c *ImageCard) Seed() int64                              { return c.seed }
func (c *ImageCard) Style() *style.Style                      { return &c.style }
func (c *ImageCard) SetStyle(s style.Style)                   { c.style = s }
func (c *ImageCard) WithStyle(s style.Style) *ImageCard       { c.style = s; return c }

func (c *ImageCard) SetReveal(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	c.reveal = v
}
func (c *ImageCard) Reveal() float64 { return c.reveal }

func (c *ImageCard) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	c.scale = s
}
func (c *ImageCard) VisualScale() float64 { return c.scale }

// Bounds returns the visual bounding box at the active VisualScale.
func (c *ImageCard) Bounds() geometry.Rect {
	s := c.scale
	if s <= 0 {
		s = 1
	}
	w, h := c.w*s, c.h*s
	if c.rotationDeg == 0 {
		return geometry.RectFromCenter(geometry.Pt(c.cx, c.cy), w, h)
	}
	rad := math.Abs(c.rotationDeg) * math.Pi / 180
	bw := w*math.Cos(rad) + h*math.Sin(rad)
	bh := w*math.Sin(rad) + h*math.Cos(rad)
	return geometry.RectFromCenter(geometry.Pt(c.cx, c.cy), bw, bh)
}

// NormalizedRect converts top-left normalized [0,1]x[0,1] coordinates
// relative to the card (u=0 left, u=1 right; v=0 top, v=1 bottom) into a
// user-space geometry.Rect accounting for card center and VisualScale.
func (c *ImageCard) NormalizedRect(u0, v0, u1, v1 float64) geometry.Rect {
	if u0 > u1 {
		u0, u1 = u1, u0
	}
	if v0 > v1 {
		v0, v1 = v1, v0
	}
	s := c.scale
	if s <= 0 {
		s = 1
	}
	w, h := c.w*s, c.h*s
	left := c.cx - w/2
	top := c.cy + h/2
	return geometry.Rect{
		Min: geometry.Pt(left+u0*w, top-v1*h),
		Max: geometry.Pt(left+u1*w, top-v0*h),
	}
}

func (c *ImageCard) pixelCropForUV(u0, v0, u1, v1 float64) image.Rectangle {
	if c.img == nil {
		return image.Rectangle{}
	}
	base := c.img.Bounds()
	if !c.crop.Empty() {
		base = base.Intersect(c.crop)
	}
	bw, bh := float64(base.Dx()), float64(base.Dy())
	return image.Rect(
		base.Min.X+int(math.Round(u0*bw)),
		base.Min.Y+int(math.Round(v0*bh)),
		base.Min.X+int(math.Round(u1*bw)),
		base.Min.Y+int(math.Round(v1*bh)),
	).Intersect(base)
}

func (c *ImageCard) rotatedRectPath(cx, cy, w, h, rad float64) *geometry.Path {
	return c.rotatePath(geometry.RectanglePath(cx-w/2, cy-h/2, w, h, rad))
}

func (c *ImageCard) rotatePath(p *geometry.Path) *geometry.Path {
	if c.rotationDeg == 0 || p == nil {
		return p
	}
	tf := geometry.Translate(c.cx, c.cy).
		Compose(geometry.Rotate(c.rotationDeg * math.Pi / 180)).
		Compose(geometry.Translate(-c.cx, -c.cy))
	return p.Transform(tf)
}

func (c *ImageCard) rotatePoint(pt geometry.Point) geometry.Point {
	if c.rotationDeg == 0 {
		return pt
	}
	rad := c.rotationDeg * math.Pi / 180
	dx, dy := pt.X-c.cx, pt.Y-c.cy
	return geometry.Pt(
		c.cx+dx*math.Cos(rad)-dy*math.Sin(rad),
		c.cy+dx*math.Sin(rad)+dy*math.Cos(rad),
	)
}

// Render draws shadow layers, the rounded image, optional border, and citation tag.
func (c *ImageCard) Render(r render.Renderer, ctx style.Context) {
	if c.img == nil || c.reveal <= 0 || c.scale <= 0 || c.w <= 0 || c.h <= 0 {
		return
	}
	eff := ctx.Resolve(c.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * c.reveal
	if op <= 0 {
		return
	}

	w, h := c.w*c.scale, c.h*c.scale
	rad := c.cornerRadius * c.scale

	if c.shadow {
		shadows := []struct {
			dx, dy, expand, alpha float64
		}{
			{4 * c.scale, -7 * c.scale, 18 * c.scale, 0.14},
			{3 * c.scale, -5 * c.scale, 10 * c.scale, 0.22},
			{2 * c.scale, -3 * c.scale, 4 * c.scale, 0.30},
		}
		for _, sh := range shadows {
			sp := c.rotatedRectPath(c.cx+sh.dx, c.cy+sh.dy, w+sh.expand, h+sh.expand, rad+sh.expand*0.35)
			r.DrawPath(sp, render.PathStyle{
				Fill:         style.ApplyOpacity(color.RGBA{0x02, 0x06, 0x17, 0xFF}, op*sh.alpha),
				IgnoreCamera: c.ignoreCamera,
			})
		}
	}

	r.DrawImage(c.img, render.ImageOptions{
		X:            c.cx,
		Y:            c.cy,
		Width:        w,
		Height:       h,
		Opacity:      op,
		RotationDeg:  c.rotationDeg,
		CornerRadius: rad,
		Crop:         c.crop,
		IgnoreCamera: c.ignoreCamera,
	})

	if c.borderWidth > 0 && c.borderColor != nil {
		bp := c.rotatedRectPath(c.cx, c.cy, w, h, rad)
		r.DrawPath(bp, render.PathStyle{
			Stroke:       style.ApplyOpacity(c.borderColor, op),
			StrokeWidth:  c.borderWidth * c.scale,
			StrokeJoin:   render.JoinRound,
			IgnoreCamera: c.ignoreCamera,
		})
	}

	if c.citation != "" {
		c.renderCitation(r, ctx, w, h, op)
	}
}

func (c *ImageCard) renderCitation(r render.Renderer, ctx style.Context, w, h, op float64) {
	face := ctx.Fonts[style.FontSans]
	if face == nil {
		face = ctx.FontFace(style.FontHandDrawn)
	}
	fontPx := 36.0 * c.scale
	textW := float64(len([]rune(c.citation))) * fontPx * 0.30
	if face != nil {
		if mw, ok := render.MeasureText(face, c.citation, fontPx); ok && mw > 0 {
			textW = mw
		}
	}
	padX := 16.0 * c.scale
	pillW := textW + 2*padX
	pillH := 30.0 * c.scale
	px := c.cx + w/2 - pillW/2 - 14*c.scale
	py := c.cy - h/2 + pillH/2 + 12*c.scale

	if c.rotationDeg != 0 {
		rad := c.rotationDeg * math.Pi / 180
		dx, dy := px-c.cx, py-c.cy
		px = c.cx + dx*math.Cos(rad) - dy*math.Sin(rad)
		py = c.cy + dx*math.Sin(rad) + dy*math.Cos(rad)
	}

	bgPath := geometry.RectanglePath(px-pillW/2, py-pillH/2, pillW, pillH, 8*c.scale)
	r.DrawPath(bgPath, render.PathStyle{
		Fill:         style.ApplyOpacity(color.RGBA{0x0F, 0x17, 0x2A, 0xFF}, op*0.88),
		Stroke:       style.ApplyOpacity(color.RGBA{0x64, 0x74, 0x8B, 0xFF}, op*0.7),
		StrokeWidth:  1.2 * c.scale,
		IgnoreCamera: c.ignoreCamera,
	})
	r.DrawText(c.citation, px, py, render.TextStyle{
		Face:         face,
		Size:         fontPx,
		Color:        style.ApplyOpacity(color.RGBA{0xE2, 0xE8, 0xF0, 0xFF}, op),
		Align:        render.AlignCenter,
		Baseline:     render.BaselineMiddle,
		IgnoreCamera: c.ignoreCamera,
	})
}

// KenBurns smoothly zooms and pans ImageCard's source Crop window inside its
// fixed frame (panU, panV in [0,1] target center within the source image).
func KenBurns(card *ImageCard, startZoom, endZoom, panU, panV float64, dur time.Duration) animation.Animation {
	if startZoom < 1 {
		startZoom = 1
	}
	if endZoom < 1 {
		endZoom = 1
	}
	if panU < 0 {
		panU = 0
	} else if panU > 1 {
		panU = 1
	}
	if panV < 0 {
		panV = 0
	} else if panV > 1 {
		panV = 1
	}
	return &kenBurnsAnim{
		card:      card,
		startZoom: startZoom,
		endZoom:   endZoom,
		panU:      panU,
		panV:      panV,
		dur:       dur,
		ease:      easing.InOutQuad,
	}
}

type kenBurnsAnim struct {
	card      *ImageCard
	startZoom float64
	endZoom   float64
	panU      float64
	panV      float64
	baseCrop  image.Rectangle
	captured  bool
	dur       time.Duration
	ease      animation.EasingFunc
}

func (k *kenBurnsAnim) Apply(t float64) {
	if k.card == nil || k.card.img == nil {
		return
	}
	if !k.captured {
		b := k.card.img.Bounds()
		if !k.card.crop.Empty() {
			b = b.Intersect(k.card.crop)
		}
		k.baseCrop = b
		k.captured = true
	}
	if k.baseCrop.Empty() {
		return
	}
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	p := k.ease(t)
	zoom := k.startZoom + (k.endZoom-k.startZoom)*p
	bw, bh := float64(k.baseCrop.Dx()), float64(k.baseCrop.Dy())
	cw := math.Max(2, bw/zoom)
	ch := math.Max(2, bh/zoom)

	// Interpolate focus center from center (0.5, 0.5) toward (panU, panV).
	cu := 0.5 + (k.panU-0.5)*p
	cv := 0.5 + (k.panV-0.5)*p
	cx := float64(k.baseCrop.Min.X) + cu*bw
	cy := float64(k.baseCrop.Min.Y) + cv*bh

	x0 := cx - cw/2
	y0 := cy - ch/2
	if x0 < float64(k.baseCrop.Min.X) {
		x0 = float64(k.baseCrop.Min.X)
	}
	if y0 < float64(k.baseCrop.Min.Y) {
		y0 = float64(k.baseCrop.Min.Y)
	}
	if x0+cw > float64(k.baseCrop.Max.X) {
		x0 = float64(k.baseCrop.Max.X) - cw
	}
	if y0+ch > float64(k.baseCrop.Max.Y) {
		y0 = float64(k.baseCrop.Max.Y) - ch
	}

	k.card.WithCrop(image.Rect(
		int(math.Round(x0)),
		int(math.Round(y0)),
		int(math.Round(x0+cw)),
		int(math.Round(y0+ch)),
	))
}
func (k *kenBurnsAnim) Duration() time.Duration    { return k.dur }
func (k *kenBurnsAnim) Targets() []mobject.Mobject { return []mobject.Mobject{k.card} }
