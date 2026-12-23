package code

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// CodeBlock renders a styled code editor card with syntax highlighting,
// optional window chrome + line numbers, line spotlighting, exact token
// bounding anchors for callouts, and Magic-Move diff animations.
type CodeBlock struct {
	seed         int64
	lang         Language
	lines        []string
	cx, cy       float64
	title        string
	theme        Theme
	fontSize     float64
	lineNumbers  bool
	chrome       bool
	padding      float64
	width        float64 // 0 = auto-fit longest line
	cornerRadius float64
	zIndex       int
	reveal       float64
	scale        float64
	style        style.Style

	// Line spotlight [focusStart, focusEnd] (1-indexed inclusive; <=0 means off)
	focusStart  int
	focusEnd    int
	focusYStart float64 // interpolated float start line (1-indexed) during FocusLinesAnim
	focusYEnd   float64 // interpolated float end line (1-indexed) during FocusLinesAnim
	dimFactor   float64 // opacity of non-focused lines when spotlight active

	// marks holds per-line highlight / strike weights (see marks.go).
	marks []lineMark

	// Active Magic-Move diff frame state (non-nil only while DiffTo plays)
	diffState *diffRenderState
}

// NewCodeBlock constructs a syntax-highlighted CodeBlock centered at (0, 0).
func NewCodeBlock(seed int64, lang Language, src string) *CodeBlock {
	raw := strings.ReplaceAll(src, "\r\n", "\n")
	raw = strings.TrimRight(raw, "\n")
	lines := strings.Split(raw, "\n")
	return &CodeBlock{
		seed:         seed,
		lang:         lang,
		lines:        lines,
		theme:        ThemeDark,
		fontSize:     48,
		lineNumbers:  true,
		chrome:       true,
		padding:      26,
		cornerRadius: 16,
		reveal:       1,
		scale:        1,
		dimFactor:    0.28,
	}
}

func (cb *CodeBlock) MoveTo(x, y float64) *CodeBlock     { cb.cx, cb.cy = x, y; return cb }
func (cb *CodeBlock) SetPosition(x, y float64)           { cb.cx, cb.cy = x, y }
func (cb *CodeBlock) Position() (float64, float64)       { return cb.cx, cb.cy }
func (cb *CodeBlock) WithTitle(t string) *CodeBlock      { cb.title = t; return cb }
func (cb *CodeBlock) WithTheme(th Theme) *CodeBlock      { cb.theme = th; return cb }
func (cb *CodeBlock) WithFontSize(px float64) *CodeBlock { cb.fontSize = px; return cb }
func (cb *CodeBlock) WithLineNumbers(b bool) *CodeBlock  { cb.lineNumbers = b; return cb }
func (cb *CodeBlock) WithChrome(b bool) *CodeBlock       { cb.chrome = b; return cb }
func (cb *CodeBlock) WithPadding(px float64) *CodeBlock  { cb.padding = px; return cb }
func (cb *CodeBlock) WithWidth(w float64) *CodeBlock     { cb.width = w; return cb }
func (cb *CodeBlock) WithZIndex(z int) *CodeBlock        { cb.zIndex = z; return cb }
func (cb *CodeBlock) ZIndex() int                        { return cb.zIndex }
func (cb *CodeBlock) Children() []mobject.Mobject        { return nil }
func (cb *CodeBlock) Seed() int64                        { return cb.seed }
func (cb *CodeBlock) Style() *style.Style                { return &cb.style }
func (cb *CodeBlock) SetStyle(s style.Style)             { cb.style = s }
func (cb *CodeBlock) WithStyle(s style.Style) *CodeBlock { cb.style = s; return cb }

func (cb *CodeBlock) SetReveal(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	cb.reveal = v
}
func (cb *CodeBlock) Reveal() float64 { return cb.reveal }

func (cb *CodeBlock) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	cb.scale = s
}
func (cb *CodeBlock) VisualScale() float64 { return cb.scale }

