package render

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"reflect"
	"strings"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/tdewolff/canvas"
)

// CanvasRenderer is the default raster backend, built on
// github.com/tdewolff/canvas. It renders internally at supersample×
// the requested resolution and downsamples with a Catmull-Rom filter.
//
// Camera state (cameraCx, cameraCy, cameraZoom) is applied as a final-
// output affine transform via canvas.Matrix so the rough engine's
// cached wobble passes through unchanged — this is what keeps the
// Phase-2 temporal-stability invariant true under Phase-7 camera
// zoom.
type CanvasRenderer struct {
	opts       Options
	canvas     *canvas.Canvas
	width      int
	height     int
	bg         color.Color
	out        image.Image
	cameraCx   float64
	cameraCy   float64
	cameraZoom float64

	// frameHash accumulates an FNV-1a digest of every visual input of
	// the current frame (see FrameSnapshot.Hash). Reset by BeginFrame,
	// mixed by DrawPath / DrawText.
	frameHash uint64
	// faceIDs assigns each FontFace a stable small id so text hashing
	// doesn't depend on pointer values.
	faceIDs    map[FontFace]uint64
	nextFaceID uint64
	clipStack  []clipEntry
	imgCache   map[imgCacheKey]imgCacheVal
}

type clipEntry struct {
	rect         geometry.Rect
	ignoreCamera bool
}

type imgCacheKey struct {
	img     image.Image
	crop    image.Rectangle
	srcW    int
	srcH    int
	radiusQ int // corner radius in pixels * 10
	opQ     int // opacity * 1000
}

type imgCacheVal struct {
	rgba   *image.RGBA
	digest uint64
}

// NewCanvasRenderer constructs a renderer with the given options.
//
// Default Supersample is 1. The tdewolff/canvas rasterizer already
// anti-aliases at DPMM=1, so the extra 2× pass adds ~50% of per-frame
// CPU for an almost-imperceptible visual gain on hand-drawn or
// pixel-aligned content. Callers that need maximum-quality output
// (e.g. a print-resolution still) can explicitly pass Supersample: 2.
func NewCanvasRenderer(opts Options) *CanvasRenderer {
	if opts.Supersample <= 0 {
		opts.Supersample = 1
	}
	return &CanvasRenderer{opts: opts}
}

// BeginFrame allocates the working canvas. width and height are the final
// output PNG dimensions in pixels; the canvas's internal coordinate
// system is user-space (center-origin, Y-up) with the same numeric scale
// as the output image (so 1 user unit ≈ 1 pixel).
//
// Resets the camera to identity (cx=0, cy=0, zoom=1) so a frame
// without an explicit SetCamera call renders unaltered.
func (r *CanvasRenderer) BeginFrame(width, height int, bg color.Color) {
	r.width = width
	r.height = height
	r.bg = bg
	r.canvas = canvas.New(float64(width), float64(height))
	r.out = nil // invalidate cached frame
	r.cameraCx = 0
	r.cameraCy = 0
	r.cameraZoom = 1
	r.clipStack = r.clipStack[:0]
	// Seed the frame hash with everything that affects pixels but
	// isn't a draw call.
	r.frameHash = fnvOffset
	r.hmix(uint64(width))
	r.hmix(uint64(height))
	r.hcolor(bg)
	r.hmix(uint64(r.opts.Supersample))
	r.hf(r.opts.Vignette)
	r.hf(r.opts.FilmGrain)
}

// FNV-1a constants for the frame hash.
const (
	fnvOffset = 0xcbf29ce484222325
	fnvPrime  = 0x100000001b3
)

func (r *CanvasRenderer) hmix(v uint64) {
	r.frameHash ^= v
	r.frameHash *= fnvPrime
}

func (r *CanvasRenderer) hf(f float64) { r.hmix(math.Float64bits(f)) }

func (r *CanvasRenderer) hcolor(c color.Color) {
	if c == nil {
		r.hmix(0x6e696c) // "nil"
		return
	}
	rgba := toRGBA(c)
	r.hmix(uint64(rgba.R)<<24 | uint64(rgba.G)<<16 | uint64(rgba.B)<<8 | uint64(rgba.A))
}

func (r *CanvasRenderer) hstr(s string) {
	for i := 0; i < len(s); i++ {
		r.hmix(uint64(s[i]))
	}
	r.hmix(uint64(len(s)))
}

func (r *CanvasRenderer) hbool(b bool) {
	if b {
		r.hmix(1)
	} else {
		r.hmix(2)
	}
}

// hcamera mixes the camera state consulted by worldTransform. Mixed
// per draw call (not in SetCamera) because what matters is the camera
// in effect when each layer is recorded.
func (r *CanvasRenderer) hcamera(ignoreCamera bool) {
	r.hbool(ignoreCamera)
	if !ignoreCamera {
		r.hf(r.cameraCx)
		r.hf(r.cameraCy)
		r.hf(r.cameraZoom)
	}
}

