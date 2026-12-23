# Storyboard: authoring narrated videos

The `storyboard` package is the authoring layer for narrated explainer
videos. It owns what every story example used to copy-paste (~200
lines each): the Stage that threads scene + sink + camera, the bottom
caption line, the top heading, narration beats with voice-paced holds,
and the JSON formats the TTS pipeline consumes. It also brings the
audio side into Go: measuring TTS clips, building the master narration
track, and muxing it into the video.

## Writing a story

```go
manifest, _ := storyboard.LoadManifest(*manifestPath) // or MeasureClips
st := storyboard.New(storyboard.Config{
    Scene:    s,
    Sink:     enc,           // the VideoEncoder (it is a FrameWriter)
    Camera:   cam,
    Manifest: manifest,      // nil → ReadHold pacing (no audio yet)
    EmitOnly: *emitScript != "",
    NextSeed: nextSeed,      // share the example's seed counter
    Background: func() mobject.Mobject { // recreated by Clear()
        return gridbg.New(nextSeed(), W, H).WithSpacing(80)
    },
})

st.Clear()                                   // fresh grid + neutral camera
st.Play(st.ShowHeading("The Cache", white))  // top banner
st.Say("Reading from RAM is 1000× faster.", capColor)
st.SayOver("Watch the packet.", capColor,    // caption + motion under it
    animation.MoveAlong(pkt, path, 2*sec))
st.VoiceOver("No caption for this beat.",    // voice-only beat
    animation.FadeIn(diagram, 500*ms))
st.Play(animation.Parallel(                  // manual form:
    st.Caption("Composed beat.", capColor, 350*ms),
    animation.PopIn(box, 400*ms)))
st.Hold("Composed beat.")                    // settle that beat
st.Prune(keepers...)                         // drop transient mobjects
must(st.Err(), "render")                     // first Play error, if any
```

Pacing model: every caption / voice beat records a `Beat` (index,
text, start time) and arms a target hold — the TTS clip duration from
`Config.Manifest`, or a reading-speed fallback (`ReadHold`). `Settle`
(called by Say/SayOver/VoiceBeat/VoiceOver, or via `Hold`) waits out
the remainder, so visuals stay locked to the voice.

## The audio pipeline

```
go run ./examples/mystory -emitscript audio/mystory_script.json
    │  (storyboard.WriteBeats — beat text for the TTS step)
    ▼
python3 audio/<story>_narrate.py      # TTS → audio/clips_mystory/NNN.wav
    ▼
go run ./examples/mystory -clips audio/clips_mystory -out video.mp4
    │  storyboard.MeasureClips  → per-beat durations (clip + breath pad)
    │  render                   → video.mp4 (paced to the voice)
    │  storyboard.BuildNarrationWAV → clips laid out at beat times
    │  render.MuxAudio          → video_audio.mp4
    ▼
done — video and narration in sync, one command
```

The old 4-step Python flow (emit → TTS → re-render → mux) still works
unchanged — the JSON schemas are identical. The Go path just collapses
steps 3–4 (and the manifest JSON round-trip) into the render run.
Beats whose clip doesn't exist yet get silence and a warning listing
the indices to re-synthesize.

For encodes where the audio track already exists up front, set
`render.VideoOptions.AudioFile` and skip the separate mux entirely.

## What stays in example code

Story-specific look and content: colors, node/arrow builders, scene
functions, grid spacing, and any text helpers beyond captions and
headings. Caption/heading position, size, and fade are configurable
via `Config` (defaults match the existing story videos: caption at
y=-455 FontLarge, heading at y=440 FontHuge).