// SetFocusLines spotlights 1-indexed inclusive [start, end]; pass (0, 0) to clear.
func (cb *CodeBlock) SetFocusLines(start, end int) {
	if end < start && end > 0 {
		start, end = end, start
	}
	cb.focusStart = start
	cb.focusEnd = end
	cb.focusYStart = float64(start)
	cb.focusYEnd = float64(end)
	if start > 0 {
		cb.dimFactor = 0.28
	} else {
		cb.dimFactor = 1.0
	}
}

// FocusLinesAnim smoothly slides and fades the focus band to [start, end] over dur.
func (cb *CodeBlock) FocusLinesAnim(start, end int, dur time.Duration) animation.Animation {
	if end < start && end > 0 {
		start, end = end, start
	}
	return &focusLinesAnim{
		cb:      cb,
		toStart: start,
		toEnd:   end,
		dur:     dur,
		ease:    easing.InOutCubic,
	}
}

type focusLinesAnim struct {
	cb        *CodeBlock
	toStart   int
	toEnd     int
	fromDim   float64
	targetDim float64
	fromYS    float64
	fromYE    float64
	captured  bool
	dur       time.Duration
	ease      animation.EasingFunc
}

func (f *focusLinesAnim) Apply(t float64) {
	if !f.captured {
		if f.cb.focusStart <= 0 {
			f.fromDim = 1.0
			f.fromYS = float64(f.toStart)
			f.fromYE = float64(f.toEnd)
		} else {
			f.fromDim = f.cb.dimFactor
			f.fromYS = f.cb.focusYStart
			if f.fromYS <= 0 {
				f.fromYS = float64(f.cb.focusStart)
			}
			f.fromYE = f.cb.focusYEnd
			if f.fromYE <= 0 {
				f.fromYE = float64(f.cb.focusEnd)
			}
		}
		if f.toStart <= 0 {
			f.targetDim = 1.0
			f.cb.focusYStart = f.fromYS
			f.cb.focusYEnd = f.fromYE
		} else {
			f.targetDim = 0.28
			f.cb.focusStart = f.toStart
			f.cb.focusEnd = f.toEnd
		}
		f.captured = true
	}
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	p := f.ease(t)
	f.cb.dimFactor = f.fromDim + (f.targetDim-f.fromDim)*p
	if f.toStart > 0 {
		f.cb.focusYStart = f.fromYS + (float64(f.toStart)-f.fromYS)*p
		f.cb.focusYEnd = f.fromYE + (float64(f.toEnd)-f.fromYE)*p
	}
	if t >= 1 && f.toStart <= 0 {
		f.cb.focusStart = 0
		f.cb.focusEnd = 0
		f.cb.focusYStart = 0
		f.cb.focusYEnd = 0
		f.cb.dimFactor = 1.0
	}
}
func (f *focusLinesAnim) Duration() time.Duration    { return f.dur }
func (f *focusLinesAnim) Targets() []mobject.Mobject { return []mobject.Mobject{f.cb} }