// SetCamera positions the viewport. See Renderer.SetCamera for
// semantics. Called by the scene player every frame; safe to call any
// number of times before drawing.
func (r *CanvasRenderer) SetCamera(cx, cy, zoom float64) {
	r.cameraCx = cx
	r.cameraCy = cy
	if zoom <= 0 {
		zoom = 1
	}
	r.cameraZoom = zoom
}

// worldTransform returns the canvas-space affine transform that maps
// user-space coordinates (center-origin, Y-up) onto the output frame
// with the current camera applied. The transform is built as:
//
//	canvas.Identity
//	  .Translate(width/2, height/2)   // center-origin → bottom-left
//	  .Scale(zoom, zoom)               // camera zoom
//	  .Translate(-cameraCx, -cameraCy) // camera pan
//
// Because tdewolff/canvas applies the matrix to BOTH path geometry
// AND stroke widths, zooming in 2× thickens strokes 2×, which keeps
// the camera feeling "cinematic" rather than "vector-zoom-in-Figma."
func (r *CanvasRenderer) worldTransform() canvas.Matrix {
	tf := canvas.Identity.Translate(float64(r.width)/2, float64(r.height)/2)
	if r.cameraZoom != 1 {
		tf = tf.Scale(r.cameraZoom, r.cameraZoom)
	}
	if r.cameraCx != 0 || r.cameraCy != 0 {
		tf = tf.Translate(-r.cameraCx, -r.cameraCy)
	}
	return tf
}

// buildPath converts a geometry.Path to a canvas.Path in user-space
// coordinates. The center-origin → canvas-space mapping is applied at
// RenderPath time via worldTransform, so the same path can be rendered
// with different camera transforms without rebuilding.
func (r *CanvasRenderer) buildPath(p *geometry.Path) *canvas.Path {
	cp := &canvas.Path{}
	for _, c := range p.Cmds {
		switch c.Kind {
		case geometry.CmdMove:
			cp.MoveTo(c.P0.X, c.P0.Y)
		case geometry.CmdLine:
			cp.LineTo(c.P0.X, c.P0.Y)
		case geometry.CmdCurve:
			cp.CubeTo(c.P0.X, c.P0.Y, c.P1.X, c.P1.Y, c.P2.X, c.P2.Y)
		case geometry.CmdClose:
			cp.Close()
		}
	}
	return cp
}

func toRGBA(c color.Color) color.RGBA {
	if c == nil {
		return color.RGBA{}
	}
	r, g, b, a := c.RGBA()
	return color.RGBA{
		R: uint8(r >> 8),
		G: uint8(g >> 8),
		B: uint8(b >> 8),
		A: uint8(a >> 8),
	}
}

func toCapper(c StrokeCap) canvas.Capper {
	switch c {
	case CapRound:
		return canvas.RoundCap
	case CapSquare:
		return canvas.SquareCap
	default:
		return canvas.ButtCap
	}
}

func toJoiner(j StrokeJoin) canvas.Joiner {
	switch j {
	case JoinRound:
		return canvas.RoundJoin
	case JoinBevel:
		return canvas.BevelJoin
	default:
		return canvas.MiterJoin
	}
}

