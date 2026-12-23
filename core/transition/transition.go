// Package transition provides video-editor scene transitions (CrossDissolve,
// SlideLeft/Right/Up, WipeLeft/Right, IrisOpen) between rendered Scene frames.
package transition

import (
	"fmt"
	"image"
	"image/draw"
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/scene"
)

// Kind identifies a visual transition style between two frames.
type Kind uint8

const (
	CrossDissolve Kind = iota
	SlideLeft
	SlideRight
	SlideUp
	WipeLeft
	WipeRight
	IrisOpen
)

// Compose blends fromImg and toImg at progress p in [0, 1] using kind.
func Compose(fromImg, toImg *image.RGBA, kind Kind, progress float64) *image.RGBA {
	if progress <= 0 {
		return cloneRGBA(fromImg)
	}
	if progress >= 1 {
		return cloneRGBA(toImg)
	}
	b := fromImg.Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))

	switch kind {
	case CrossDissolve:
		fPix, tPix, oPix := fromImg.Pix, toImg.Pix, out.Pix
		inv := 1 - progress
		for i := 0; i < len(oPix); i += 4 {
			oPix[i+0] = uint8(float64(fPix[i+0])*inv + float64(tPix[i+0])*progress)
			oPix[i+1] = uint8(float64(fPix[i+1])*inv + float64(tPix[i+1])*progress)
			oPix[i+2] = uint8(float64(fPix[i+2])*inv + float64(tPix[i+2])*progress)
			oPix[i+3] = uint8(float64(fPix[i+3])*inv + float64(tPix[i+3])*progress)
		}
	case SlideLeft:
		dx := int(math.Round(progress * float64(w)))
		draw.Draw(out, image.Rect(0, 0, w-dx, h), fromImg, image.Pt(dx, 0), draw.Src)
		draw.Draw(out, image.Rect(w-dx, 0, w, h), toImg, image.Pt(0, 0), draw.Src)
	case SlideRight:
		dx := int(math.Round(progress * float64(w)))
		draw.Draw(out, image.Rect(dx, 0, w, h), fromImg, image.Pt(0, 0), draw.Src)
		draw.Draw(out, image.Rect(0, 0, dx, h), toImg, image.Pt(w-dx, 0), draw.Src)
	case SlideUp:
		dy := int(math.Round(progress * float64(h)))
		draw.Draw(out, image.Rect(0, 0, w, h-dy), fromImg, image.Pt(0, dy), draw.Src)
		draw.Draw(out, image.Rect(0, h-dy, w, h), toImg, image.Pt(0, 0), draw.Src)
	case WipeLeft:
		edge := progress * float64(w)
		blendWipe(out, fromImg, toImg, w, h, func(x, y int) float64 {
			return clamp01((edge - float64(x) + 2) / 4.0)
		})
	case WipeRight:
		edge := (1 - progress) * float64(w)
		blendWipe(out, fromImg, toImg, w, h, func(x, y int) float64 {
			return clamp01((float64(x) - edge + 2) / 4.0)
		})
	case IrisOpen:
		maxR := math.Hypot(float64(w)/2, float64(h)/2) + 4
		curR := progress * maxR
		cx, cy := float64(w)/2, float64(h)/2
		blendWipe(out, fromImg, toImg, w, h, func(x, y int) float64 {
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			return clamp01((curR - d + 2) / 4.0)
		})
	}
	return out
}

// Play captures sc's current frame, invokes setupNext to populate the next scene,
// captures the destination frame, and streams eased transition frames to sink.
func Play(sc *scene.Scene, sink scene.FrameWriter, kind Kind, dur time.Duration, setupNext func()) (int, error) {
	if sc == nil || sc.Renderer == nil {
		return 0, fmt.Errorf("transition: scene and Renderer are required")
	}
	if sc.FPS <= 0 {
		sc.FPS = 60
	}
	sc.Renderer.BeginFrame(sc.Width, sc.Height, sc.BgColor)
	sc.RenderFrame()
	fromImg := toRGBA(sc.Renderer.Image())

	if setupNext != nil {
		setupNext()
	}

	sc.Renderer.BeginFrame(sc.Width, sc.Height, sc.BgColor)
	sc.RenderFrame()
	toImg := toRGBA(sc.Renderer.Image())

	numFrames := int(float64(sc.FPS) * dur.Seconds())
	if numFrames < 1 && dur > 0 {
		numFrames = 1
	}
	if numFrames == 0 {
		return 0, nil
	}

	for i := 0; i < numFrames; i++ {
		t := 1.0
		if numFrames > 1 {
			t = float64(i) / float64(numFrames-1)
		}
		frame := Compose(fromImg, toImg, kind, easing.InOutCubic(t))
		if err := sink.WriteFrame(frame); err != nil {
			return i, err
		}
	}
	return numFrames, nil
}

func blendWipe(out, fromImg, toImg *image.RGBA, w, h int, alphaAt func(x, y int) float64) {
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			a := alphaAt(x, y)
			off := out.PixOffset(x, y)
			if a <= 0 {
				copy(out.Pix[off:off+4], fromImg.Pix[off:off+4])
			} else if a >= 1 {
				copy(out.Pix[off:off+4], toImg.Pix[off:off+4])
			} else {
				inv := 1 - a
				out.Pix[off+0] = uint8(float64(fromImg.Pix[off+0])*inv + float64(toImg.Pix[off+0])*a)
				out.Pix[off+1] = uint8(float64(fromImg.Pix[off+1])*inv + float64(toImg.Pix[off+1])*a)
				out.Pix[off+2] = uint8(float64(fromImg.Pix[off+2])*inv + float64(toImg.Pix[off+2])*a)
				out.Pix[off+3] = uint8(float64(fromImg.Pix[off+3])*inv + float64(toImg.Pix[off+3])*a)
			}
		}
	}
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	out := image.NewRGBA(src.Bounds())
	copy(out.Pix, src.Pix)
	return out
}

func toRGBA(img image.Image) *image.RGBA {
	if rgba, ok := img.(*image.RGBA); ok {
		return cloneRGBA(rgba)
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(out, out.Bounds(), img, b.Min, draw.Src)
	return out
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
