// Package storyboard is goanim's authoring layer for narrated explainer
// videos. It owns the boilerplate every story video used to duplicate:
// a Stage that threads scene + sink + camera, a single bottom caption
// line, a top heading, narration beats with audio-paced holds, and the
// JSON formats the audio (TTS) pipeline consumes.
//
// The flow it supports (see docs/storyboard.md):
//
//  1. Emit pass: run the story with Config.EmitOnly — nothing renders;
//     the Stage just collects narration Beats. Write them with
//     WriteBeats for the TTS step.
//  2. TTS synthesizes one clip per beat into a clips dir
//     (audio/clips_<name>/NNN.wav).
//  3. Render pass: load per-beat durations (LoadManifest, or measure
//     the clips directly with MeasureClips) so Settle holds each beat
//     exactly as long as its voice clip, render, then lay the clips on
//     the timeline with BuildNarrationWAV and mux — or set
//     render.VideoOptions.AudioFile to mux during the encode.
package storyboard

import (
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/direction"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/scene"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// Beat is one narration cue: its index, the spoken text, and when it
// starts in the rendered video. The JSON field names match the audio
// pipeline's script/sfx schema (audio/*_narrate.py), so emitted beats
// feed straight into the existing TTS tooling.
type Beat struct {
	Idx  int     `json:"idx"`
	Text string  `json:"text"`
	T    float64 `json:"t_seconds"`
}

// Config configures a Stage. Scene is required; everything else has a
// sensible default matching the story-video house style.
type Config struct {
	Scene  *scene.Scene
	Sink   scene.FrameWriter // required unless EmitOnly
	Camera *direction.Camera // optional; exposed as Stage.Camera

	// Manifest holds per-beat durations in seconds (the TTS clip
	// lengths). nil means "no audio yet" — beats fall back to
	// ReadHold pacing.
	Manifest []float64

	// EmitOnly skips all rendering: Play only advances the clock.
	// Used for the fast script-emit pass.
	EmitOnly bool

	// OnlyBeats, when non-nil, renders frames ONLY for beats whose
	// 0-indexed index falls inside [OnlyBeats[0], OnlyBeats[1]] inclusive
	// (a negative upper bound renders through the final beat). Skipped
	// beats still advance the clock and snap animations to Apply(1) so
	// subsequent rendered beats begin in the exact right visual state.
	OnlyBeats *[2]int

	// Background, when set, is (re)constructed by Clear as the
	// scene's first mobject — typically a grid. nil means Clear
	// leaves the scene empty.
	Background func() mobject.Mobject

	// NextSeed supplies seeds for caption/heading text mobjects.
	// Pass the example's own seed counter to keep one deterministic
	// wobble sequence across stage-made and example-made mobjects.
	// nil uses an internal counter.
	NextSeed func() int64

	// Caption (bottom narration line) appearance. Zero values take
	// the defaults noted.
	CaptionY    float64        // default -455
	CaptionSize style.FontSize // default style.FontLarge

	// Heading (top banner) appearance.
	HeadingY    float64        // default 440
	HeadingSize style.FontSize // default style.FontHuge
	HeadingFade time.Duration  // default 400ms

	// FontFamily for captions and headings. Default style.FontHandDrawn.
	FontFamily style.FontFamily
}

// Stage threads scene + sink + camera through a story's scene
// functions and keeps the narration clock: every Play advances
// Elapsed; every caption/voice beat records a Beat and arms a target
// hold that Settle pays off.
type Stage struct {
	Scene  *scene.Scene
	Sink   scene.FrameWriter
	Camera *direction.Camera

	cfg        Config
	curCaption *mobject.Text
	curHeading *mobject.Text

	elapsed   time.Duration
	beats     []Beat
	sfxCues   []SFXCue
	chapters  []Chapter
	capStart  time.Duration
	capTarget time.Duration

	ambient func(d time.Duration) animation.Animation

	seedCtr int64
	err     error
}

// New builds a Stage. Panics if cfg.Scene is nil (programming error:
// every story needs a scene).
func New(cfg Config) *Stage {
	if cfg.Scene == nil {
		panic("storyboard: Config.Scene is required")
	}
	if cfg.CaptionY == 0 {
		cfg.CaptionY = -455
	}
	if cfg.CaptionSize == style.FontSizeUnset {
		cfg.CaptionSize = style.FontLarge
	}
	if cfg.HeadingY == 0 {
		cfg.HeadingY = 440
	}
	if cfg.HeadingSize == style.FontSizeUnset {
		cfg.HeadingSize = style.FontHuge
	}
	if cfg.HeadingFade == 0 {
		cfg.HeadingFade = 400 * time.Millisecond
	}
	if cfg.FontFamily == style.FontFamilyUnset {
		cfg.FontFamily = style.FontHandDrawn
	}
	return &Stage{
		Scene:  cfg.Scene,
		Sink:   cfg.Sink,
		Camera: cfg.Camera,
		cfg:    cfg,
	}
}

// Err returns the first render error. Play stops rendering after an
// error (the clock keeps advancing so beat bookkeeping stays sane);
// check Err once after the story runs.
func (st *Stage) Err() error { return st.err }

// Elapsed is the story clock: the summed duration of everything played.
func (st *Stage) Elapsed() time.Duration { return st.elapsed }

// Beats returns the narration beats recorded so far. Write them with
// WriteBeats for the TTS / SFX pipeline.
func (st *Stage) Beats() []Beat { return st.beats }

// Play renders one animation (unless EmitOnly, outside OnlyBeats, or a
// previous error) and advances the story clock by its duration.
func (st *Stage) Play(a animation.Animation) {
	if !st.cfg.EmitOnly && st.err == nil {
		if st.inBeatRange() {
			if _, err := st.Scene.Play(st.Sink, a); err != nil {
				st.err = fmt.Errorf("storyboard: play at %s: %w", st.elapsed, err)
			}
		} else {
			st.snapSkipped(a)
		}
	}
	st.elapsed += a.Duration()
}

func (st *Stage) inBeatRange() bool {
	if st.cfg.OnlyBeats == nil {
		return true
	}
	start, end := st.cfg.OnlyBeats[0], st.cfg.OnlyBeats[1]
	curIdx := len(st.beats) - 1
	if curIdx < 0 {
		return start <= 0
	}
	if curIdx < start {
		return false
	}
	if end >= 0 && curIdx > end {
		return false
	}
	return true
}

func (st *Stage) snapSkipped(a animation.Animation) {
	for _, t := range a.Targets() {
		if t == nil {
			continue
		}
		found := false
		for _, existing := range st.Scene.Mobjects {
			if existing == t {
				found = true
				break
			}
		}
		if !found {
			st.Scene.Add(t)
		}
	}
	a.Apply(1)
}

// Wait holds the scene still for d.
func (st *Stage) Wait(d time.Duration) { st.Play(animation.Wait(d)) }

// Settle holds the current narration beat until it has been on screen
// for its target duration — the TTS clip length from the manifest, or
// the ReadHold fallback. This is what keeps visuals paced to the voice.
//
// If an ambient factory is set (SetAmbient), the hold plays ambient(d)
// instead of a frozen frame, so the screen keeps living while the
// voice finishes the line.
func (st *Stage) Settle() {
	waited := st.elapsed - st.capStart
	if st.capTarget <= waited {
		return
	}
	d := st.capTarget - waited
	if st.ambient != nil && d >= 500*time.Millisecond {
		// Wait(d) under the Parallel guarantees the hold is at least d
		// even if the factory returns something shorter.
		st.Play(animation.Parallel(animation.Wait(d), st.ambient(d)))
		return
	}
	st.Wait(d)
}

// SetAmbient installs a factory used by Settle: instead of holding a
// still frame for the remainder of a narration beat, the stage plays
// ambient(d) — low-amplitude background motion (idle loops, drifting
// packets, a breathing focal node) so the frame never freezes while
// the voice is still talking. The factory should size its animation to
// roughly d (longer overruns the beat). Clear() resets it; pass nil to
// disable. Factories run in EmitOnly mode too — keep them cheap and
// side-effect-tolerant.
func (st *Stage) SetAmbient(f func(d time.Duration) animation.Animation) { st.ambient = f }

// Hold settles the caption shown (in a Parallel) just before it. The
// string argument is ignored — it lets call sites read as
// Hold("the line being held"), documenting which beat is paying off.
func (st *Stage) Hold(string) { st.Settle() }

// Caption records a narration beat and returns the animation that
// swaps the bottom caption line to text (previous line fades out
// first — centered captions of different lengths overlap badly if
// cross-faded at the same y). Use directly inside a Parallel with
// Hold, or via Say/SayOver.
func (st *Stage) Caption(text string, col color.Color, fade time.Duration) animation.Animation {
	st.recordBeat(text)
	nt := st.mkText(text, 0, st.cfg.CaptionY, st.cfg.CaptionSize, col)
	st.Scene.Add(nt)
	if st.curCaption != nil {
		prev := st.curCaption
		st.curCaption = nt
		return animation.Parallel(
			animation.FadeOut(prev, 140*time.Millisecond),
			animation.Sequence(animation.Wait(150*time.Millisecond), animation.FadeIn(nt, fade)),
		)
	}
	st.curCaption = nt
	return animation.FadeIn(nt, fade)
}

// Say shows a narration line at the bottom and holds it for its beat
// duration.
func (st *Stage) Say(text string, col color.Color) {
	st.Play(st.Caption(text, col, 350*time.Millisecond))
	st.Settle()
}

// SayOver is Say with motion playing under the caption.
func (st *Stage) SayOver(text string, col color.Color, under ...animation.Animation) {
	all := append([]animation.Animation{st.Caption(text, col, 350*time.Millisecond)}, under...)
	st.Play(animation.Parallel(all...))
	st.Settle()
}

// VoiceBeat records a narration beat with NO on-screen caption and
// holds for its duration.
func (st *Stage) VoiceBeat(text string) {
	st.recordBeat(text)
	st.Settle()
}

// VoiceOver is VoiceBeat with motion playing under the narration.
func (st *Stage) VoiceOver(text string, under ...animation.Animation) {
	st.recordBeat(text)
	if len(under) > 0 {
		st.Play(animation.Parallel(under...))
	}
	st.Settle()
}

// recordBeat appends a Beat at the current clock and arms its target
// hold (manifest duration if available, ReadHold otherwise).
func (st *Stage) recordBeat(text string) {
	idx := len(st.beats)
	d := ReadHold(text)
	if idx < len(st.cfg.Manifest) {
		d = time.Duration(st.cfg.Manifest[idx] * float64(time.Second))
	}
	st.beats = append(st.beats, Beat{Idx: idx, Text: text, T: st.elapsed.Seconds()})
	st.capStart = st.elapsed
	st.capTarget = d
}

// ShowHeading returns the animation that fades a top heading in (and
// the previous one out).
func (st *Stage) ShowHeading(text string, col color.Color) animation.Animation {
	nt := st.mkText(text, 0, st.cfg.HeadingY, st.cfg.HeadingSize, col)
	st.Scene.Add(nt)
	anims := []animation.Animation{animation.FadeIn(nt, st.cfg.HeadingFade)}
	if st.curHeading != nil {
		anims = append(anims, animation.FadeOut(st.curHeading, st.cfg.HeadingFade))
	}
	st.curHeading = nt
	return animation.Parallel(anims...)
}

// Clear resets the stage between scenes: empties the mobject list,
// re-creates the Background (if configured), recenters the camera,
// and forgets the current caption/heading.
func (st *Stage) Clear() {
	st.Scene.Mobjects = st.Scene.Mobjects[:0]
	if st.cfg.Background != nil {
		st.Scene.Add(st.cfg.Background())
	}
	if st.Camera != nil {
		st.Camera.Cx, st.Camera.Cy, st.Camera.Zoom = 0, 0, 1
	}
	st.curCaption = nil
	st.curHeading = nil
	st.ambient = nil // ambient closures reference cleared mobjects
}

// Prune rebuilds the scene's mobject list to the background + current
// heading + current caption + the named keepers, dropping transient
// particles/callouts. Use Flat to splice in groups.
func (st *Stage) Prune(keep ...mobject.Mobject) {
	keepSet := make(map[mobject.Mobject]bool, len(keep))
	for _, m := range keep {
		keepSet[m] = true
	}
	var out []mobject.Mobject
	rest := st.Scene.Mobjects
	if st.cfg.Background != nil && len(rest) > 0 {
		out = append(out, rest[0]) // background stays first
		rest = rest[1:]
	}
	for _, m := range rest {
		if keepSet[m] || m == st.curHeading || m == st.curCaption {
			out = append(out, m)
		}
	}
	st.Scene.Mobjects = out
}

// mkText builds a caption/heading text mobject in the stage's font,
// starting invisible (animations fade it in).
func (st *Stage) mkText(s string, x, y float64, size style.FontSize, col color.Color) *mobject.Text {
	t := mobject.NewText(st.nextSeed(), s).MoveTo(x, y)
	t.SetStyle(style.Style{
		FontFamily:  st.cfg.FontFamily,
		FontSize:    size,
		StrokeColor: col,
		FillColor:   col,
		Opacity:     style.PFloat(0),
	})
	return t
}

func (st *Stage) nextSeed() int64 {
	if st.cfg.NextSeed != nil {
		return st.cfg.NextSeed()
	}
	st.seedCtr++
	return st.seedCtr
}

// ReadHold is a comfortable on-screen reading time for a narration
// line — the pacing fallback when no manifest/TTS durations exist yet.
func ReadHold(text string) time.Duration {
	const ms = time.Millisecond
	d := time.Duration(len(text))*52*ms + 700*ms
	if d < 1500*ms {
		d = 1500 * ms
	}
	if d > 4500*ms {
		d = 4500 * ms
	}
	return d
}

// Flat concatenates groups of mobjects (e.g. several nodes' parts)
// for Prune.
func Flat(groups ...[]mobject.Mobject) []mobject.Mobject {
	var out []mobject.Mobject
	for _, g := range groups {
		out = append(out, g...)
	}
	return out
}

// LoadManifest reads a JSON array of per-beat durations in seconds
// (the audio pipeline's manifest format). An empty path returns nil —
// beats fall back to ReadHold pacing.
func LoadManifest(path string) ([]float64, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("storyboard: manifest: %w", err)
	}
	var durs []float64
	if err := json.Unmarshal(data, &durs); err != nil {
		return nil, fmt.Errorf("storyboard: manifest parse: %w", err)
	}
	return durs, nil
}

// WriteBeats writes beats as indented JSON — the script/sfx format the
// audio pipeline consumes.
func WriteBeats(path string, beats []Beat) error {
	data, err := json.MarshalIndent(beats, "", "  ")
	if err != nil {
		return fmt.Errorf("storyboard: marshal beats: %w", err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("storyboard: write beats: %w", err)
	}
	return nil
}
