package storyboard_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/scene"
	"github.com/ankitsinghchadda/goanim/core/style"
	"github.com/ankitsinghchadda/goanim/core/transition"
	"github.com/ankitsinghchadda/goanim/storyboard"
)

type countingWriter struct {
	frames int
}

func (w *countingWriter) WriteFrame(image.Image) error {
	w.frames++
	return nil
}

func TestStageTransitionEmitAndRender(t *testing.T) {
	dur := 500 * time.Millisecond

	// EmitOnly mode advances elapsed and runs setupNext.
	scEmit := scene.NewScene(320, 180)
	scEmit.FPS = 30
	stEmit := storyboard.New(storyboard.Config{
		Scene:    scEmit,
		EmitOnly: true,
	})
	setupEmit := false
	stEmit.Transition(transition.SlideLeft, dur, func() {
		setupEmit = true
	})
	if !setupEmit {
		t.Fatalf("expected setupNext to be called in EmitOnly mode")
	}
	if stEmit.Elapsed() != dur {
		t.Fatalf("EmitOnly elapsed = %v, want %v", stEmit.Elapsed(), dur)
	}

	// Live render mode emits exact frames, advances elapsed identically, and preserves next-scene state.
	r := render.NewCanvasRenderer(render.Options{Supersample: 1})
	scLive := scene.NewScene(320, 180).WithRenderer(r)
	scLive.FPS = 30
	scLive.BgColor = color.RGBA{0x07, 0x0B, 0x14, 0xFF}
	rect1 := mobject.NewRectangle(1, 100, 60)
	rect1.SetStyle(style.Style{FillColor: color.RGBA{0x22, 0xD3, 0xEE, 0xFF}})
	scLive.Add(rect1)

	sink := &countingWriter{}
	stLive := storyboard.New(storyboard.Config{
		Scene: scLive,
		Sink:  sink,
	})
	staleAmbientCalled := false
	stLive.SetAmbient(func(d time.Duration) animation.Animation {
		staleAmbientCalled = true
		return animation.Wait(d)
	})
	setupLive := false
	stLive.Transition(transition.CrossDissolve, dur, func() {
		setupLive = true
		scLive.Mobjects = nil
		rect2 := mobject.NewRectangle(2, 120, 70)
		rect2.SetStyle(style.Style{FillColor: color.RGBA{0x4A, 0xDE, 0x80, 0xFF}})
		scLive.Add(rect2)
	})
	if err := stLive.Err(); err != nil {
		t.Fatalf("unexpected Stage error: %v", err)
	}
	if !setupLive {
		t.Fatalf("expected setupNext to be called in live mode")
	}
	if sink.frames != 15 {
		t.Fatalf("rendered frames = %d, want 15 at 30fps over 500ms", sink.frames)
	}
	if stLive.Elapsed() != dur {
		t.Fatalf("live elapsed = %v, want %v", stLive.Elapsed(), dur)
	}
	if len(scLive.Mobjects) != 1 || scLive.Mobjects[0].Seed() != 2 {
		t.Fatalf("expected scLive to hold post-transition mobject, got %+v", scLive.Mobjects)
	}
	stLive.VoiceBeat("Next beat after transition")
	if staleAmbientCalled {
		t.Fatalf("expected Stage.Transition to clear previous scene SetAmbient hook")
	}
}