// DrawPath strokes and/or fills p.
func (r *CanvasRenderer) DrawPath(p *geometry.Path, style PathStyle) {
	if len(p.Cmds) == 0 {
		return
	}
	r.hashPathCall(p, style)
	cp := r.buildPath(p)
	cs := canvas.Style{
		StrokeCapper: toCapper(style.StrokeCap),
		StrokeJoiner: toJoiner(style.StrokeJoin),
	}
	if style.Fill != nil {
		if rgba := toRGBA(style.Fill); rgba.A > 0 {
			cs.Fill = canvas.Paint{Color: rgba}
		}
	}
	if style.Stroke != nil && style.StrokeWidth > 0 {
		if rgba := toRGBA(style.Stroke); rgba.A > 0 {
			cs.Stroke = canvas.Paint{Color: rgba}
			cs.StrokeWidth = style.StrokeWidth
		}
	}
	if len(style.DashArray) > 0 {
		cs.Dashes = append([]float64(nil), style.DashArray...)
		cs.DashOffset = style.DashOffset
	}
	tf := r.worldTransform()
	if style.IgnoreCamera {
		tf = r.frameTransform()
	}

	// Build optional fill gradient in canvas space (matches tf).
	hasGradFill := false
	if style.FillGradient != nil && len(style.FillGradient.Stops) >= 2 {
		grad := make(canvas.Grad, 0, len(style.FillGradient.Stops))
		for _, st := range style.FillGradient.Stops {
			grad.Add(st.Offset, toRGBA(st.Color))
		}
		p0 := tf.Dot(canvas.Point{X: style.FillGradient.Start.X, Y: style.FillGradient.Start.Y})
		p1 := tf.Dot(canvas.Point{X: style.FillGradient.End.X, Y: style.FillGradient.End.Y})
		if style.FillGradient.Radial {
			zoom := r.cameraZoom
			if style.IgnoreCamera || zoom <= 0 {
				zoom = 1
			}
			cs.Fill = canvas.Paint{Gradient: grad.ToRadial(p0, style.FillGradient.StartRadius*zoom, p1, style.FillGradient.EndRadius*zoom)}
		} else {
			cs.Fill = canvas.Paint{Gradient: grad.ToLinear(p0, p1)}
		}
		hasGradFill = true
	}

	clipPath := r.activeClipPath(style.IgnoreCamera)

	// Optional soft outer glow halo behind the stroke/fill.
	if style.GlowColor != nil && style.GlowRadius > 0 {
		baseW := style.StrokeWidth
		if baseW <= 0 {
			baseW = 2
		}
		tol := canvas.PixelTolerance / float64(r.opts.Supersample)
		glowRGBA := toRGBA(style.GlowColor)
		for _, ring := range []struct{ mult, alpha float64 }{
			{1.0, 0.12},
			{0.62, 0.20},
			{0.32, 0.30},
		} {
			gw := baseW + style.GlowRadius*2*ring.mult
			halo := cp.Stroke(gw, toCapper(style.StrokeCap), toJoiner(style.StrokeJoin), tol)
			if clipPath != nil {
				halo = halo.And(clipPath)
			}
			if !halo.Empty() {
				gc := color.RGBA{
					R: uint8(float64(glowRGBA.R) * ring.alpha),
					G: uint8(float64(glowRGBA.G) * ring.alpha),
					B: uint8(float64(glowRGBA.B) * ring.alpha),
					A: uint8(float64(glowRGBA.A) * ring.alpha),
				}
				r.canvas.RenderPath(halo, canvas.Style{Fill: canvas.Paint{Color: gc}, FillRule: canvas.NonZero}, tf)
			}
		}
	}

	if cs.HasStroke() {
		// Convert the stroke to its fill outline NOW, exactly as the
		// rasterizer would at raster time (same dash scaling, same
		// stroke tolerance), and record fill-only layers.
		//
		// This is a thread-safety requirement, not an optimization:
		// canvas.Path.Stroke settles the outline via bentleyOttmann,
		// which uses package-level pools/state in tdewolff/canvas and
		// is NOT safe to run concurrently. Doing it here keeps it on
		// the (sequential) recording goroutine, so FrameSnapshot
		// rasterization — pure fill scanning with per-rasterizer
		// state — can fan out across workers.
		outline := cp
		if len(cs.Dashes) > 0 {
			dashOffset, dashes := canvas.ScaleDash(cs.StrokeWidth, cs.DashOffset, cs.Dashes)
			outline = outline.Dash(dashOffset, dashes...)
		}
		// Matches the rasterizer's tolerance: PixelTolerance / DPMM,
		// where the raster DPMM equals the supersample factor.
		tolerance := canvas.PixelTolerance / float64(r.opts.Supersample)
		outline = outline.Stroke(cs.StrokeWidth, cs.StrokeCapper, cs.StrokeJoiner, tolerance)
		if clipPath != nil {
			outline = outline.And(clipPath)
		}
		if cs.HasFill() || hasGradFill {
			fillCP := cp
			if clipPath != nil {
				fillCP = fillCP.And(clipPath)
			}
			// Fill first, stroke on top — same order the rasterizer
			// uses within a single stroked+filled layer.
			if !fillCP.Empty() {
				r.canvas.RenderPath(fillCP, canvas.Style{Fill: cs.Fill, FillRule: canvas.NonZero}, tf)
			}
		}
		if !outline.Empty() {
			r.canvas.RenderPath(outline, canvas.Style{Fill: cs.Stroke, FillRule: canvas.NonZero}, tf)
		}
		return
	}
	if clipPath != nil {
		cp = cp.And(clipPath)
		if cp.Empty() {
			return
		}
	}
	r.canvas.RenderPath(cp, cs, tf)
}

// frameTransform is the camera-bypass transform: user-space →
// canvas-space with no camera applied. Just the center-origin → bottom-
// left translation. Used for IgnoreCamera paths/text (Captions).
func (r *CanvasRenderer) frameTransform() canvas.Matrix {
	return canvas.Identity.Translate(float64(r.width)/2, float64(r.height)/2)
}

