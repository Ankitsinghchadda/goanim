package render

import (
	"image"
	"image/color"
	"math"

	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers/rasterizer"
	"golang.org/x/image/draw"
)

// FrameSnapshot is an immutable capture of one frame's display list —
// the recorded draw commands plus everything needed to rasterize them
// (dimensions, background, supersample factor). Snapshots decouple the
// cheap, order-dependent part of a frame (applying animations and
// recording paths) from the expensive, order-independent part
// (rasterization), which is what lets the scene player rasterize
// frames on a worker pool while the animation clock stays sequential.
//
// Rasterize is safe to call from any goroutine: the snapshot's display
// list contains only path layers (DrawText decomposes text to glyph
// paths at record time), so no font or other shared mutable state is
// touched during rasterization.
type FrameSnapshot struct {
	canvas      *canvas.Canvas
	width       int
	height      int
	bg          color.Color
	supersample int
	vignette    float64
	filmGrain   float64
	hash        uint64
}

// Hash is a 64-bit FNV-1a digest of every visual input recorded into
// the frame: dimensions, background, camera, path geometry, styles and
// text. Two frames with equal hashes render identical pixels, which
// the scene player exploits to skip rasterizing frames that didn't
// change (a generalization of the Pause fast path to ANY held-still
// stretch, e.g. scenes paced by narration).
func (f *FrameSnapshot) Hash() uint64 { return f.hash }

// Rasterize renders the display list to pixels. Each call allocates
// its own buffers, so concurrent Rasterize calls on different
// snapshots never share state.
func (f *FrameSnapshot) Rasterize() *image.RGBA {
	ss := f.supersample
	dpmm := canvas.DPMM(float64(ss))
	// Rasterize at supersample resolution. The canvas's coordinate units
	// here equal pixels at 1 DPMM, so DPMM(N) means N pixels per unit.
	img := rasterizer.Draw(f.canvas, dpmm, canvas.DefaultColorSpace)

	// Composite over background, since the rasterizer renders to RGBA
	// with whatever alpha emerges from blending against transparent.
	// Filling the BG via draw.Draw with an image.Uniform source uses
	// an internal fast loop on the RGBA pixel buffer — ~100× faster
	// than a per-pixel dst.Set loop.
	bg := toRGBA(f.bg)
	// dst is allocated per frame intentionally — pooling regresses
	// peak RSS because held buffers prevent the Go runtime from
	// releasing memory back to the OS between scenes.
	dst := image.NewRGBA(img.Bounds())
	draw.Draw(dst, dst.Rect, &image.Uniform{C: bg}, image.Point{}, draw.Src)
	draw.Draw(dst, dst.Rect, img, img.Bounds().Min, draw.Over)

	if ss == 1 {
		f.postProcess(dst)
		return dst
	}
	// BiLinear instead of CatmullRom for the supersample → output
	// downsample: 4 sample reads per output pixel vs 16, with no
	// perceptible quality loss on hand-drawn / hatched content. The
	// supersample step already does the heavy anti-aliasing; the
	// downsample is mostly area averaging.
	finalRect := image.Rect(0, 0, f.width, f.height)
	final := image.NewRGBA(finalRect)
	// draw.Src so every output pixel is the downsampled source, never
	// a blend with whatever the buffer held before.
	draw.BiLinear.Scale(final, finalRect, dst, dst.Rect, draw.Src, nil)
	f.postProcess(final)
	return final
}

func (f *FrameSnapshot) postProcess(img *image.RGBA) {
	if f.vignette <= 0 && f.filmGrain <= 0 {
		return
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 1 || h <= 1 {
		return
	}
	hw := float64(w) / 2
	hh := float64(h) / 2
	vigAmt := f.vignette
	if vigAmt > 0.9 {
		vigAmt = 0.9
	}
	grainAmp := f.filmGrain * 255.0
	seedHi := uint32(f.hash ^ (f.hash >> 32))

	for y := 0; y < h; y++ {
		ny := (float64(y) - hh) / hh
		rowOff := y * img.Stride
		for x := 0; x < w; x++ {
			vig := 1.0
			if vigAmt > 0 {
				nx := (float64(x) - hw) / hw
				r := math.Hypot(nx, ny)
				// Smoothstep from r=0.55 to r=1.35.
				t := (r - 0.55) / 0.80
				if t < 0 {
					t = 0
				} else if t > 1 {
					t = 1
				}
				ss := t * t * (3 - 2*t)
				vig = 1.0 - vigAmt*ss
			}

			delta := 0.0
			if grainAmp > 0 {
				// Fast deterministic spatial hash -> [-1, +1]
				n := uint32(x)*73856093 ^ uint32(y)*19349663 ^ seedHi
				n ^= n >> 13
				n *= 1274126177
				n ^= n >> 16
				delta = (float64(n&0xFF)/127.5 - 1.0) * grainAmp
			}

			off := rowOff + x*4
			rVal := float64(img.Pix[off+0])*vig + delta
			gVal := float64(img.Pix[off+1])*vig + delta
			bVal := float64(img.Pix[off+2])*vig + delta
			img.Pix[off+0] = clampByte(rVal)
			img.Pix[off+1] = clampByte(gVal)
			img.Pix[off+2] = clampByte(bVal)
		}
	}
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}

// Snapshotter is implemented by renderers that can detach the current
// frame as an immutable FrameSnapshot. The scene player type-asserts
// this to enable parallel rasterization and hash-based frame reuse;
// renderers that don't implement it fall back to the sequential
// BeginFrame → draw → Image loop.
//
// Contract: after Snapshot returns, the caller must not issue further
// draw calls until the next BeginFrame (the snapshot aliases the
// renderer's current display list rather than copying it).
type Snapshotter interface {
	Snapshot() *FrameSnapshot
}
