package storyboard

import (
	"image/color"
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/scene"
)

func emitStage(manifest []float64) *Stage {
	return New(Config{
		Scene:    scene.NewScene(640, 360),
		Manifest: manifest,
		EmitOnly: true,
	})
}

// Manifest-paced beats: each Say holds until its TTS-clip duration has
// elapsed, so beat start times are the running sum of clip lengths.
func TestManifestPacing(t *testing.T) {
	st := emitStage([]float64{2.0, 3.0})
	white := color.White

	st.Say("first line", white)
	if got := st.Elapsed(); got != 2*time.Second {
		t.Fatalf("after beat 0: elapsed = %v, want 2s", got)
	}
	st.Say("second line", white)
	if got := st.Elapsed(); got != 5*time.Second {
		t.Fatalf("after beat 1: elapsed = %v, want 5s", got)
	}

	beats := st.Beats()
	if len(beats) != 2 {
		t.Fatalf("got %d beats, want 2", len(beats))
	}
	if beats[0].T != 0 || beats[1].T != 2.0 {
		t.Fatalf("beat starts = %v, %v; want 0, 2", beats[0].T, beats[1].T)
	}
	if beats[0].Idx != 0 || beats[1].Idx != 1 {
		t.Fatalf("beat idx = %d, %d; want 0, 1", beats[0].Idx, beats[1].Idx)
	}
}

// Without a manifest, beats fall back to ReadHold pacing.
func TestReadHoldFallback(t *testing.T) {
	st := emitStage(nil)
	text := "a narration line that is long enough to exceed the floor"
	st.VoiceBeat(text)
	if got, want := st.Elapsed(), ReadHold(text); got != want {
		t.Fatalf("elapsed = %v, want ReadHold = %v", got, want)
	}
}

// SayOver runs motion under the caption and still settles to the beat
// duration; motion longer than the beat extends the clock instead.
func TestSayOverSettles(t *testing.T) {
	st := emitStage([]float64{4.0, 1.0})
	st.SayOver("short motion", color.White, animation.Wait(1*time.Second))
	if got := st.Elapsed(); got != 4*time.Second {
		t.Fatalf("beat with short motion: elapsed = %v, want 4s (settled)", got)
	}
	st.SayOver("long motion", color.White, animation.Wait(5*time.Second))
	if got := st.Elapsed(); got != 9*time.Second {
		t.Fatalf("beat with long motion: elapsed = %v, want 9s (motion outruns beat)", got)
	}
}

// Clear rebuilds the background; Prune keeps background + caption +
// heading + named keepers and drops everything else.
func TestClearAndPrune(t *testing.T) {
	sc := scene.NewScene(640, 360)
	st := New(Config{
		Scene:    sc,
		EmitOnly: true,
		Background: func() mobject.Mobject {
			return mobject.NewRectangle(99, 640, 360)
		},
	})
	st.Clear()
	if len(sc.Mobjects) != 1 {
		t.Fatalf("after Clear: %d mobjects, want 1 (background)", len(sc.Mobjects))
	}

	keeper := mobject.NewRectangle(1, 10, 10)
	transient := mobject.NewRectangle(2, 10, 10)
	sc.Add(keeper, transient)
	st.Play(st.Caption("a caption", color.White, 350*time.Millisecond))
	st.Play(st.ShowHeading("a heading", color.White))

	st.Prune(keeper)
	want := 4 // background + keeper + caption + heading
	if len(sc.Mobjects) != want {
		t.Fatalf("after Prune: %d mobjects, want %d", len(sc.Mobjects), want)
	}
	for _, m := range sc.Mobjects {
		if m == transient {
			t.Fatal("Prune kept a transient mobject")
		}
	}
}

// WAV round-trip: synthesize clips, measure them, and build a master
// track whose layout matches the beat windows.
func TestMeasureAndBuildNarration(t *testing.T) {
	dir := t.TempDir()
	const rate = 24000
	mkClip := func(idx int, seconds float64, sample byte) {
		n := int(seconds * rate)
		data := make([]byte, n*2) // mono 16-bit
		for i := range data {
			data[i] = sample
		}
		w := &wavData{channels: 1, sampleRate: rate, bitsPerSample: 16, data: data}
		if err := writeWAV(clipPath(dir, idx), w); err != nil {
			t.Fatal(err)
		}
	}
	mkClip(0, 1.0, 0xAA)
	mkClip(1, 0.5, 0xBB)

	durs, err := MeasureClips(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(durs) != 2 {
		t.Fatalf("measured %d clips, want 2", len(durs))
	}
	if math.Abs(durs[0]-(1.0+ClipPad.Seconds())) > 1e-6 || math.Abs(durs[1]-(0.5+ClipPad.Seconds())) > 1e-6 {
		t.Fatalf("durations = %v, want clip+pad", durs)
	}

	// Beat 0 at t=1s (1s of lead silence), beat 1 at t=3s, video 5s.
	beats := []Beat{{Idx: 0, T: 1.0}, {Idx: 1, T: 3.0}}
	out := filepath.Join(dir, "master.wav")
	missing, err := BuildNarrationWAV(beats, dir, 5.0, out)
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) != 0 {
		t.Fatalf("missing = %v, want none", missing)
	}
	master, err := readWAV(out)
	if err != nil {
		t.Fatal(err)
	}
	if got := master.duration(); math.Abs(got-5.0) > 1e-3 {
		t.Fatalf("master duration = %v, want 5s", got)
	}
	at := func(sec float64) byte { return master.data[int(sec*rate)*2] }
	checks := []struct {
		sec  float64
		want byte
		desc string
	}{
		{0.5, 0x00, "lead silence"},
		{1.5, 0xAA, "clip 0 playing"},
		{2.5, 0x00, "clip 0 window padding"},
		{3.2, 0xBB, "clip 1 playing"},
		{4.5, 0x00, "clip 1 window padding"},
	}
	for _, c := range checks {
		if got := at(c.sec); got != c.want {
			t.Fatalf("at %.1fs (%s): byte = %#x, want %#x", c.sec, c.desc, got, c.want)
		}
	}
}