// hashPathCall mixes every visual input of a DrawPath call into the
// frame hash.
func (r *CanvasRenderer) hashPathCall(p *geometry.Path, style PathStyle) {
	r.hmix(0x70617468) // "path" tag
	r.hcamera(style.IgnoreCamera)
	for _, c := range p.Cmds {
		r.hmix(uint64(c.Kind))
		r.hf(c.P0.X)
		r.hf(c.P0.Y)
		r.hf(c.P1.X)
		r.hf(c.P1.Y)
		r.hf(c.P2.X)
		r.hf(c.P2.Y)
	}
	r.hcolor(style.Stroke)
	r.hf(style.StrokeWidth)
	r.hmix(uint64(style.StrokeCap))
	r.hmix(uint64(style.StrokeJoin))
	r.hcolor(style.Fill)
	for _, d := range style.DashArray {
		r.hf(d)
	}
	r.hmix(uint64(len(style.DashArray)))
	r.hf(style.DashOffset)
	if style.GlowColor != nil && style.GlowRadius > 0 {
		r.hcolor(style.GlowColor)
		r.hf(style.GlowRadius)
	}
	if style.FillGradient != nil {
		r.hbool(style.FillGradient.Radial)
		r.hf(style.FillGradient.Start.X)
		r.hf(style.FillGradient.Start.Y)
		r.hf(style.FillGradient.End.X)
		r.hf(style.FillGradient.End.Y)
		r.hf(style.FillGradient.StartRadius)
		r.hf(style.FillGradient.EndRadius)
		for _, st := range style.FillGradient.Stops {
			r.hf(st.Offset)
			r.hcolor(st.Color)
		}
	}
	r.hclip(style.IgnoreCamera)
}

func (r *CanvasRenderer) hclip(ignoreCamera bool) {
	if cr, ok := r.activeClipRect(ignoreCamera); ok {
		r.hmix(0x636c6970)
		r.hf(cr.Min.X)
		r.hf(cr.Min.Y)
		r.hf(cr.Max.X)
		r.hf(cr.Max.Y)
	}
}

// hashTextCall mixes every visual input of a DrawText call into the
// frame hash.
func (r *CanvasRenderer) hashTextCall(s string, x, y float64, style TextStyle, face FontFace) {
	r.hmix(0x74657874) // "text" tag
	r.hcamera(style.IgnoreCamera)
	if r.faceIDs == nil {
		r.faceIDs = map[FontFace]uint64{}
	}
	id, ok := r.faceIDs[face]
	if !ok {
		r.nextFaceID++
		id = r.nextFaceID
		r.faceIDs[face] = id
	}
	r.hmix(id)
	r.hstr(s)
	r.hf(x)
	r.hf(y)
	r.hf(style.Size)
	r.hcolor(style.Color)
	r.hbool(style.Bold)
	r.hf(style.LetterSpacing)
	if style.ShadowColor != nil {
		r.hcolor(style.ShadowColor)
		r.hf(style.ShadowOffsetX)
		r.hf(style.ShadowOffsetY)
	}
	r.hmix(uint64(style.Align))
	r.hmix(uint64(style.Baseline))
	r.hclip(style.IgnoreCamera)
}

// PushClip restricts subsequent drawing in the matching coordinate space
// (world or IgnoreCamera) to rect until PopClip is called.
func (r *CanvasRenderer) PushClip(rect geometry.Rect, ignoreCamera bool) {
	r.clipStack = append(r.clipStack, clipEntry{rect: rect, ignoreCamera: ignoreCamera})
}

// PopClip removes the most recently pushed clip rectangle.
func (r *CanvasRenderer) PopClip() {
	if len(r.clipStack) > 0 {
		r.clipStack = r.clipStack[:len(r.clipStack)-1]
	}
}

func (r *CanvasRenderer) activeClipRect(ignoreCamera bool) (geometry.Rect, bool) {
	var cur geometry.Rect
	active := false
	for _, entry := range r.clipStack {
		if entry.ignoreCamera != ignoreCamera {
			continue
		}
		if !active {
			cur = entry.rect
			active = true
		} else {
			cur = cur.Intersect(entry.rect)
		}
	}
	return cur, active
}

func (r *CanvasRenderer) activeClipPath(ignoreCamera bool) *canvas.Path {
	cr, ok := r.activeClipRect(ignoreCamera)
	if !ok {
		return nil
	}
	if cr.Empty() {
		return &canvas.Path{}
	}
	return canvas.Rectangle(cr.Width(), cr.Height()).Transform(canvas.Identity.Translate(cr.Min.X, cr.Min.Y))
}

type clipCanvasAdapter struct {
	dst  *canvas.Canvas
	clip *canvas.Path
}

