package scene

import (
	"fmt"
	"image"
	"image/color"
	"runtime"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
)

// FrameWriter receives one image per scene frame from Play / PlayStill.
// The video encoder and "dump as PNGs" sinks both satisfy this.
type FrameWriter interface {
	WriteFrame(img image.Image) error
}

// FrameWriterFunc adapts an ordinary function to FrameWriter.
type FrameWriterFunc func(img image.Image) error

func (f FrameWriterFunc) WriteFrame(img image.Image) error { return f(img) }

// Play advances the scene clock by anim.Duration(), applying the
// animation at each frame and rendering all live mobjects.
//
// Animations are stateful in the sense that they mutate the targeted
// mobject(s) at each Apply call. The Player drives the clock; it does
// not snapshot state between frames.
//
// Play special-cases two animation shapes for throughput:
//
//   - animation.ConstantAnim (e.g. direction.Pause) renders one frame
//     and writes it N times rather than re-rendering identical
//     content. A 2-second pause skips ~119 redundant rasterizes.
//   - animation.SequenceLike (Sequence) is walked child-by-child so
//     any Pause INSIDE a Sequence gets the same fast path.
//
// Parallel and Stagger don't get this treatment because their
// children overlap in time — the "render once" optimization only
// applies when a span of time is owned exclusively by one
// zero-change animation.
func (s *Scene) Play(sink FrameWriter, anim animation.Animation) (int, error) {
	if s.Renderer == nil {
		return 0, fmt.Errorf("scene: Play requires a Renderer (set via WithRenderer)")
	}
	// Ensure all animation targets are in the live mobject set.
	for _, t := range anim.Targets() {
		s.ensureLive(t)
	}
	return s.playAny(sink, anim)
}

// playAny dispatches one animation through the right code path:
// constant-fast-path for Pause, sequence-walk for Sequence, generic
// per-frame loop otherwise.
func (s *Scene) playAny(sink FrameWriter, anim animation.Animation) (int, error) {
	if _, ok := anim.(animation.ConstantAnim); ok {
		return s.runConstantFrames(sink, anim.Duration())
	}
	if seq, ok := anim.(animation.SequenceLike); ok {
		// Snap any preceding Sequence children to their end state by
		// applying the WHOLE Sequence at t=1, then walk children one
		// at a time. The end-state snap is necessary because each
		// child's animation expects to start from where the previous
		// child left off (e.g. MoveTo captures the current position
		// in its factory).
		//
		// We use the original Sequence's Apply to drive the snap
		// because it knows how to handle sub-children that are
		// themselves composites.
		total := 0
		for _, child := range seq.Sequence() {
			for _, t := range child.Targets() {
				s.ensureLive(t)
			}
			n, err := s.playAny(sink, child)
			total += n
			if err != nil {
				return total, err
			}
		}
		return total, nil
	}
	return s.runFrames(sink, anim.Duration(), func(t float64) {
		anim.Apply(t)
	})
}

// runConstantFrames is the "scene state doesn't change" fast path. It
// renders ONE frame and emits the same image bytes for every tick of
// the duration. The caller's FrameWriter implementation is
// responsible for handling repeated identical writes — VideoEncoder
// writes them straight through to ffmpeg, which compresses them
// near-instantly because the inter-frame delta is zero.
//
// When the renderer supports snapshots, the single render also goes
// through the frame-hash memo: a Pause whose frame matches the last
// rendered frame costs zero rasterizations.
func (s *Scene) runConstantFrames(sink FrameWriter, total time.Duration) (int, error) {
	if s.FPS <= 0 {
		s.FPS = 60
	}
	numFrames := int(float64(s.FPS) * total.Seconds())
	if numFrames < 1 && total > 0 {
		numFrames = 1
	}
	if numFrames == 0 {
		return 0, nil
	}
	// Render once.
	s.buildFrame()
	img := s.rasterizeMemoized()
	for i := 0; i < numFrames; i++ {
		if err := sink.WriteFrame(img); err != nil {
			return i, fmt.Errorf("write frame %d: %w", i, err)
		}
		if s.Progress != nil {
			s.Progress(i+1, numFrames)
		}
	}
	return numFrames, nil
}

// buildFrame records the current scene state into the renderer's
// display list: BeginFrame + camera + all live mobjects. Rasterization
// happens separately (Renderer.Image or FrameSnapshot.Rasterize).
func (s *Scene) buildFrame() {
	s.Renderer.BeginFrame(s.Width, s.Height, s.bgColor())
	s.applyCameraToRenderer()
	s.renderAllMobjects()
}

// rasterizeMemoized turns the just-built frame into pixels, reusing
// the previous frame's pixels when the snapshot hash matches. Falls
// back to Renderer.Image() for renderers without snapshot support.
func (s *Scene) rasterizeMemoized() image.Image {
	snapper, ok := s.Renderer.(render.Snapshotter)
	if !ok {
		return s.Renderer.Image()
	}
	snap := snapper.Snapshot()
	var img image.Image
	if s.lastFrameImg != nil && snap.Hash() == s.lastFrameHash {
		img = s.lastFrameImg
	} else {
		img = snap.Rasterize()
	}
	s.lastFrameHash, s.lastFrameImg = snap.Hash(), img
	return img
}

