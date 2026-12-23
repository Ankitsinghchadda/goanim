package code

import (
	"image/color"
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// LineKind colors and styles a line inside TerminalBlock.
type LineKind uint8

const (
	LineCommand LineKind = iota // prefixed with shell prompt, types in during RevealLinesAnim
	LineOutput                  // muted neutral stdout
	LineSuccess                 // green success status
	LineError                   // red error status
	LineWarn                    // amber warning status
)

// TerminalLine is one entry displayed inside TerminalBlock.
type TerminalLine struct {
	Kind LineKind
	Text string
}

// TerminalBlock renders a dark terminal/CLI window with color-coded log lines
// and sequential line/typing reveal animation.
type TerminalBlock struct {
	seed         int64
	title        string
	prompt       string
	lines        []TerminalLine
	cx, cy       float64
	width        float64
	fontSize     float64
	padding      float64
	cornerRadius float64
	zIndex       int
	visibleLines int
	lastTypeFrac float64 // fraction of last visible LineCommand typed [0, 1]
	reveal       float64
	scale        float64
	style        style.Style
}

// NewTerminalBlock constructs a terminal window centered at (0, 0) showing all lines.
func NewTerminalBlock(seed int64, title string, lines ...TerminalLine) *TerminalBlock {
	return &TerminalBlock{
		seed:         seed,
		title:        title,
		prompt:       "$ ",
		lines:        append([]TerminalLine(nil), lines...),
		width:        620,
		fontSize:     44,
		padding:      24,
		cornerRadius: 16,
		visibleLines: len(lines),
		lastTypeFrac: 1,
		reveal:       1,
		scale:        1,
	}
}

func (tb *TerminalBlock) MoveTo(x, y float64) *TerminalBlock     { tb.cx, tb.cy = x, y; return tb }
func (tb *TerminalBlock) SetPosition(x, y float64)               { tb.cx, tb.cy = x, y }
func (tb *TerminalBlock) Position() (float64, float64)           { return tb.cx, tb.cy }
func (tb *TerminalBlock) WithPrompt(p string) *TerminalBlock     { tb.prompt = p; return tb }
func (tb *TerminalBlock) WithWidth(w float64) *TerminalBlock     { tb.width = w; return tb }
func (tb *TerminalBlock) WithFontSize(px float64) *TerminalBlock { tb.fontSize = px; return tb }
func (tb *TerminalBlock) WithZIndex(z int) *TerminalBlock        { tb.zIndex = z; return tb }
func (tb *TerminalBlock) ZIndex() int                            { return tb.zIndex }
func (tb *TerminalBlock) Children() []mobject.Mobject            { return nil }
func (tb *TerminalBlock) Seed() int64                            { return tb.seed }
func (tb *TerminalBlock) Style() *style.Style                    { return &tb.style }
func (tb *TerminalBlock) SetStyle(s style.Style)                 { tb.style = s }
func (tb *TerminalBlock) SetVisibleLines(n int) {
	if n < 0 {
		n = 0
	}
	if n > len(tb.lines) {
		n = len(tb.lines)
	}
	tb.visibleLines = n
	tb.lastTypeFrac = 1
}
func (tb *TerminalBlock) SetTypeFraction(f float64) {
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	tb.lastTypeFrac = f
}
func (tb *TerminalBlock) SetReveal(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	tb.reveal = v
}
func (tb *TerminalBlock) Reveal() float64 { return tb.reveal }
func (tb *TerminalBlock) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	tb.scale = s
}
func (tb *TerminalBlock) VisualScale() float64 { return tb.scale }

func (tb *TerminalBlock) effScale() float64 {
	if tb.scale <= 0 {
		return 1
	}
	return tb.scale
}

func (tb *TerminalBlock) Bounds() geometry.Rect {
	s := tb.effScale()
	fpx := tb.fontSize * s
	lineH := fpx * 0.85
	chromeH := math.Max(40*s, lineH*1.1)
	n := len(tb.lines)
	if n < 1 {
		n = 1
	}
	h := chromeH + float64(n)*lineH + 2*tb.padding*s
	return geometry.RectFromCenter(geometry.Pt(tb.cx, tb.cy), tb.width*s, h)
}

// RevealLinesAnim sequentially reveals lines from 0 to len(lines), typing out
// LineCommand entries cleanly.
func (tb *TerminalBlock) RevealLinesAnim(dur time.Duration) animation.Animation {
	tb.SetVisibleLines(0)
	return &termRevealAnim{tb: tb, dur: dur}
}

type termRevealAnim struct {
	tb  *TerminalBlock
	dur time.Duration
}

func (a *termRevealAnim) Apply(t float64) {
	n := len(a.tb.lines)
	if n == 0 {
		return
	}
	if t <= 0 {
		a.tb.SetVisibleLines(0)
		return
	}
	if t >= 1 {
		a.tb.SetVisibleLines(n)
		return
	}
	pos := t * float64(n)
	vis := int(math.Floor(pos)) + 1
	if vis > n {
		vis = n
	}
	a.tb.visibleLines = vis
	a.tb.lastTypeFrac = pos - math.Floor(pos)
	if a.tb.lines[vis-1].Kind != LineCommand {
		a.tb.lastTypeFrac = 1
	}
}
func (a *termRevealAnim) Duration() time.Duration    { return a.dur }
func (a *termRevealAnim) Targets() []mobject.Mobject { return []mobject.Mobject{a.tb} }