func (c *clipCanvasAdapter) Size() (float64, float64) { return c.dst.Size() }
func (c *clipCanvasAdapter) RenderPath(p *canvas.Path, st canvas.Style, m canvas.Matrix) {
	tp := p.Transform(m).And(c.clip)
	if !tp.Empty() {
		c.dst.RenderPath(tp, st, canvas.Identity)
	}
}
func (c *clipCanvasAdapter) RenderText(t *canvas.Text, m canvas.Matrix)   {}
func (c *clipCanvasAdapter) RenderImage(img image.Image, m canvas.Matrix) {}

// DrawImage draws a raster image onto the canvas in user-space coordinates.
// Always copies pixels into a fresh *image.RGBA so tdewolff's rasterizer
// (which converts color spaces in-place on *image.RGBA) never mutates the
// caller's source image across frames or parallel workers.
func (r *CanvasRenderer) DrawImage(img image.Image, opts ImageOptions) {
	if img == nil || opts.Width <= 0 {
		return
	}
	srcBounds := img.Bounds()
	if srcBounds.Empty() {
		return
	}
	srcRect := srcBounds
	if !opts.Crop.Empty() {
		srcRect = srcBounds.Intersect(opts.Crop)
		if srcRect.Empty() {
			return
		}
	}
	srcW, srcH := srcRect.Dx(), srcRect.Dy()
	h := opts.Height
	if h <= 0 {
		h = opts.Width * float64(srcH) / float64(srcW)
	}
	if h <= 0 {
		return
	}
	op := opts.Opacity
	if op <= 0 {
		op = 1
	} else if op > 1 {
		op = 1
	}

	clipRect, hasClip := r.activeClipRect(opts.IgnoreCamera)
	if hasClip && clipRect.Empty() {
		return
	}

	var dst *image.RGBA
	var digest uint64 = fnvOffset
	rx := opts.CornerRadius * float64(srcW) / opts.Width
	ry := opts.CornerRadius * float64(srcH) / h
	rad := math.Min(rx, ry)

	canCache := !hasClip && reflect.TypeOf(img).Comparable()
	var cKey imgCacheKey
	if canCache {
		cKey = imgCacheKey{
			img:     img,
			crop:    srcRect,
			srcW:    srcW,
			srcH:    srcH,
			radiusQ: int(math.Round(rad * 10)),
			opQ:     int(math.Round(op * 1000)),
		}
		if cached, ok := r.imgCache[cKey]; ok {
			dst = image.NewRGBA(image.Rect(0, 0, srcW, srcH))
			copy(dst.Pix, cached.rgba.Pix)
			digest = cached.digest
		}
	}

	if dst == nil {
		dst = image.NewRGBA(image.Rect(0, 0, srcW, srcH))
		srcRGBA, isRGBA := img.(*image.RGBA)

		var rotRad, cosR, sinR float64
		hasRot := opts.RotationDeg != 0
		if hasRot {
			rotRad = opts.RotationDeg * math.Pi / 180
			cosR = math.Cos(rotRad)
			sinR = math.Sin(rotRad)
		}

		for y := 0; y < srcH; y++ {
			sy := srcRect.Min.Y + y
			// Pixel row 0 in image.RGBA corresponds to top edge (+h/2 in user space),
			// row srcH-1 corresponds to bottom edge (-h/2 in user space).
			localY := h/2 - (float64(y)+0.5)*h/float64(srcH)
			for x := 0; x < srcW; x++ {
				sx := srcRect.Min.X + x

				alphaMask := op
				if hasClip {
					ux, uy := localXFromIndex(x, srcW, opts.Width), localY
					if hasRot {
						rxu := ux*cosR - uy*sinR
						ryu := ux*sinR + uy*cosR
						ux, uy = rxu, ryu
					}
					ux += opts.X
					uy += opts.Y
					if ux < clipRect.Min.X || ux > clipRect.Max.X || uy < clipRect.Min.Y || uy > clipRect.Max.Y {
						continue
					}
				}

				if rad > 0 {
					a := cornerMaskAlpha(float64(x)+0.5, float64(y)+0.5, float64(srcW), float64(srcH), rad)
					if a <= 0 {
						continue
					}
					alphaMask *= a
				}

				var pr, pg, pb, pa uint8
				if isRGBA {
					off := srcRGBA.PixOffset(sx, sy)
					pr = srcRGBA.Pix[off+0]
					pg = srcRGBA.Pix[off+1]
					pb = srcRGBA.Pix[off+2]
					pa = srcRGBA.Pix[off+3]
				} else {
					cr, cg, cb, ca := img.At(sx, sy).RGBA()
					pr = uint8(cr >> 8)
					pg = uint8(cg >> 8)
					pb = uint8(cb >> 8)
					pa = uint8(ca >> 8)
				}
				if alphaMask < 0.999 {
					pr = uint8(float64(pr) * alphaMask)
					pg = uint8(float64(pg) * alphaMask)
					pb = uint8(float64(pb) * alphaMask)
					pa = uint8(float64(pa) * alphaMask)
				}
				dOff := dst.PixOffset(x, y)
				dst.Pix[dOff+0] = pr
				dst.Pix[dOff+1] = pg
				dst.Pix[dOff+2] = pb
				dst.Pix[dOff+3] = pa
				if (x&7) == 0 && (y&7) == 0 {
					digest ^= uint64(pr)<<24 | uint64(pg)<<16 | uint64(pb)<<8 | uint64(pa)
					digest *= fnvPrime
				}
			}
		}

		if canCache {
			if r.imgCache == nil {
				r.imgCache = make(map[imgCacheKey]imgCacheVal, 8)
			}
			if len(r.imgCache) >= 32 {
				clear(r.imgCache)
			}
			buf := image.NewRGBA(dst.Bounds())
			copy(buf.Pix, dst.Pix)
			r.imgCache[cKey] = imgCacheVal{rgba: buf, digest: digest}
		}
	}

	// Hash all image draw inputs into frameHash for Snapshot memoization.
	r.hmix(0x696d6721)
	r.hcamera(opts.IgnoreCamera)
	r.hf(opts.X)
	r.hf(opts.Y)
	r.hf(opts.Width)
	r.hf(h)
	r.hf(op)
	r.hf(opts.RotationDeg)
	r.hf(opts.CornerRadius)
	r.hmix(uint64(srcRect.Min.X))
	r.hmix(uint64(srcRect.Min.Y))
	r.hmix(uint64(srcRect.Max.X))
	r.hmix(uint64(srcRect.Max.Y))
	r.hmix(digest)
	r.hclip(opts.IgnoreCamera)

	tf := r.worldTransform()
	if opts.IgnoreCamera {
		tf = r.frameTransform()
	}
	m := tf.
		Translate(opts.X, opts.Y).
		Rotate(opts.RotationDeg).
		Translate(-opts.Width/2, -h/2).
		Scale(opts.Width/float64(srcW), h/float64(srcH))
	r.canvas.RenderImage(dst, m)
}

