# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

While the major version is `0`, the public API may change between
minor versions. The library will commit to backwards-compatible
minor releases starting at `v1.0.0`.

## [Unreleased]

## [0.2.0] — 2026-12-23

### Added

- **`mobjects/sysviz`** — a kit for long-form system design videos:
  servers, databases and load balancers with live state, a phone with an
  app screen, dials, traffic links, stores, tables, queues, a rate-limit
  gate, token bucket, circuit breaker, characters, crowds, a world map,
  a whiteboard, 26 pictograms, and `Board`, a persistent canvas with
  slots, links and spotlight. See docs/sysviz.md.
- **Code panel marks** — several highlighted ranges at once
  (`SetHighlights`, `HighlightAnim`), crossed-out lines (`SetStrikes`,
  `StrikeAnim`), a `LangPseudo` lexer and the flat `ThemeCharcoal`.
- `systemdesign.Arrow.Path`, `animation.FollowPath` and
  `cs.NewPacketStreamAlong` — packets can follow curved and routed
  arrows.
- `render.Scaled` and `render.Fade` renderer wrappers, and
  `render.Serif` (Latin Modern Roman) with `style.FontSerif`.
- **`rig.Yeet`** — the canonical hand-throw gag as one reusable
  animation: swoop in, grip the target, pluck, windup, fling offscreen
  (release at 55% of the whip, optional `OnRelease` hook for
  `Camera.Shake`), hand exits frame. Works on anything positionable +
  revealable; throws left or right (choreography mirrors
  automatically). Extracted from examples/sysdesign_throwhand.
- **Morphable systemdesign mobjects** — Client, Server and Database
  implement `mobject.Outliner` (Database contributes its cylinder
  silhouette), so `animation.Morph(server, db, …)` works on domain
  shapes. Demo: examples/yeet_morph_demo.
- **Shape morphing** — `animation.Morph(from, to, dur)` transforms one
  shape into another by interpolating their outlines point-wise
  (subpath pairing, winding + start-point alignment, centroid collapse
  for mismatched subpath counts) while cross-fading stroke/fill.
  Rectangle, Ellipse and Line implement the new `mobject.Outliner`;
  domain mobjects can opt in via `OutlinePath()`.
- **Typewriter text** — `animation.TypeOn(text, dur)` reveals
  characters progressively with a fixed anchor (the full string is
  measured via the new `render.MeasureText`, so centered text doesn't
  slide while typing).
- **Impact primitives** — `animation.Shake` (decaying jitter, exact
  restore), `animation.Pulse` (attention beat), `animation.ThrowTo`
  (ballistic arc — constant horizontal speed + parabolic lift), and
  `Camera.Shake` for whole-frame impacts.

### Fixed

- Scaling an icon now scales its inner details, not just its outline.
- `icons.NewServer` no longer draws its rack lines over the label.
- **Alpha-faded colors no longer hue-shift.** `style.ApplyOpacity`
  scaled only the alpha of premultiplied colors, producing invalid
  RGBA (channels > alpha) that corrupted the blend — a 50%-alpha red
  rendered gray. All four channels now scale; every fade keeps its
  hue. The binary fill pop during DrawOn (a workaround for this bug)
  is now a smooth fill fade-in from reveal 0.35.
- Camera moves (`ZoomTo`/`PanTo`/`Reset`) capture their start viewport
  at first Apply instead of construction, so they chain correctly in a
  Sequence; `PanTo` holds whatever zoom is active when the pan begins.

- **`storyboard` package** — the authoring layer for narrated videos,
  extracted from the (byte-identical) `stage`/`captioner` helpers every
  story example duplicated: `Stage` with Say/SayOver/VoiceBeat/VoiceOver/
  Caption/ShowHeading/Clear/Prune and voice-paced `Settle`, narration
  `Beat` JSON IO (schemas unchanged — the existing Python TTS scripts
  keep working), and configurable caption/heading/background.
  See docs/storyboard.md.
- **Narration audio in Go** — `storyboard.MeasureClips` (per-beat
  durations straight from the TTS WAVs; no manifest round-trip),
  `storyboard.BuildNarrationWAV` (master track with each clip at its
  beat time; missing clips become silence + a warning),
  `render.MuxAudio`, and `render.VideoOptions.AudioFile` (mux during
  the encode). A story now goes from clips to a narrated MP4 in one
  command: `go run ./examples/<story> -clips audio/clips_<name>`.
- `examples/caching_story` migrated to `storyboard` (~190 lines of
  boilerplate removed; `-emitscript` output verified byte-identical).

- **Parallel frame rendering** — `Scene.Play` now rasterizes frames on
  a worker pool (`Scene.RenderWorkers`, default `GOMAXPROCS`) while
  animations still apply on a single goroutine. Output is byte-identical
  to sequential rendering; set `RenderWorkers: 1` to opt out.
- **Frame memoization** — frames whose visual inputs hash equal to the
  previous frame reuse its pixels instead of re-rasterizing. Pause's
  render-once fast path now applies to ANY held-still stretch (e.g.
  narration beats).
