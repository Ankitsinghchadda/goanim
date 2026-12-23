package render

import (
	"image"
	"image/color"
	"io"

	"github.com/ankitsinghchadda/goanim/core/geometry"
)

// GradientStop defines a color stop along a Gradient at Offset in [0, 1].
type GradientStop struct {
	Offset float64
	Color  color.Color
}

// Gradient defines a linear or radial color fill in user-space coordinates.
type Gradient struct {
	Radial      bool
	Start, End  geometry.Point // user-space endpoints (or centers when Radial)
	StartRadius float64        // radial inner radius
	EndRadius   float64        // radial outer radius
	Stops       []GradientStop
}

// TextMetrics holds real font vertical metrics in user-space units at a given size.
type TextMetrics struct {
	CapHeight  float64
	Ascent     float64
	Descent    float64
	LineHeight float64
}

// PathStyle describes how to stroke and/or fill a path.
//
// A zero-alpha Stroke disables stroking; a zero-alpha Fill disables
// filling. StrokeWidth is in user-space units (post-camera transform).
// StrokeCap and StrokeJoin control corner and endpoint geometry.
// DashArray, when non-empty, draws a dashed/dotted stroke: pairs of
// (dash, gap, dash, gap, ...) in multiples of StrokeWidth.
//
// IgnoreCamera marks this path as frame-fixed: the renderer bypasses
// the camera transform and renders the path's user-space coordinates
// directly to the output frame (center-origin still applies). Used by
// the direction layer's Caption — UI chrome that should NOT move when
// the camera pans or scale when it zooms.
type PathStyle struct {
	Stroke       color.Color
	StrokeWidth  float64
	StrokeCap    StrokeCap
	StrokeJoin   StrokeJoin
	Fill         color.Color
	FillGradient *Gradient // optional linear/radial gradient fill (overrides Fill when len(Stops)>=2)
	GlowColor    color.Color
	GlowRadius   float64 // soft outer glow radius in user-space units
	DashArray    []float64
	DashOffset   float64
	IgnoreCamera bool
}

// StrokeCap names the cap style used at the ends of open subpaths.
type StrokeCap uint8

const (
	CapButt StrokeCap = iota
	CapRound
	CapSquare
)

// StrokeJoin names the join style at path corners.
type StrokeJoin uint8

const (
	JoinMiter StrokeJoin = iota
	JoinRound
	JoinBevel
)

// TextStyle describes how to render a run of text.
//
// IgnoreCamera marks this text as frame-fixed (see PathStyle docs).
// Captions use this so their position and size stay constant when
// the camera moves or zooms.
type TextStyle struct {
	Face          FontFace // if nil, the renderer's default face is used
	Size          float64  // user-space units
	Color         color.Color
	Bold          bool    // use bold font weight when loaded on Face
	LetterSpacing float64 // extra space between runes in user-space units
	ShadowColor   color.Color
	ShadowOffsetX float64
	ShadowOffsetY float64
	Align         TextAlign
	Baseline      TextBaseline
	IgnoreCamera  bool
}

// ImageOptions configures DrawImage placement, opacity, corner radius,
// rotation, cropping, and camera participation.
type ImageOptions struct {
	X, Y         float64         // center in user-space coordinates
	Width        float64         // target width in user-space units (required > 0)
	Height       float64         // target height in user-space units; <= 0 preserves aspect ratio
	Opacity      float64         // (0, 1]; <= 0 is treated as 1.0 (callers skip DrawImage when hidden)
	RotationDeg  float64         // counter-clockwise degrees around (X, Y)
	CornerRadius float64         // rounded corner radius in user-space units
	Crop         image.Rectangle // source pixel crop rect; empty uses full image bounds
	IgnoreCamera bool            // true = frame-fixed HUD space
}

// TextAlign controls horizontal alignment relative to the anchor point.
type TextAlign uint8

const (
	AlignLeft TextAlign = iota
	AlignCenter
	AlignRight
)

// TextBaseline controls vertical alignment relative to the anchor point.
type TextBaseline uint8

const (
	BaselineAlphabetic TextBaseline = iota
	BaselineTop
	BaselineMiddle
	BaselineBottom
)

// FontFace is an opaque handle to a loaded font face. Renderers consume
// it; callers obtain one from LoadFont.
type FontFace interface {
	face() // marker
}

// Renderer is the abstract drawing surface. The pipeline is:
//
//	BeginFrame(w, h, bg)
//	  [optional] SetCamera(cx, cy, zoom)
//	  ... DrawPath(...) / DrawText(...) ...
//	EndFrame(...)  // emits the rendered image
//
// SetCamera is the Phase-7 hook for the direction layer: the scene
// calls it with the current viewport before drawing mobjects. The
// renderer applies the camera as a final-output affine transform so
// the camera doesn't disturb cached rough geometry (wobble stays
// stable under camera zoom). Default (no SetCamera call) is identity:
// viewport centered at scene origin, zoom 1.
type Renderer interface {
	// BeginFrame starts a new frame at the given pixel dimensions, clearing
	// to the given background color. Resets the camera to identity.
	BeginFrame(width, height int, bg color.Color)

	// SetCamera sets the current viewport. cx, cy are scene-space
	// coordinates that map to the center of the output frame; zoom
	// multiplies all rendered geometry (1.0 = identity, 2.0 = zoom in
	// 2x). Stroke widths scale with zoom — a 2px stroke at 2x zoom
	// renders as 4px in the output. This matches the cinematic
	// camera-zoom feel and keeps the rough engine's wobble undisturbed.
	SetCamera(cx, cy, zoom float64)

	// DrawPath strokes and/or fills the given path in user-space coordinates.
	DrawPath(p *geometry.Path, style PathStyle)

	// DrawText draws s anchored at (x, y) in user-space coordinates with
	// the given style.
	DrawText(s string, x, y float64, style TextStyle)

	// DrawImage draws a raster image onto the canvas in user-space coordinates.
	DrawImage(img image.Image, opts ImageOptions)

	// PushClip restricts subsequent drawing in the matching coordinate
	// space (world or IgnoreCamera) to rect until PopClip is called.
	PushClip(rect geometry.Rect, ignoreCamera bool)

	// PopClip removes the most recently pushed clip rectangle.
	PopClip()

	// Image returns the most recently rendered frame.
	Image() image.Image

	// EncodePNG writes the most recently rendered frame as PNG bytes to w.
	EncodePNG(w io.Writer) error
}

// Options configures the raster backend.
type Options struct {
	// Supersample, when > 1, renders internally at Supersample× resolution
	// and downsamples with a high-quality filter. Default (zero) treated
	// as 2.
	Supersample int

	// DefaultFont is the FontFace used for DrawText calls that don't
	// specify a Face. May be nil if no text is drawn.
	DefaultFont FontFace

	// Vignette (0 = off; 0.3..0.45 typical) darkens the outer corners of
	// each rendered frame for cinematic depth.
	Vignette float64

	// FilmGrain (0 = off; 0.012..0.025 typical) applies deterministic
	// sub-band dithering noise to eliminate 8-bit gradient banding on dark canvases.
	FilmGrain float64
}