func localXFromIndex(x, srcW int, width float64) float64 {
	return -width/2 + (float64(x)+0.5)*width/float64(srcW)
}

func cornerMaskAlpha(px, py, w, h, rad float64) float64 {
	if rad <= 0 {
		return 1
	}
	// Limit radius to half the shorter edge.
	maxR := math.Min(w, h) / 2
	if rad > maxR {
		rad = maxR
	}
	var cx, cy float64
	inCorner := false
	switch {
	case px < rad && py < rad:
		cx, cy, inCorner = rad, rad, true
	case px > w-rad && py < rad:
		cx, cy, inCorner = w-rad, rad, true
	case px < rad && py > h-rad:
		cx, cy, inCorner = rad, h-rad, true
	case px > w-rad && py > h-rad:
		cx, cy, inCorner = w-rad, h-rad, true
	}
	if !inCorner {
		return 1
	}
	dist := math.Hypot(px-cx, py-cy)
	if dist <= rad-0.75 {
		return 1
	}
	if dist >= rad+0.75 {
		return 0
	}
	return (rad + 0.75 - dist) / 1.5
}

// DrawText draws a single line of text, supporting optional LetterSpacing and
// drop shadow behind the glyphs.
func (r *CanvasRenderer) DrawText(s string, x, y float64, style TextStyle) {
	face := style.Face
	if face == nil {
		face = r.opts.DefaultFont
	}
	if face == nil {
		return
	}
	cf, ok := face.(*canvasFontFace)
	if !ok {
		return
	}
	s = cf.clean(s)
	r.hashTextCall(s, x, y, style, face)
	// Default-fallback only when no Color was provided at all. An
	// explicit RGBA with alpha 0 means "invisible" (e.g. text in the
	// middle of a FadeOut) and must be respected — collapsing it to
	// solid black breaks the entire fade-out path for text.
	col := toRGBA(style.Color)
	if style.Color == nil {
		col = color.RGBA{0, 0, 0, 0xFF}
	}

	if style.ShadowColor != nil && (style.ShadowOffsetX != 0 || style.ShadowOffsetY != 0) && col.A > 0 {
		shCol := toRGBA(style.ShadowColor)
		// Scale shadow opacity proportionally with main text alpha during fades.
		if col.A < 255 {
			f := float64(col.A) / 255.0
			shCol.R = uint8(float64(shCol.R) * f)
			shCol.G = uint8(float64(shCol.G) * f)
			shCol.B = uint8(float64(shCol.B) * f)
			shCol.A = uint8(float64(shCol.A) * f)
		}
		r.drawTextRun(s, x+style.ShadowOffsetX, y+style.ShadowOffsetY, shCol, style, cf)
	}
	r.drawTextRun(s, x, y, col, style, cf)
}

