package storyboard_test

import (
	"encoding/binary"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/scene"
	"github.com/ankitsinghchadda/goanim/storyboard"
)

func writeSilentWAV(t *testing.T, path string, sampleRate int, durSec float64) {
	t.Helper()
	n := int(float64(sampleRate) * durSec)
	dataBytes := n * 2
	hdr := make([]byte, 44+dataBytes)
	copy(hdr[0:4], "RIFF")
	binary.LittleEndian.PutUint32(hdr[4:8], uint32(36+dataBytes))
	copy(hdr[8:12], "WAVE")
	copy(hdr[12:16], "fmt ")
	binary.LittleEndian.PutUint32(hdr[16:20], 16)
	binary.LittleEndian.PutUint16(hdr[20:22], 1)
	binary.LittleEndian.PutUint16(hdr[22:24], 1)
	binary.LittleEndian.PutUint32(hdr[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(hdr[28:32], uint32(sampleRate*2))
	binary.LittleEndian.PutUint16(hdr[32:34], 2)
	binary.LittleEndian.PutUint16(hdr[34:36], 16)
	copy(hdr[36:40], "data")
	binary.LittleEndian.PutUint32(hdr[40:44], uint32(dataBytes))
	if err := os.WriteFile(path, hdr, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSynthesizeAllSFXAndMixIntoWAV(t *testing.T) {
	names := []string{"whoosh", "pop", "click", "alert", "chime", "tick"}
	for _, n := range names {
		pcm, err := storyboard.SynthesizeSFX(n, 24000)
		if err != nil || len(pcm) == 0 {
			t.Fatalf("SynthesizeSFX(%q): err=%v len=%d", n, err, len(pcm))
		}
	}

	dir := t.TempDir()
	inWAV := filepath.Join(dir, "base.wav")
	outWAV := filepath.Join(dir, "mixed.wav")
	writeSilentWAV(t, inWAV, 24000, 1.5)

	cues := []storyboard.SFXCue{
		{Name: "whoosh", T: 0.2, Gain: 0.5},
		{Name: "pop", T: 0.7, Gain: 0.6},
	}
	if err := storyboard.MixSFXIntoWAV(inWAV, cues, outWAV); err != nil {
		t.Fatalf("MixSFXIntoWAV: %v", err)
	}
	raw, err := os.ReadFile(outWAV)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) <= 44 {
		t.Fatalf("expected non-empty output WAV")
	}
	nonZero := false
	for i := 44; i+1 < len(raw); i += 2 {
		if binary.LittleEndian.Uint16(raw[i:i+2]) != 0 {
			nonZero = true
			break
		}
	}
	if !nonZero {
		t.Fatalf("expected SFX audio samples in output WAV")
	}
}

func TestChaptersSRTAndOnlyBeatsPreservesEndState(t *testing.T) {
	hand, err := render.Excalifont()
	if err != nil {
		t.Fatal(err)
	}
	sc := scene.NewScene(320, 180).WithRenderer(render.NewCanvasRenderer(render.Options{Supersample: 1, DefaultFont: hand}))
	sc.FPS = 10

	framesWritten := 0
	sink := scene.FrameWriterFunc(func(image.Image) error {
		framesWritten++
		return nil
	})

	only := [2]int{1, 1} // render only beat index 1
	st := storyboard.New(storyboard.Config{
		Scene:     sc,
		Sink:      sink,
		Manifest:  []float64{1.0, 1.0},
		OnlyBeats: &only,
	})

	box := mobject.NewRectangle(1, 60, 40).MoveTo(-80, 0)
	st.Chapter("Intro")
	st.SFX("whoosh")
	st.VoiceOver("Beat zero moves box right.", animation.MoveTo(box, 90, 0, 400*time.Millisecond))

	st.Chapter("Peak")
	st.SFX("pop")
	st.VoiceOver("Beat one fades box out.", animation.FadeOut(box, 400*time.Millisecond))

	if err := st.Err(); err != nil {
		t.Fatalf("stage err: %v", err)
	}
	// Beat 0 must have snapped MoveTo to x=90 even though frames were skipped!
	bx, _ := box.Position()
	if bx != 90 {
		t.Fatalf("expected skipped beat 0 MoveTo to snap x=90, got %v", bx)
	}
	if framesWritten == 0 || framesWritten >= 20 {
		t.Fatalf("expected partial beat frame count for OnlyBeats=[1,1], got %d", framesWritten)
	}

	dir := t.TempDir()
	chPath := filepath.Join(dir, "chapters.txt")
	srtPath := filepath.Join(dir, "subs.srt")
	if err := st.WriteYouTubeChapters(chPath); err != nil {
		t.Fatal(err)
	}
	if err := st.WriteSRT(srtPath); err != nil {
		t.Fatal(err)
	}
	chBytes, _ := os.ReadFile(chPath)
	srtBytes, _ := os.ReadFile(srtPath)
	if !strings.Contains(string(chBytes), "0:00  Intro") || !strings.Contains(string(chBytes), "0:01  Peak") {
		t.Fatalf("unexpected chapters output:\n%s", chBytes)
	}
	if !strings.Contains(string(srtBytes), "00:00:00,000 --> 00:00:00,950") || !strings.Contains(string(srtBytes), "Beat one fades box out.") {
		t.Fatalf("unexpected SRT output:\n%s", srtBytes)
	}
	_ = color.White
}
