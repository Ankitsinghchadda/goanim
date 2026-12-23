package scene

import (
	"image"
	"image/color"
	"slices"

	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// Camera names the subset of viewport / dimming state the scene needs
// to read on every frame. The concrete Camera type lives in
// core/direction so it can also expose animation factories without an
// import cycle. The scene treats this as an opaque "current state of
// the lens."
type Camera interface {
	// Position returns the scene-space point that maps to the center
	// of the output frame. (0, 0) means "scene origin at frame center"
	// — the pre-Phase-7 default.
	Position() (cx, cy float64)
	// ZoomLevel returns the zoom factor (1.0 = identity).
	ZoomLevel() float64
	// FocusTarget returns the currently-focused mobject (nil when no
	// focus is active). Mobjects that aren't the focus target (and
	// aren't descendants of it) render at DimAmount opacity.
	FocusTarget() mobject.Mobject
	// DimAmount returns the opacity multiplier applied to non-focused
	// mobjects. 1.0 means no dim.
	DimAmount() float64
}

// Scene is goanim's top-level canvas: a list of mobjects, a renderer,
// a per-scene style default, an animation timeline, and a Camera
// (viewport / focus state applied by the player before every frame).
type Scene struct {
	Width, Height int
	FPS           int
	BgColor       color.Color
	DefaultStyle  style.Style
	Renderer      render.Renderer
	Fonts         map[style.FontFamily]render.FontFace
	Mobjects      []mobject.Mobject

	// Camera, when set, is consulted every frame: the player calls
	// Renderer.SetCamera with its Position/ZoomLevel and dims any
	// mobjects that aren't the FocusTarget (or a descendant). nil
	// means "no camera" — render with identity viewport, no dim. The
	// scene constructs a default Camera in NewScene; callers can
	// override.
	Camera Camera

	// RenderWorkers is the number of goroutines rasterizing frames in
	// parallel during Play. 0 (the default) means GOMAXPROCS; 1 forces
	// the sequential path. Parallel rendering requires the Renderer to
	// implement render.Snapshotter (CanvasRenderer does); other
	// renderers always run sequentially. Frame ORDER and OUTPUT are
	// identical in both modes — animations are still applied on a
	// single goroutine; only rasterization fans out.
	RenderWorkers int

	// FrameStride, when > 1, renders every Nth frame and writes it N
	// times — an N× cheaper preview that keeps the video's duration
	// and timing (motion plays back at 1/N temporal resolution).
	// 0 or 1 means render every frame.
	FrameStride int

	// Progress, when non-nil, is called after each frame is written
	// during Play / PlayStill with the per-Play frame counts. With
	// parallel rendering the callback runs on the writer goroutine.
	// See StderrProgress for a ready-made reporter.
	Progress ProgressFunc

	// lastFrameHash / lastFrameImg memoize the most recently
	// rasterized frame across Play calls: when a frame's snapshot
	// hash matches, the player reuses the pixels instead of
	// rasterizing again. This generalizes the Pause fast path to any
	// held-still stretch (e.g. narration-paced beats).
	lastFrameHash uint64
	lastFrameImg  image.Image
}

// NewScene constructs a Scene with sane defaults: 60 FPS, white bg,
// the Excalidraw preset as the scene default style.
func NewScene(width, height int) *Scene {
	return &Scene{
		Width:        width,
		Height:       height,
		FPS:          60,
		BgColor:      color.RGBA{0xFF, 0xFF, 0xFF, 0xFF},
		DefaultStyle: style.PresetExcalidraw,
		Fonts:        map[style.FontFamily]render.FontFace{},
	}
}

// WithDefaultStyle replaces the scene's default style.
func (s *Scene) WithDefaultStyle(st style.Style) *Scene { s.DefaultStyle = st; return s }

// WithRenderer assigns the renderer.
func (s *Scene) WithRenderer(r render.Renderer) *Scene { s.Renderer = r; return s }

// WithFont registers a font face for a logical font family.
func (s *Scene) WithFont(fam style.FontFamily, face render.FontFace) *Scene {
	s.Fonts[fam] = face
	return s
}

// WithCamera attaches a Camera to the scene. The player consults the
// camera every frame to set the renderer viewport and dim non-focused
// mobjects. Most callers build a direction.Camera and pass it here.
func (s *Scene) WithCamera(c Camera) *Scene { s.Camera = c; return s }

// WithRenderWorkers sets the rasterization worker count (see
// RenderWorkers). 0 = GOMAXPROCS (default), 1 = sequential.
func (s *Scene) WithRenderWorkers(n int) *Scene { s.RenderWorkers = n; return s }

// WithFrameStride sets the preview frame stride (see FrameStride).
func (s *Scene) WithFrameStride(n int) *Scene { s.FrameStride = n; return s }

// WithProgress sets the per-frame progress callback (see Progress).
func (s *Scene) WithProgress(p ProgressFunc) *Scene { s.Progress = p; return s }

// Add appends one or more mobjects.
func (s *Scene) Add(m ...mobject.Mobject) { s.Mobjects = append(s.Mobjects, m...) }

// Remove drops a mobject from the live set.
func (s *Scene) Remove(m mobject.Mobject) {
	for i, x := range s.Mobjects {
		if x == m {
			s.Mobjects = append(s.Mobjects[:i], s.Mobjects[i+1:]...)
			return
		}
	}
}

// Context returns the style.Context carrying scene defaults + fonts.
func (s *Scene) Context() style.Context {
	return style.Context{
		SceneDefault: s.DefaultStyle,
		Fonts:        s.Fonts,
		BgColor:      s.BgColor,
	}
}

// orderedMobjects returns s.Mobjects sorted stably by mobject.ZIndexed
// (default 0). Fast-paths with zero allocation when all mobjects are z=0.
func (s *Scene) orderedMobjects() []mobject.Mobject {
	hasZ := false
	for _, m := range s.Mobjects {
		if zi, ok := m.(mobject.ZIndexed); ok && zi.ZIndex() != 0 {
			hasZ = true
			break
		}
	}
	if !hasZ {
		return s.Mobjects
	}
	sorted := make([]mobject.Mobject, len(s.Mobjects))
	copy(sorted, s.Mobjects)
	slices.SortStableFunc(sorted, func(a, b mobject.Mobject) int {
		za, zb := 0, 0
		if zi, ok := a.(mobject.ZIndexed); ok {
			za = zi.ZIndex()
		}
		if zi, ok := b.(mobject.ZIndexed); ok {
			zb = zi.ZIndex()
		}
		return za - zb
	})
	return sorted
}

// RenderFrame draws every live mobject onto the renderer. Caller is
// responsible for BeginFrame and EncodePNG/WriteFrame around it.
//
// Static renders honor the scene's Camera (if any) — set its
// Cx/Cy/Zoom directly to render a pre-zoomed still image.
func (s *Scene) RenderFrame() {
	if s.Camera != nil {
		cx, cy := s.Camera.Position()
		s.Renderer.SetCamera(cx, cy, s.Camera.ZoomLevel())
	}
	ctx := s.Context()
	for _, m := range s.orderedMobjects() {
		m.Render(s.Renderer, ctx)
	}
}