func (r *CanvasRenderer) drawTextRun(s string, x, y float64, col color.RGBA, style TextStyle, cf *canvasFontFace) {
	weight := canvas.FontRegular
	if style.Bold && cf.hasBold {
		weight = canvas.FontBold
	}
	canvasFace := cf.family.Face(style.Size, col, weight, canvas.FontNormal)
	metrics := canvasFace.Metrics()
	yShift := 0.0
	switch style.Baseline {
	case BaselineTop:
		yShift = -metrics.CapHeight
	case BaselineMiddle:
		yShift = -metrics.CapHeight / 2
	case BaselineBottom:
		yShift = metrics.Descent
	}

	tf := r.worldTransform()
	if style.IgnoreCamera {
		tf = r.frameTransform()
	}
	dpmm := canvas.DPMM(float64(r.opts.Supersample))
	clipPath := r.activeClipPath(style.IgnoreCamera)
	var clipCanvas *canvas.Path
	if clipPath != nil {
		clipCanvas = clipPath.Transform(tf)
	}

	if style.LetterSpacing != 0 {
		runes := []rune(s)
		if len(runes) == 0 {
			return
		}
		totalW := 0.0
		widths := make([]float64, len(runes))
		for i, rn := range runes {
			widths[i] = canvasFace.TextWidth(string(rn))
			totalW += widths[i]
		}
		if len(runes) > 1 {
			totalW += float64(len(runes)-1) * style.LetterSpacing
		}
		curX := x
		switch style.Align {
		case AlignCenter:
			curX = x - totalW/2
		case AlignRight:
			curX = x - totalW
		}
		for i, rn := range runes {
			ch := canvas.NewTextLine(canvasFace, string(rn), canvas.Left)
			mat := tf.Translate(curX, y+yShift)
			if clipCanvas != nil {
				ch.RenderAsPath(&clipCanvasAdapter{dst: r.canvas, clip: clipCanvas}, mat, dpmm)
			} else {
				ch.RenderAsPath(r.canvas, mat, dpmm)
			}
			curX += widths[i] + style.LetterSpacing
		}
		return
	}

	var halign canvas.TextAlign
	switch style.Align {
	case AlignCenter:
		halign = canvas.Center
	case AlignRight:
		halign = canvas.Right
	default:
		halign = canvas.Left
	}
	textObj := canvas.NewTextLine(canvasFace, s, halign)
	if clipCanvas != nil {
		textObj.RenderAsPath(&clipCanvasAdapter{dst: r.canvas, clip: clipCanvas}, tf.Translate(x, y+yShift), dpmm)
		return
	}
	textObj.RenderAsPath(r.canvas, tf.Translate(x, y+yShift), dpmm)
}

// Image returns the latest rendered frame, rasterizing on demand.
// There is no explicit EndFrame in the renderer interface; call sites
// use Image (or EncodePNG, which wraps it) to retrieve the result.
func (r *CanvasRenderer) Image() image.Image {
	if r.out != nil {
		return r.out
	}
	snap := r.Snapshot()
	if snap == nil {
		return nil
	}
	r.out = snap.Rasterize()
	return r.out
}

// Snapshot detaches the current frame as an immutable FrameSnapshot
// (see Snapshotter). Returns nil if BeginFrame hasn't been called.
func (r *CanvasRenderer) Snapshot() *FrameSnapshot {
	if r.canvas == nil {
		return nil
	}
	return &FrameSnapshot{
		canvas:      r.canvas,
		width:       r.width,
		height:      r.height,
		bg:          r.bg,
		supersample: r.opts.Supersample,
		vignette:    r.opts.Vignette,
		filmGrain:   r.opts.FilmGrain,
		hash:        r.frameHash,
	}
}

// EncodePNG writes the latest frame to w as PNG.
func (r *CanvasRenderer) EncodePNG(w io.Writer) error {
	img := r.Image()
	if img == nil {
		return fmt.Errorf("render: no frame to encode (call BeginFrame first)")
	}
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	return enc.Encode(w, img)
}

// canvasFontFace is the concrete FontFace implementation backed by a
// canvas.FontFamily.
type canvasFontFace struct {
	family  *canvas.FontFamily
	hasBold bool
	subst   *strings.Replacer // stand-ins for glyphs the engine cannot draw
}

func (canvasFontFace) face() {}

func (cf *canvasFontFace) clean(s string) string {
	if cf.subst == nil {
		return s
	}
	return cf.subst.Replace(s)
}