func (cb *CodeBlock) metrics(face render.FontFace) (boxW, boxH, chromeH, lineH, gutterW, charW float64) {
	s := cb.scale
	if s <= 0 {
		s = 1
	}
	fpx := cb.fontSize * s
	charW = fpx * 0.30
	if face != nil {
		if w, ok := render.MeasureText(face, "M", fpx); ok && w > 0 {
			charW = w
		}
	}
	lineH = fpx * 0.85
	chromeH = 0
	if cb.chrome {
		chromeH = math.Max(42*s, lineH*1.15)
	}
	nLines := len(cb.lines)
	if cb.diffState != nil && cb.diffState.displayCount > nLines {
		nLines = cb.diffState.displayCount
	}
	if nLines < 1 {
		nLines = 1
	}
	digits := len(fmt.Sprintf("%d", len(cb.lines)))
	if digits < 2 {
		digits = 2
	}
	if cb.lineNumbers {
		gutterW = float64(digits)*charW + 22*s
	}

	pad := cb.padding * s
	if cb.width > 0 {
		boxW = cb.width * s
	} else {
		maxCols := 0
		for _, l := range cb.lines {
			if rc := len([]rune(expandTabs(l))); rc > maxCols {
				maxCols = rc
			}
		}
		if cb.diffState != nil {
			for _, dl := range cb.diffState.lines {
				if rc := len([]rune(expandTabs(dl.text))); rc > maxCols {
					maxCols = rc
				}
			}
		}
		codeW := float64(maxCols) * charW
		titleW := 0.0
		if cb.chrome && cb.title != "" {
			titleW = float64(len([]rune(cb.title)))*charW*0.95 + 140*s
		}
		boxW = math.Max(codeW+gutterW+2*pad+18*s, titleW)
		if boxW < 340*s {
			boxW = 340 * s
		}
	}
	boxH = chromeH + float64(nLines)*lineH + 2*pad
	return boxW, boxH, chromeH, lineH, gutterW, charW
}

func (cb *CodeBlock) Bounds() geometry.Rect {
	mono := cachedMonoFace()
	w, h, _, _, _, _ := cb.metrics(mono)
	return geometry.RectFromCenter(geometry.Pt(cb.cx, cb.cy), w, h)
}

// LineBounds returns the 1-indexed line's bounding box in user space.
func (cb *CodeBlock) LineBounds(lineNum int) geometry.Rect {
	if lineNum < 1 {
		lineNum = 1
	}
	if lineNum > len(cb.lines) {
		lineNum = len(cb.lines)
	}
	mono := cachedMonoFace()
	w, h, chromeH, lineH, _, _ := cb.metrics(mono)
	pad := cb.padding * cb.effScale()
	topCodeY := cb.cy + h/2 - chromeH - pad
	ly := topCodeY - (float64(lineNum-1)+0.5)*lineH
	return geometry.RectFromCenter(geometry.Pt(cb.cx, ly), w-2*pad, lineH*0.92)
}

// TokenBounds returns the user-space bounding box of the first occurrence
// of substr on 1-indexed lineNum — ideal for snapping Callout or UnderlineOn.
func (cb *CodeBlock) TokenBounds(lineNum int, substr string) geometry.Rect {
	if lineNum < 1 || lineNum > len(cb.lines) {
		return cb.Bounds()
	}
	line := expandTabs(cb.lines[lineNum-1])
	idx := strings.Index(line, substr)
	if idx < 0 {
		return cb.LineBounds(lineNum)
	}
	mono := cachedMonoFace()
	s := cb.effScale()
	w, h, chromeH, lineH, gutterW, charW := cb.metrics(mono)
	pad := cb.padding * s
	fpx := cb.fontSize * s
	prefix := line[:idx]
	prefixW := float64(len([]rune(prefix))) * charW
	tokW := float64(len([]rune(substr))) * charW
	if mono != nil {
		if pw, ok := render.MeasureText(mono, prefix, fpx); ok {
			prefixW = pw
		}
		if tw, ok := render.MeasureText(mono, substr, fpx); ok {
			tokW = tw
		}
	}
	codeStartX := cb.cx - w/2 + pad + gutterW
	topCodeY := cb.cy + h/2 - chromeH - pad
	ly := topCodeY - (float64(lineNum-1)+0.5)*lineH
	tx := codeStartX + prefixW + tokW/2
	return geometry.RectFromCenter(geometry.Pt(tx, ly), tokW+6*s, lineH*0.86)
}

// TokenAnchor returns an invisible mobject.Anchor spanning TokenBounds(lineNum, substr)
// so direction.UnderlineOn, CircleAround, or Callout can attach cleanly in one call.
func (cb *CodeBlock) TokenAnchor(lineNum int, substr string) mobject.Mobject {
	return mobject.NewAnchor(cb.TokenBounds(lineNum, substr))
}