func (tb *TerminalBlock) Render(r render.Renderer, ctx style.Context) {
	if tb.reveal <= 0 || tb.scale <= 0 {
		return
	}
	eff := ctx.Resolve(tb.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * tb.reveal
	if op <= 0 {
		return
	}

	face := ctx.Fonts[style.FontMono]
	if face == nil {
		face = render.DefaultMono()
	}
	titleFace := ctx.Fonts[style.FontSans]
	if titleFace == nil {
		titleFace = face
	}

	s := tb.scale
	b := tb.Bounds()
	w, h := b.Width(), b.Height()
	x0, y0 := tb.cx-w/2, tb.cy-h/2
	fpx := tb.fontSize * s
	lineH := fpx * 0.85
	chromeH := math.Max(40*s, lineH*1.1)
	pad := tb.padding * s
	rad := tb.cornerRadius * s

	// Studio glass terminal surface + squared header divider
	cardOpts := render.DefaultStudioCardOptions()
	cardOpts.CornerRadius = rad
	cardOpts.TopColor = color.RGBA{0x0D, 0x13, 0x22, 0xFF}
	cardOpts.BottomColor = color.RGBA{0x06, 0x0A, 0x12, 0xFF}
	cardOpts.BorderColor = color.RGBA{0x33, 0x41, 0x55, 0xFF}
	cardOpts.BorderWidth = 1.6 * s
	cardOpts.AccentColor = color.RGBA{0x4A, 0xDE, 0x80, 0xFF}
	cardOpts.AccentAlpha = 0.08
	cardOpts.Opacity = op
	render.DrawStudioCard(r, b, cardOpts)

	// Chrome bar (squared bottom seam) + subtle divider
	topBarY := tb.cy + h/2 - chromeH
	r.DrawPath(geometry.RectanglePath(x0, topBarY, w, chromeH, rad), render.PathStyle{
		Fill: style.ApplyOpacity(color.RGBA{0x18, 0x20, 0x30, 0xFF}, op*0.85),
	})
	if sqH := math.Min(rad+2*s, chromeH*0.6); sqH > 0 {
		r.DrawPath(geometry.RectanglePath(x0+s, topBarY, w-2*s, sqH, 0), render.PathStyle{
			Fill: style.ApplyOpacity(color.RGBA{0x18, 0x20, 0x30, 0xFF}, op*0.85),
		})
	}
	r.DrawPath(geometry.LinePath(geometry.Pt(x0+2*s, topBarY), geometry.Pt(x0+w-2*s, topBarY)), render.PathStyle{
		Stroke:      style.ApplyOpacity(color.RGBA{0x33, 0x41, 0x55, 0xFF}, op*0.8),
		StrokeWidth: 1.2 * s,
	})
	title := tb.title
	if title == "" {
		title = "terminal"
	}
	r.DrawText(title, tb.cx, tb.cy+h/2-chromeH/2, render.TextStyle{
		Face:     titleFace,
		Size:     math.Max(fpx*0.78, 34*s),
		Color:    style.ApplyOpacity(color.RGBA{0x94, 0xA3, 0xB8, 0xFF}, op),
		Bold:     true,
		Align:    render.AlignCenter,
		Baseline: render.BaselineMiddle,
	})

	innerClip := geometry.Rect{
		Min: geometry.Pt(x0+6*s, y0+4*s),
		Max: geometry.Pt(x0+w-6*s, tb.cy+h/2-chromeH),
	}
	r.PushClip(innerClip, false)
	defer r.PopClip()

	topY := tb.cy + h/2 - chromeH - pad
	startX := x0 + pad
	for i := 0; i < tb.visibleLines && i < len(tb.lines); i++ {
		ln := tb.lines[i]
		ly := topY - (float64(i)+0.5)*lineH
		txt := ln.Text
		if i == tb.visibleLines-1 && ln.Kind == LineCommand && tb.lastTypeFrac < 1 {
			runes := []rune(txt)
			k := int(math.Ceil(tb.lastTypeFrac * float64(len(runes))))
			if k < 0 {
				k = 0
			}
			if k > len(runes) {
				k = len(runes)
			}
			txt = string(runes[:k])
		}

		curX := startX
		if ln.Kind == LineCommand {
			r.DrawText(tb.prompt, curX, ly, render.TextStyle{
				Face:     face,
				Size:     fpx,
				Color:    style.ApplyOpacity(color.RGBA{0x22, 0xD3, 0xEE, 0xFF}, op),
				Bold:     true,
				Align:    render.AlignLeft,
				Baseline: render.BaselineMiddle,
			})
			if pw, ok := render.MeasureTextBold(face, tb.prompt, fpx, true); ok {
				curX += pw
			} else {
				curX += float64(len(tb.prompt)) * fpx * 0.30
			}
		}

		var col color.Color
		switch ln.Kind {
		case LineCommand:
			col = color.RGBA{0xF8, 0xFA, 0xFC, 0xFF}
		case LineSuccess:
			col = color.RGBA{0x4A, 0xDE, 0x80, 0xFF}
		case LineError:
			col = color.RGBA{0xF8, 0x71, 0x71, 0xFF}
		case LineWarn:
			col = color.RGBA{0xFB, 0xBF, 0x24, 0xFF}
		default:
			col = color.RGBA{0x94, 0xA3, 0xB8, 0xFF}
		}
		r.DrawText(txt, curX, ly, render.TextStyle{
			Face:     face,
			Size:     fpx,
			Color:    style.ApplyOpacity(col, op),
			Align:    render.AlignLeft,
			Baseline: render.BaselineMiddle,
		})
	}
}