// TextWidth measures the rendered width of s at the given size in
// user-space units. Exposed through render.MeasureText.
func (cf *canvasFontFace) TextWidth(s string, size float64) float64 {
	return cf.TextWidthBold(s, size, false)
}

// TextWidthBold measures the rendered width of s at the given size and weight.
func (cf *canvasFontFace) TextWidthBold(s string, size float64, bold bool) float64 {
	weight := canvas.FontRegular
	if bold && cf.hasBold {
		weight = canvas.FontBold
	}
	face := cf.family.Face(size, color.RGBA{A: 0xFF}, weight, canvas.FontNormal)
	return face.TextWidth(cf.clean(s))
}

// MetricsBold returns actual rendered TextMetrics in user-space units.
func (cf *canvasFontFace) MetricsBold(size float64, bold bool) TextMetrics {
	weight := canvas.FontRegular
	if bold && cf.hasBold {
		weight = canvas.FontBold
	}
	face := cf.family.Face(size, color.RGBA{A: 0xFF}, weight, canvas.FontNormal)
	m := face.Metrics()
	return TextMetrics{
		CapHeight:  m.CapHeight,
		Ascent:     m.Ascent,
		Descent:    m.Descent,
		LineHeight: m.LineHeight,
	}
}

// MeasureText returns the width of s rendered with face at the given
// size (user-space units). ok is false when the face doesn't support
// measurement (faces loaded via LoadFont always do).
func MeasureText(face FontFace, s string, size float64) (width float64, ok bool) {
	return MeasureTextBold(face, s, size, false)
}

// MeasureTextBold returns the width of s rendered with face at the given
// size and optional bold weight.
func MeasureTextBold(face FontFace, s string, size float64, bold bool) (width float64, ok bool) {
	if mb, isMB := face.(interface {
		TextWidthBold(string, float64, bool) float64
	}); isMB {
		return mb.TextWidthBold(s, size, bold), true
	}
	m, isM := face.(interface{ TextWidth(string, float64) float64 })
	if !isM {
		return 0, false
	}
	return m.TextWidth(s, size), true
}

// MeasureTextTracked returns the rendered width of s including LetterSpacing.
func MeasureTextTracked(face FontFace, s string, size float64, bold bool, letterSpacing float64) (float64, bool) {
	if letterSpacing == 0 || len([]rune(s)) <= 1 {
		return MeasureTextBold(face, s, size, bold)
	}
	cf, ok := face.(*canvasFontFace)
	if !ok {
		w, ok2 := MeasureTextBold(face, s, size, bold)
		if !ok2 {
			return 0, false
		}
		return w + float64(len([]rune(s))-1)*letterSpacing, true
	}
	weight := canvas.FontRegular
	if bold && cf.hasBold {
		weight = canvas.FontBold
	}
	cFace := cf.family.Face(size, color.RGBA{A: 0xFF}, weight, canvas.FontNormal)
	runes := []rune(s)
	w := 0.0
	for _, rn := range runes {
		w += cFace.TextWidth(string(rn))
	}
	w += float64(len(runes)-1) * letterSpacing
	return w, true
}

// MeasureTextMetrics returns real CapHeight, Ascent, Descent, and LineHeight
// for face at size and bold weight in user-space units.
func MeasureTextMetrics(face FontFace, size float64, bold bool) (TextMetrics, bool) {
	if fm, ok := face.(interface {
		MetricsBold(float64, bool) TextMetrics
	}); ok {
		return fm.MetricsBold(size, bold), true
	}
	return TextMetrics{}, false
}

// LoadFont loads a TTF/OTF font from raw bytes and returns a FontFace
// usable with DrawText.
func LoadFont(name string, ttf []byte) (FontFace, error) {
	return LoadFontWithBold(name, ttf, nil)
}

// LoadFontWithBold loads regular and optional bold TTF/OTF font bytes
// into a single FontFace.
func LoadFontWithBold(name string, regularTTF, boldTTF []byte) (FontFace, error) {
	fam := canvas.NewFontFamily(name)
	if err := fam.LoadFont(regularTTF, 0, canvas.FontRegular); err != nil {
		return nil, fmt.Errorf("render: load font %q: %w", name, err)
	}
	hasBold := false
	if len(boldTTF) > 0 {
		if err := fam.LoadFont(boldTTF, 0, canvas.FontBold); err != nil {
			return nil, fmt.Errorf("render: load bold font %q: %w", name, err)
		}
		hasBold = true
	}
	return &canvasFontFace{family: fam, hasBold: hasBold}, nil
}

// Sanity check: ensure CanvasRenderer satisfies Renderer + Snapshotter.
var (
	_ Renderer    = (*CanvasRenderer)(nil)
	_ Snapshotter = (*CanvasRenderer)(nil)
)
