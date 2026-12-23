package storyboard

import (
	"fmt"
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/transition"
)

// Transition plays a video-editor scene transition (CrossDissolve, SlideLeft,
// WipeLeft, etc.) from the current rendered frame into the state prepared by
// setupNext, keeping the Stage narration/SFX clock exact in both EmitOnly and
// live render modes.
func (st *Stage) Transition(kind transition.Kind, dur time.Duration, setupNext func()) {
	// Clear any per-scene ambient loop before transitioning so stale mobjects
	// from the outgoing scene are never re-added during the next scene's Settle.
	st.ambient = nil
	if st.cfg.EmitOnly || st.err != nil || !st.inBeatRange() {
		if setupNext != nil {
			setupNext()
		}
		st.elapsed += dur
		return
	}
	n, err := transition.Play(st.Scene, st.Sink, kind, dur, setupNext)
	if err != nil {
		st.err = fmt.Errorf("storyboard: transition at %s: %w", st.elapsed, err)
		st.elapsed += dur
		return
	}
	if n == 0 {
		st.elapsed += dur
		return
	}
	fps := st.Scene.FPS
	if fps <= 0 {
		fps = 60
	}
	st.elapsed += time.Duration(math.Round(float64(n) / float64(fps) * float64(time.Second)))
}