- `render.FrameSnapshot` / `render.Snapshotter` — immutable display-list
  capture of one frame, rasterizable off-thread. Implemented by
  `CanvasRenderer`.
- `Scene.WithFrameStride(n)` — preview mode: renders every nth frame and
  writes it n times (same duration/timing, ~n× cheaper).
- `Scene.WithProgress` + `scene.StderrProgress()` — live frame counter
  with throughput for long renders.
- `render.VideoOptions.Preview()` — CRF 28 / ultrafast encode preset for
  fast iteration.

### Fixed

- `animation.Sequence` no longer clobbers a child animation when an
  earlier child targets the same property: earlier children snap to
  their end state BEFORE the active child applies, so
  `Sequence(MoveTo(box, A), MoveTo(box, B))` now animates A → B instead
  of freezing at A.
- `animation.MoveTo` / `animation.Shift` capture their start position at
  the first `Apply` (when the animation actually begins) rather than at
  construction, so chained movements compose correctly.

### Changed

- `CanvasRenderer` records strokes as pre-computed fill outlines and
  text as glyph paths (identical pixels; required for thread-safe
  parallel rasterization).

## [0.1.0] — 2026-05-24

Initial public release.

### Added — Library core (`core/`)

- `core/scene` — Scene container, frame stepper, player.
- `core/mobject` — Mobject interface, primitive shapes, Group, Text,
  attachable contract, rough-geometry cache.
- `core/animation` — Animation interface, primitives (FadeIn/Out,
  DrawOn, MoveTo, MoveAlong, PopIn, Flash, Wait, SetStyle,
  MorphStyle), combinators (Sequence, Parallel, Stagger), easing
  (incl. Spring).
- `core/render` — `CanvasRenderer` (tdewolff/canvas backend), video
  encoder piping RGB frames to ffmpeg / libx264 at crf=18. Bundled
  Excalifont and Inter fonts.
- `core/layout` — `HBox`, `VBox`, `Grid`, `Stack`, `Padding`,
  `AlignTo`. Lazy bounds-based, recursive.
- `core/direction` — Pause, Camera (Pan/Zoom/Focus/Reset/FocusAt),
  LaserPointer, Pulse, Spotlight, UnderlineOn / CircleAround /
  Callout / Caption / LabelNear / Replay. Scene patterns:
  TitleSlide, ChapterIntro, EstablishingShot, DetailFocus.
- `core/style` — Five style presets (Excalidraw, Sketchy, Crisp,
  Blueprint, Notebook), Style override system with attribute-level
  composition, Tokens, Context.
- `core/rough` — rough.js-style hand-drawn stroke engine with stable
  geometry caching.
- `core/geometry` — Point, Path, Rect, Transform.
- `core/icon` — IconBase + Attachable contract for arrow routing.

### Added — Higher-level mobjects (`mobjects/`)

- `mobjects/icons` — 39 system-design icons across compute, storage,
  network, messaging, observability, dataflow, and endpoint
  categories. Every icon ships in all three sloppiness levels.
- `mobjects/mathx` — Equation, NumberLine, Axes, Graph with pure-Go
  LaTeX rendering via `tdewolff/canvas.ParseLaTeX` (no host TeX
  installation required). Disk-cached for fast iteration.
- `mobjects/systemdesign` — Arrow (with smart routing — straight /
  orthogonal / curved), Packet, composite shapes.
- `mobjects/netgraph` — Network topology layouts.
- `mobjects/mascot` — Mascot character primitives.
- `mobjects/gridbg`, `mobjects/packet`, `mobjects/nqueens` —
  helper mobjects used by the longer-form examples.

### Added — Tooling and examples

- `cmd/bench` — End-to-end and component benchmark suite with
  comparison-vs-baseline reporting.
- `examples/` — Runnable demo programs covering single PNGs, MP4
  diagrams, multi-style choreography, the direction-layer
  walkthroughs, math reveals, and the long-form architecture
  explainers (`bgmi_*`, `gmail_synced`, `nqueens_synced`,
  `tenx_engineer`).

### Performance

- Per-frame allocations reduced ~99% from initial implementation
  (background composite via `image.Uniform` + `draw.Src`).
- Downsample filter switched to BiLinear for ~3× lower CPU vs
  CatmullRom on hand-drawn content.
- `Options.Supersample` defaults to `1` (was `2`); explicit opt-in
  for print-quality stills.
- Pause-frame caching: `direction.Pause` and nested Sequences
  rasterize once per pause and reuse the frame N times.

### Notes

- LaTeX support targets inline math; complex documents,
  `\begin{align}` blocks, and custom packages are out of scope.
- `icon.LoadSVG` is stubbed; `icon.LoadPNG` is the supported path
  for branded logos.
- The `internal/` packages are off-limits to consumers per Go's
  import rules.

[Unreleased]: https://github.com/ankitsinghchadda/goanim/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/ankitsinghchadda/goanim/compare/v0.1.1...v0.2.0
[0.1.0]: https://github.com/ankitsinghchadda/goanim/releases/tag/v0.1.0