// PlayStill emits `duration` worth of frames with no animation. Useful
// for "hold the final state" sections at the end of a video.
func (s *Scene) PlayStill(sink FrameWriter, duration time.Duration) (int, error) {
	if s.Renderer == nil {
		return 0, fmt.Errorf("scene: PlayStill requires a Renderer")
	}
	return s.runFrames(sink, duration, func(float64) {})
}

func (s *Scene) ensureLive(m mobject.Mobject) {
	if m == nil {
		return
	}
	for _, x := range s.Mobjects {
		if x == m {
			return
		}
	}
	s.Mobjects = append(s.Mobjects, m)
}

// runFrames drives one animation's frame loop. Animation Apply is
// always sequential (it mutates mobject state); rasterization fans
// out across RenderWorkers goroutines when the renderer supports
// frame snapshots (see runFramesParallel). Both paths produce
// byte-identical output.
func (s *Scene) runFrames(sink FrameWriter, total time.Duration, applyAt func(t float64)) (int, error) {
	if s.FPS <= 0 {
		s.FPS = 60
	}
	numFrames := int(float64(s.FPS) * total.Seconds())
	if numFrames < 1 && total > 0 {
		numFrames = 1
	}
	if numFrames == 0 {
		return 0, nil
	}
	stride := s.FrameStride
	if stride < 1 {
		stride = 1
	}
	workers := s.RenderWorkers
	if workers <= 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	if snapper, ok := s.Renderer.(render.Snapshotter); ok && workers > 1 {
		return s.runFramesParallel(sink, numFrames, stride, applyAt, snapper, workers)
	}
	return s.runFramesSequential(sink, numFrames, stride, applyAt)
}

// runFramesSequential is the single-goroutine frame loop, used when
// RenderWorkers is 1 or the renderer can't snapshot frames. It still
// benefits from hash memoization when snapshots are available.
func (s *Scene) runFramesSequential(sink FrameWriter, numFrames, stride int, applyAt func(t float64)) (int, error) {
	written := 0
	for i := 0; i < numFrames; i += stride {
		t := 1.0
		if numFrames > 1 {
			t = float64(i) / float64(numFrames-1)
		}
		applyAt(t)
		s.buildFrame()
		img := s.rasterizeMemoized()
		repeat := stride
		if i+repeat > numFrames {
			repeat = numFrames - i
		}
		for k := 0; k < repeat; k++ {
			if err := sink.WriteFrame(img); err != nil {
				return written, fmt.Errorf("write frame %d: %w", written, err)
			}
			written++
			if s.Progress != nil {
				s.Progress(written, numFrames)
			}
		}
	}
	if stride > 1 {
		// Coarse strides may not land on the final frame; leave the
		// scene in its exact end state so subsequent animations (which
		// capture state when they start) compose correctly.
		applyAt(1)
	}
	return written, nil
}

// applyCameraToRenderer pushes the current camera viewport into the
// renderer. Called once per frame, after BeginFrame (which resets the
// camera to identity).
func (s *Scene) applyCameraToRenderer() {
	if s.Camera == nil {
		return
	}
	cx, cy := s.Camera.Position()
	s.Renderer.SetCamera(cx, cy, s.Camera.ZoomLevel())
}

// renderAllMobjects walks the live mobject set and renders each one.
// When a camera focus is active, mobjects that aren't the focus target
// (or descendants of it) get an opacity multiplier on their style
// context — that's how Focus dims surroundings without mutating
// per-mobject Style.Opacity.
func (s *Scene) renderAllMobjects() {
	baseCtx := s.Context()
	dim, focusTarget := 1.0, mobject.Mobject(nil)
	if s.Camera != nil {
		dim = s.Camera.DimAmount()
		focusTarget = s.Camera.FocusTarget()
	}
	for _, m := range s.orderedMobjects() {
		ctx := baseCtx
		if focusTarget != nil && dim < 1 && !sameOrDescendant(m, focusTarget) {
			ctx.OpacityMultiplier = dim
		} else {
			ctx.OpacityMultiplier = 0 // sentinel: no multiplier applied
		}
		m.Render(s.Renderer, ctx)
	}
}

// sameOrDescendant reports whether m is the focus target itself or
// a descendant of it (e.g., a child of a focused Group). Used by the
// dim logic to keep group children fully lit when their Group is the
// focus target.
func sameOrDescendant(m, target mobject.Mobject) bool {
	if m == target {
		return true
	}
	// Walk target's children if it's a Group-like aggregate.
	if children, ok := target.(interface {
		Children() []mobject.Mobject
	}); ok {
		for _, c := range children.Children() {
			if sameOrDescendant(m, c) {
				return true
			}
		}
	}
	return false
}

func (s *Scene) bgColor() color.Color {
	if s.BgColor == nil {
		return color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	}
	return s.BgColor
}