// LineAnchor returns an invisible mobject.Anchor spanning LineBounds(lineNum).
func (cb *CodeBlock) LineAnchor(lineNum int) mobject.Mobject {
	return mobject.NewAnchor(cb.LineBounds(lineNum))
}

func (cb *CodeBlock) effScale() float64 {
	if cb.scale <= 0 {
		return 1
	}
	return cb.scale
}

func (cb *CodeBlock) Render(r render.Renderer, ctx style.Context) {
	if cb.reveal <= 0 || cb.scale <= 0 {
		return
	}
	eff := ctx.Resolve(cb.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * cb.reveal
	if op <= 0 {
		return
	}
	face := ctx.Fonts[style.FontMono]
	if face == nil {
		face = cachedMonoFace()
	}
	titleFace := ctx.Fonts[style.FontSans]
	if titleFace == nil {
		titleFace = face
	}

	s := cb.scale
	w, h, chromeH, lineH, gutterW, _ := cb.metrics(face)
	rad := cb.cornerRadius * s
	x0, y0 := cb.cx-w/2, cb.cy-h/2
	pad := cb.padding * s
	fpx := cb.fontSize * s

	// Studio glass card surface (layered shadow, gradient, specular rim).
	cardOpts := render.DefaultStudioCardOptions()
	cardOpts.CornerRadius = rad
	cardOpts.TopColor = cb.theme.Background
	cardOpts.BottomColor = color.RGBA{0x09, 0x0E, 0x1A, 0xFF}
	cardOpts.BorderColor = cb.theme.Border
	cardOpts.BorderWidth = 1.8 * s
	cardOpts.AccentColor = color.RGBA{0x22, 0xD3, 0xEE, 0xFF}
	cardOpts.AccentAlpha = 0.08
	cardOpts.Opacity = op
	if cb.theme.Flat {
		r.DrawPath(geometry.RectanglePath(x0, y0, w, h, rad), render.PathStyle{
			Fill: style.ApplyOpacity(cb.theme.Background, op),
		})
	} else {
		render.DrawStudioCard(r, geometry.RectFromCenter(geometry.Pt(cb.cx, cb.cy), w, h), cardOpts)
	}

	// Optional window chrome bar (rounded top corners, square bottom seam) + traffic lights + title tab.
	if cb.chrome && cb.theme.Flat {
		cb.drawFlatChrome(r, face, x0, w, chromeH, op)
	} else if cb.chrome {
		topBarY := cb.cy + h/2 - chromeH
		barPath := geometry.RectanglePath(x0, topBarY, w, chromeH, rad)
		r.DrawPath(barPath, render.PathStyle{
			Fill: style.ApplyOpacity(cb.theme.ChromeBg, op*0.85),
		})
		// Square off bottom half of chrome strip so no corner notches appear below the header.
		squareH := math.Min(rad+2*s, chromeH*0.6)
		if squareH > 0 {
			r.DrawPath(geometry.RectanglePath(x0+s, topBarY, w-2*s, squareH, 0), render.PathStyle{
				Fill: style.ApplyOpacity(cb.theme.ChromeBg, op*0.85),
			})
		}
		// Subtle 1px header divider line + specular highlight rim
		r.DrawPath(geometry.LinePath(geometry.Pt(x0+2*s, topBarY), geometry.Pt(x0+w-2*s, topBarY)), render.PathStyle{
			Stroke:      style.ApplyOpacity(cb.theme.Border, op*0.8),
			StrokeWidth: 1.2 * s,
		})
		dotColors := []color.RGBA{
			{0xEF, 0x44, 0x44, 0xFF},
			{0xF5, 0x9E, 0x0B, 0xFF},
			{0x10, 0xB9, 0x81, 0xFF},
		}
		dotY := cb.cy + h/2 - chromeH/2
		dotR := 7.0 * s
		for di, dc := range dotColors {
			dx := x0 + 24*s + float64(di)*24*s
			r.DrawPath(geometry.EllipsePath(dx, dotY, dotR, dotR), render.PathStyle{
				Fill: style.ApplyOpacity(dc, op),
			})
		}
		if cb.title != "" {
			r.DrawText(cb.title, cb.cx, dotY, render.TextStyle{
				Face:          titleFace,
				Size:          math.Max(fpx*0.78, 36*s),
				Color:         style.ApplyOpacity(cb.theme.TitleColor, op),
				Bold:          true,
				LetterSpacing: 0.4 * s,
				Align:         render.AlignCenter,
				Baseline:      render.BaselineMiddle,
			})
		}
	}

	if cb.theme.Flat {
		r.DrawPath(geometry.RectanglePath(x0, y0, w, h, rad), render.PathStyle{
			Stroke: style.ApplyOpacity(cb.theme.Border, op), StrokeWidth: 1.8 * s,
		})
	}

	innerClip := geometry.Rect{
		Min: geometry.Pt(x0+4*s, y0+4*s),
		Max: geometry.Pt(x0+w-4*s, cb.cy+h/2-chromeH),
	}
	r.PushClip(innerClip, false)
	defer r.PopClip()

	topCodeY := cb.cy + h/2 - chromeH - pad
	codeStartX := x0 + pad + gutterW

	if cb.diffState != nil {
		for _, dl := range cb.diffState.lines {
			if dl.opacity <= 0.01 {
				continue
			}
			ly := topCodeY - (dl.yIndex+0.5)*lineH
			lineOp := op * dl.opacity
			if dl.bgColor != nil {
				band := geometry.RectanglePath(x0+8*s, ly-lineH*0.46, w-16*s, lineH*0.92, 6*s)
				r.DrawPath(band, render.PathStyle{Fill: style.ApplyOpacity(dl.bgColor, lineOp)})
			}
			if cb.lineNumbers && dl.lineNum > 0 {
				r.DrawText(fmt.Sprintf("%d", dl.lineNum), x0+pad+gutterW-16*s, ly, render.TextStyle{
					Face:     face,
					Size:     fpx * 0.88,
					Color:    style.ApplyOpacity(cb.theme.LineNumColor, lineOp),
					Align:    render.AlignRight,
					Baseline: render.BaselineMiddle,
				})
			}
			cb.drawHighlightedLine(r, face, dl.text, codeStartX+dl.offsetX*s, ly, fpx, lineOp)
			if dl.strike > 0 {
				cb.drawStrike(r, face, dl.text, codeStartX+dl.offsetX*s, ly, fpx, dl.strike, lineOp)
			}
		}
		return
	}

	hasFocus := cb.focusStart > 0 && cb.focusEnd >= cb.focusStart
	if hasFocus {
		fyS := cb.focusYStart
		fyE := cb.focusYEnd
		if fyS <= 0 {
			fyS = float64(cb.focusStart)
		}
		if fyE <= 0 {
			fyE = float64(cb.focusEnd)
		}
		topBandY := topCodeY - (fyS-1)*lineH - lineH*0.04
		bandH := (fyE-fyS+1)*lineH - lineH*0.08
		if bandH > 0 {
			band := geometry.RectanglePath(x0+8*s, topBandY-bandH, w-16*s, bandH, 6*s)
			r.DrawPath(band, render.PathStyle{
				Fill: style.ApplyOpacity(cb.theme.FocusLineBg, op*0.88),
			})
			// Left glowing focus bar along active lines
			r.DrawPath(geometry.LinePath(geometry.Pt(x0+10*s, topBandY-4*s), geometry.Pt(x0+10*s, topBandY-bandH+4*s)), render.PathStyle{
				Stroke:      style.ApplyOpacity(cb.focusBarColor(), op),
				StrokeWidth: 3.5 * s,
				StrokeCap:   render.CapRound,
				GlowColor:   style.ApplyOpacity(cb.focusBarColor(), op),
				GlowRadius:  5 * s,
			})
		}
	}
	hlDim := cb.highlightDim()
	for i, rawLine := range cb.lines {
		lineNum := i + 1
		ly := topCodeY - (float64(i)+0.5)*lineH
		inFocus := !hasFocus || (lineNum >= cb.focusStart && lineNum <= cb.focusEnd)
		lineOp := op
		if hasFocus && !inFocus {
			lineOp = op * cb.dimFactor
		}
		mk := cb.mark(i)
		if mk.highlight > 0 {
			cb.drawHighlightBand(r, x0, ly, w, lineH, op*mk.highlight)
		}
		if hlDim > 0 {
			lineOp *= 1 - (1-highlightDimFactor)*hlDim*(1-mk.highlight)
		}
		if mk.strike > 0 {
			lineOp *= 1 - 0.45*mk.strike
		}

		if cb.lineNumbers {
			r.DrawText(fmt.Sprintf("%d", lineNum), x0+pad+gutterW-16*s, ly, render.TextStyle{
				Face:     face,
				Size:     fpx * 0.88,
				Color:    style.ApplyOpacity(cb.theme.LineNumColor, lineOp),
				Align:    render.AlignRight,
				Baseline: render.BaselineMiddle,
			})
		}
		cb.drawHighlightedLine(r, face, expandTabs(rawLine), codeStartX, ly, fpx, lineOp)
		cb.drawStrike(r, face, expandTabs(rawLine), codeStartX, ly, fpx, mk.strike, lineOp)
	}
}

func (cb *CodeBlock) drawHighlightedLine(r render.Renderer, face render.FontFace, line string, x, y, fpx, op float64) {
	tokens := TokenizeLine(cb.lang, line)
	curX := x
	for _, tk := range tokens {
		col := cb.theme.Colors[tk.Kind]
		if col == nil {
			col = cb.theme.Colors[TokPlain]
		}
		bold := tk.Kind == TokKeyword || tk.Kind == TokFunc
		r.DrawText(tk.Text, curX, y, render.TextStyle{
			Face:     face,
			Size:     fpx,
			Color:    style.ApplyOpacity(col, op),
			Bold:     bold,
			Align:    render.AlignLeft,
			Baseline: render.BaselineMiddle,
		})
		if w, ok := render.MeasureTextBold(face, tk.Text, fpx, bold); ok {
			curX += w
		} else {
			curX += float64(len([]rune(tk.Text))) * fpx * 0.30
		}
	}
}

// DiffTo animates a Magic-Move code diff from the current source to newSrc:
// removed lines fade red, kept lines slide smoothly to new row indices, and
// added lines slide in green; commits newSrc at t=1.
func (cb *CodeBlock) DiffTo(newSrc string, dur time.Duration) animation.Animation {
	raw := strings.ReplaceAll(newSrc, "\r\n", "\n")
	raw = strings.TrimRight(raw, "\n")
	newLines := strings.Split(raw, "\n")
	return &diffAnim{
		cb:       cb,
		newLines: newLines,
		dur:      dur,
		ease:     easing.InOutCubic,
	}
}

// highlightDimFactor is the opacity of lines outside active highlights.
const highlightDimFactor = 0.42

func markStrike(m []lineMark, i int) float64 {
	if i < 0 || i >= len(m) {
		return 0
	}
	return m[i].strike
}

type diffLineItem struct {
	text    string
	lineNum int
	yIndex  float64
	offsetX float64
	opacity float64
	strike  float64
	bgColor color.Color
}

type diffRenderState struct {
	lines        []diffLineItem
	displayCount int
}

type diffOp struct {
	kind   int // 0=keep, -1=delete, +1=add
	text   string
	oldIdx int
	newIdx int
}

type diffAnim struct {
	cb       *CodeBlock
	oldLines []string
	oldMarks []lineMark
	newLines []string
	ops      []diffOp
	captured bool
	dur      time.Duration
	ease     animation.EasingFunc
}

func (d *diffAnim) Apply(t float64) {
	if !d.captured {
		d.oldLines = append([]string(nil), d.cb.lines...)
		d.oldMarks = append([]lineMark(nil), d.cb.marks...)
		d.ops = computeLCSDiff(d.oldLines, d.newLines)
		d.captured = true
	}
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	if t >= 1 {
		d.cb.lines = append([]string(nil), d.newLines...)
		d.cb.diffState = nil
		d.cb.marks = carryMarks(d.oldMarks, d.ops, len(d.newLines))
		return
	}

	moveP := d.ease(clampRange(t, 0.2, 0.8))
	delFade := 1 - clampRange(t, 0.0, 0.45)
	addP := d.ease(clampRange(t, 0.45, 0.95))

	items := make([]diffLineItem, 0, len(d.ops))
	for _, op := range d.ops {
		switch op.kind {
		case 0:
			y := float64(op.oldIdx) + (float64(op.newIdx)-float64(op.oldIdx))*moveP
			items = append(items, diffLineItem{
				text:    expandTabs(op.text),
				lineNum: op.newIdx + 1,
				yIndex:  y,
				opacity: 1,
				strike:  markStrike(d.oldMarks, op.oldIdx),
			})
		case -1:
			if delFade > 0.01 {
				items = append(items, diffLineItem{
					text:    expandTabs(op.text),
					lineNum: op.oldIdx + 1,
					yIndex:  float64(op.oldIdx),
					offsetX: -18 * (1 - delFade),
					opacity: delFade,
					strike:  markStrike(d.oldMarks, op.oldIdx),
					bgColor: d.cb.theme.RemovedLineBg,
				})
			}
		case +1:
			if addP > 0.01 {
				items = append(items, diffLineItem{
					text:    expandTabs(op.text),
					lineNum: op.newIdx + 1,
					yIndex:  float64(op.newIdx),
					offsetX: 24 * (1 - addP),
					opacity: addP,
					bgColor: d.cb.theme.AddedLineBg,
				})
			}
		}
	}
	maxCount := len(d.oldLines)
	if len(d.newLines) > maxCount {
		maxCount = len(d.newLines)
	}
	d.cb.diffState = &diffRenderState{lines: items, displayCount: maxCount}
}

func (d *diffAnim) Duration() time.Duration    { return d.dur }
func (d *diffAnim) Targets() []mobject.Mobject { return []mobject.Mobject{d.cb} }

func clampRange(t, a, b float64) float64 {
	if t <= a {
		return 0
	}
	if t >= b {
		return 1
	}
	return (t - a) / (b - a)
}

func computeLCSDiff(a, b []string) []diffOp {
	m, n := len(a), len(b)
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := m - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = 1 + dp[i+1][j+1]
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var ops []diffOp
	i, j := 0, 0
	for i < m && j < n {
		if a[i] == b[j] {
			ops = append(ops, diffOp{kind: 0, text: a[i], oldIdx: i, newIdx: j})
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			ops = append(ops, diffOp{kind: -1, text: a[i], oldIdx: i})
			i++
		} else {
			ops = append(ops, diffOp{kind: +1, text: b[j], newIdx: j})
			j++
		}
	}
	for i < m {
		ops = append(ops, diffOp{kind: -1, text: a[i], oldIdx: i})
		i++
	}
	for j < n {
		ops = append(ops, diffOp{kind: +1, text: b[j], newIdx: j})
		j++
	}
	return ops
}

func expandTabs(s string) string {
	return strings.ReplaceAll(s, "\t", "    ")
}

func cachedMonoFace() render.FontFace {
	return render.DefaultMono()
}
