package code

import (
	"image/color"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// LineRange is a 1-indexed inclusive span of code lines.
type LineRange struct{ Start, End int }

// Line selects one 1-indexed line.
func Line(n int) LineRange { return LineRange{n, n} }

// Lines selects an inclusive 1-indexed span.
func Lines(start, end int) LineRange {
	if end < start {
		start, end = end, start
	}
	return LineRange{start, end}
}

// lineMark is the per-line decoration state. Weights run 0..1 so any
// change of marks can crossfade.
type lineMark struct {
	highlight float64
	strike    float64
}

func (cb *CodeBlock) mark(i int) lineMark {
	if i < 0 || i >= len(cb.marks) {
		return lineMark{}
	}
	return cb.marks[i]
}

func (cb *CodeBlock) growMarks() {
	for len(cb.marks) < len(cb.lines) {
		cb.marks = append(cb.marks, lineMark{})
	}
}

func rangesWeight(ranges []LineRange, line int) float64 {
	for _, r := range ranges {
		if line >= r.Start && line <= r.End {
			return 1
		}
	}
	return 0
}

// SetHighlights bands any number of separate line ranges and dims every
// other line; call it with no ranges to clear. Unlike SetFocusLines,
// which slides one band, highlights may be disjoint.
func (cb *CodeBlock) SetHighlights(ranges ...LineRange) {
	cb.growMarks()
	for i := range cb.marks {
		cb.marks[i].highlight = rangesWeight(ranges, i+1)
	}
}

// HighlightAnim crossfades from the current highlights to ranges.
func (cb *CodeBlock) HighlightAnim(dur time.Duration, ranges ...LineRange) animation.Animation {
	return &markAnim{cb: cb, dur: dur, ranges: ranges, field: func(m *lineMark) *float64 { return &m.highlight }}
}

// SetStrikes crosses out the given ranges and restores every other
// line; call it with no ranges to clear.
func (cb *CodeBlock) SetStrikes(ranges ...LineRange) {
	cb.growMarks()
	for i := range cb.marks {
		cb.marks[i].strike = rangesWeight(ranges, i+1)
	}
}

// StrikeAnim draws strike-through lines across ranges left to right, and
// un-draws them from lines no longer listed.
func (cb *CodeBlock) StrikeAnim(dur time.Duration, ranges ...LineRange) animation.Animation {
	return &markAnim{cb: cb, dur: dur, ranges: ranges, field: func(m *lineMark) *float64 { return &m.strike }}
}

type markAnim struct {
	cb     *CodeBlock
	dur    time.Duration
	ranges []LineRange
	field  func(*lineMark) *float64
	from   []float64
}

func (a *markAnim) Apply(t float64) {
	a.cb.growMarks()
	if a.from == nil {
		a.from = make([]float64, len(a.cb.marks))
		for i := range a.cb.marks {
			a.from[i] = *a.field(&a.cb.marks[i])
		}
	}
	p := easing.InOutCubic(clampRange(t, 0, 1))
	for i := range a.cb.marks {
		from := 0.0
		if i < len(a.from) {
			from = a.from[i]
		}
		*a.field(&a.cb.marks[i]) = from + (rangesWeight(a.ranges, i+1)-from)*p
	}
}
func (a *markAnim) Duration() time.Duration    { return a.dur }
func (a *markAnim) Targets() []mobject.Mobject { return []mobject.Mobject{a.cb} }

// highlightDim returns how strongly unmarked lines are dimmed (0..1).
func (cb *CodeBlock) highlightDim() float64 {
	m := 0.0
	for _, k := range cb.marks {
		if k.highlight > m {
			m = k.highlight
		}
	}
	return m
}

// carryMarks moves line marks across a diff so a kept line stays marked
// at its new index.
func carryMarks(marks []lineMark, ops []diffOp, n int) []lineMark {
	if len(marks) == 0 {
		return nil
	}
	out := make([]lineMark, n)
	for _, op := range ops {
		if op.kind == 0 && op.oldIdx < len(marks) {
			out[op.newIdx] = marks[op.oldIdx]
		}
	}
	return out
}

func (cb *CodeBlock) focusBarColor() color.Color {
	if cb.theme.FocusBar != nil {
		return cb.theme.FocusBar
	}
	return color.RGBA{0x22, 0xD3, 0xEE, 0xFF}
}

func (cb *CodeBlock) drawHighlightBand(r render.Renderer, x0, y, w, lineH, op float64) {
	s := cb.scale
	r.DrawPath(geometry.RectanglePath(x0+3*s, y-lineH*0.5, w-6*s, lineH, 0), render.PathStyle{
		Fill: style.ApplyOpacity(cb.theme.FocusLineBg, op*0.88),
	})
	r.DrawPath(geometry.LinePath(geometry.Pt(x0+4*s, y-lineH*0.5), geometry.Pt(x0+4*s, y+lineH*0.5)), render.PathStyle{
		Stroke:      style.ApplyOpacity(cb.focusBarColor(), op),
		StrokeWidth: 4 * s,
	})
}

// drawStrike crosses out line text starting at x, progress 0..1.
func (cb *CodeBlock) drawStrike(r render.Renderer, face render.FontFace, line string, x, y, fpx, progress, op float64) {
	indent := 0
	for indent < len(line) && line[indent] == ' ' {
		indent++
	}
	if indent == len(line) || progress <= 0 {
		return
	}
	pre, _ := render.MeasureText(face, line[:indent], fpx)
	full, ok := render.MeasureText(face, line, fpx)
	if !ok {
		return
	}
	x0, x1 := x+pre-0.1*fpx, x+full+0.1*fpx
	r.DrawPath(geometry.LinePath(geometry.Pt(x0, y), geometry.Pt(x0+(x1-x0)*progress, y)), render.PathStyle{
		Stroke:      style.ApplyOpacity(cb.theme.Colors[TokPlain], op*0.8),
		StrokeWidth: 0.05 * fpx,
	})
}

// drawFlatChrome is the restrained editor header used by Flat themes:
// three grey dots and a monospace tab with an accent line on top.
func (cb *CodeBlock) drawFlatChrome(r render.Renderer, face render.FontFace, x0, w, chromeH, op float64) {
	s := cb.scale
	_, h, _, _, _, _ := cb.metrics(face)
	top := cb.cy + h/2
	y := top - chromeH
	mid := top - chromeH/2
	rad := cb.cornerRadius * s
	bar := geometry.NewPath().MoveTo(x0, y).LineTo(x0, top-rad).
		CurveTo(x0, top-rad*0.45, x0+rad*0.45, top, x0+rad, top).
		LineTo(x0+w-rad, top).
		CurveTo(x0+w-rad*0.45, top, x0+w, top-rad*0.45, x0+w, top-rad).
		LineTo(x0+w, y).Close()
	r.DrawPath(bar, render.PathStyle{Fill: style.ApplyOpacity(cb.theme.ChromeBg, op)})
	for i := 0; i < 3; i++ {
		r.DrawPath(geometry.EllipsePath(x0+(20+float64(i)*15)*s, mid, 4*s, 4*s), render.PathStyle{
			Fill: style.ApplyOpacity(cb.theme.LineNumColor, op*0.7),
		})
	}
	if cb.title == "" {
		return
	}
	size := cb.fontSize * 0.92 * s
	tw, _ := render.MeasureTextBold(face, cb.title, size, true)
	tx := x0 + 72*s
	r.DrawPath(geometry.RectanglePath(tx, y, tw+40*s, chromeH, 0), render.PathStyle{Fill: style.ApplyOpacity(cb.theme.Background, op)})
	r.DrawPath(geometry.LinePath(geometry.Pt(tx, top-2.5*s), geometry.Pt(tx+tw+40*s, top-2.5*s)), render.PathStyle{
		Stroke: style.ApplyOpacity(cb.focusBarColor(), op), StrokeWidth: 3 * s,
	})
	r.DrawText(cb.title, tx+20*s, mid, render.TextStyle{
		Face: face, Size: size, Bold: true, Color: style.ApplyOpacity(cb.theme.TitleColor, op),
		Align: render.AlignLeft, Baseline: render.BaselineMiddle,
	})
}

// ThemeCharcoal is a flat, low-glare theme for the sysviz look: charcoal
// panel, amber highlight bar, muted token colors.
var ThemeCharcoal = Theme{
	Name:          "Charcoal",
	Flat:          true,
	Background:    color.RGBA{0x1D, 0x24, 0x25, 0xFF},
	ChromeBg:      color.RGBA{0x2A, 0x2D, 0x31, 0xFF},
	Border:        color.RGBA{0x40, 0x45, 0x47, 0xFF},
	LineNumColor:  color.RGBA{0x77, 0x7B, 0x7D, 0xFF},
	FocusLineBg:   color.RGBA{0x4A, 0x39, 0x1C, 0xFF},
	FocusBar:      color.RGBA{0xE2, 0xAE, 0x4A, 0xFF},
	AddedLineBg:   color.NRGBA{0x3E, 0x6B, 0x45, 0x99},
	RemovedLineBg: color.NRGBA{0x7A, 0x3A, 0x33, 0x99},
	TitleColor:    color.RGBA{0xE8, 0xE6, 0xE1, 0xFF},
	Colors: map[TokenKind]color.Color{
		TokPlain:    color.RGBA{0xE8, 0xE6, 0xE1, 0xFF},
		TokKeyword:  color.RGBA{0xB3, 0x9C, 0xE6, 0xFF},
		TokType:     color.RGBA{0x6C, 0xB8, 0xAC, 0xFF},
		TokString:   color.RGBA{0x92, 0xC9, 0x8A, 0xFF},
		TokNumber:   color.RGBA{0xE8, 0xA8, 0x7C, 0xFF},
		TokComment:  color.RGBA{0xE2, 0xAE, 0x4A, 0xFF},
		TokFunc:     color.RGBA{0xE2, 0xAE, 0x4A, 0xFF},
		TokOperator: color.RGBA{0x8F, 0xB2, 0xE8, 0xFF},
		TokPunct:    color.RGBA{0xC4, 0xC2, 0xBD, 0xFF},
	},
}
