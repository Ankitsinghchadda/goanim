package scene_test

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/scene"
)

// plainRenderer hides CanvasRenderer's Snapshot method so the player
// takes the legacy sequential BeginFrame → draw → Image path. Used to
// prove the parallel + memoized pipelines are pixel-identical to it.
type plainRenderer struct{ render.Renderer }

// renderTestVideo plays a small but representative animation — shape
// movement, text fade (exercises the text→path pipeline), a held-still
// Wait (exercises frame memoization), and a chained Shift — and
// returns every written frame's pixels.
func renderTestVideo(t *testing.T, workers, stride int, hideSnapshot bool) [][]byte {
	t.Helper()
	hand, err := render.Excalifont()
	if err != nil {
		t.Fatalf("load font: %v", err)
	}
	var r render.Renderer = render.NewCanvasRenderer(render.Options{Supersample: 1, DefaultFont: hand})
	if hideSnapshot {
		r = plainRenderer{r}
	}
	sc := scene.NewScene(320, 180).WithRenderer(r)
	sc.FPS = 30
	sc.WithRenderWorkers(workers).WithFrameStride(stride)

	rect := mobject.NewRectangle(1, 60, 40)
	txt := mobject.NewText(2, "hello").MoveTo(0, 50)
	sc.Add(rect, txt)

	anim := animation.Sequence(
		animation.Parallel(
			animation.MoveTo(rect, 80, 20, 500*time.Millisecond),
			animation.FadeIn(txt, 500*time.Millisecond),
		),
		animation.Wait(200*time.Millisecond),
		animation.Shift(rect, -30, 10, 300*time.Millisecond),
	)

	var frames [][]byte
	sink := scene.FrameWriterFunc(func(img image.Image) error {
		rgba, ok := img.(*image.RGBA)
		if !ok {
			t.Fatalf("expected *image.RGBA frame, got %T", img)
		}
		frames = append(frames, append([]byte(nil), rgba.Pix...))
		return nil
	})
	n, err := sc.Play(sink, anim)
	if err != nil {
		t.Fatalf("Play: %v", err)
	}
	if n != len(frames) {
		t.Fatalf("Play reported %d frames, sink saw %d", n, len(frames))
	}
	return frames
}

func assertFramesEqual(t *testing.T, want, got [][]byte, label string) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("%s: frame count %d, want %d", label, len(got), len(want))
	}
	for i := range want {
		if !bytes.Equal(want[i], got[i]) {
			t.Fatalf("%s: frame %d differs", label, i)
		}
	}
}

// The parallel pipeline must be byte-identical to the sequential one.
func TestParallelMatchesSequential(t *testing.T) {
	seq := renderTestVideo(t, 1, 1, false)
	par := renderTestVideo(t, 8, 1, false)
	assertFramesEqual(t, seq, par, "parallel vs sequential")
}

// Both new paths must be byte-identical to the legacy non-snapshot
// loop (no memoization, Renderer.Image per frame).
func TestPipelineMatchesLegacyPath(t *testing.T) {
	legacy := renderTestVideo(t, 4, 1, true) // snapshot hidden → legacy loop
	memo := renderTestVideo(t, 1, 1, false)
	par := renderTestVideo(t, 8, 1, false)
	assertFramesEqual(t, legacy, memo, "memoized sequential vs legacy")
	assertFramesEqual(t, legacy, par, "parallel vs legacy")
}

// FrameStride must keep the frame count (video duration) while only
// rasterizing every Nth frame: frames within a stride group repeat.
func TestFrameStride(t *testing.T) {
	full := renderTestVideo(t, 4, 1, false)
	strided := renderTestVideo(t, 4, 3, false)
	if len(full) != len(strided) {
		t.Fatalf("stride changed frame count: %d vs %d", len(strided), len(full))
	}
	// Sequence children play as separate segments (15, 6, 9 frames at
	// 30 FPS); strides reset per segment. Verify repetition within the
	// first segment's groups.
	for _, group := range [][2]int{{0, 3}, {3, 6}, {6, 9}, {9, 12}} {
		for i := group[0] + 1; i < group[1]; i++ {
			if !bytes.Equal(strided[group[0]], strided[i]) {
				t.Fatalf("stride group starting at %d: frame %d differs from group head", group[0], i)
			}
		}
	}
}
