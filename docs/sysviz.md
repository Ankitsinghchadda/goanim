# sysviz: system design videos

`mobjects/sysviz` draws the pictures a system design explainer needs and
animates them changing. Call `sysviz.Setup(scene)` once for the palette,
then position components in scene units (origin at the center, y up).

Every component has `MoveTo`, `WithScale` and `WithZ`, works with the
generic animations (`FadeIn`, `PopIn`, `MoveTo`, ...), and can be an end
of a `Link`. Methods taking a duration return an `animation.Animation`.
They read their starting value when they first run, so they chain in a
`Sequence`.

## Components

| Topic | Constructors | Animate with |
|---|---|---|
| Titles and labels | `NewTitleAt`, `NewChip`, `NewIcon`, `NewSlot` | generic animations |
| Machines | `NewServer`, `NewDatabase`, `NewLoadBalancer`, `NewService` | `StatusTo`, `CPUTo`, `LoadTo`, `ReplicasTo`, `CrownTo`, `BadgeIn`, `Activity`, `Spin` |
| Traffic | `NewLink` | `Flow`, `Send`, `Return`, `GlowTo`, `CutTo` |
| Client | `NewPhone` with `AppRow`s | `Press`, `CountTo`, `ToastIn`, `ToastOut`, `GrayTo`, `SignalTo` |
| Metrics | `NewLatencyDial`, `NewRateDial` | `animation.CountTo`, `Remember` |
| Data | `NewStore`, `NewTable`, `NewQueue` | `Put`, `Evict`, `ActivateRow`; `Insert`, `Update`, `Remove`; `CountTo`, `Advance` |
| Protection | `NewGate`, `NewTokenBucket`, `NewBreaker`, `NewRequestSlots` | `OpenTo`, `TokensTo`, `UsedTo` |
| People | `NewPerson`, `NewBot`, `NewCrowd`, `NewSwarm` | `React`, `WalkTo`; `AngryTo`, `Hammer`; `CountTo`, `UpsetTo` |
| Geography | `NewWorldMap`, then `Pin(lat, lon)` | `Ping` |
| Summary | `NewWhiteboard` | `AskAnim`, `AnswerAnim` |

Code panels come from `mobjects/code`: use `LangPseudo` with
`ThemeCharcoal`, `HighlightAnim` for amber bars and `StrikeAnim` to
cross lines out.

## Board: one diagram for the whole video

```go
b := sysviz.NewBoard(s)
b.Reserve("cache", 700, -300, 320, 200) // dashed, empty: a promise

s.Play(enc, b.Place("cache", cache, 500*time.Millisecond))
s.Play(enc, b.Connect("web-cache", "web", "cache", 400*time.Millisecond))
b.Link("web-cache").WithTraffic(3, sysviz.Teal)
s.Play(enc, b.Link("web-cache").Flow(2, 2*time.Second))
s.Play(enc, b.Spotlight(400*time.Millisecond, "cache", "web-cache"))
s.Play(enc, b.Spotlight(400*time.Millisecond)) // everything back
```

`Region` returns the bounds of named items for a camera move.

## Characters

A `Person` is drawn from a `Look`. Define one per recurring character
and reuse it:

```go
var Priya = sysviz.Look{Skin: ..., HairColor: ..., Shirt: sysviz.Teal, Pants: ..., Hair: sysviz.HairBun}

p := sysviz.NewPerson(7, "Priya", Priya)
s.Play(enc, p.WalkTo(-200, 0, time.Second))
s.Play(enc, p.React(sysviz.Shocked, sysviz.Cheering, 400*time.Millisecond))
```

## Example

[`examples/sysviz_showcase`](../examples/sysviz_showcase) renders nine
chapter frames, and `-video` renders a 14-second animated story.
