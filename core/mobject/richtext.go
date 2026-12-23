package mobject

import (
	"image/color"
	"strings"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// TextSpan is an inline styled text run inside a RichText paragraph.
type TextSpan struct {
	Text        string
	Color       color.Color // nil = inherit resolved StrokeColor
	Bold        bool
	Monospace   bool
	HighlightBg color.Color // non-nil draws a rounded pill backdrop behind the span
}

// RichText wraps inline-styled TextSpans across lines within maxWidth
// using exact font metrics when available, with alignment, line spacing,
// fade reveal, uniform scaling, and optional Z-layer ordering.
type RichText struct {
	seed       int64
	cx, cy     float64
	spans      []TextSpan
	maxWidth   float64
	align      render.TextAlign
	lineHeight float64
	style      style.Style
	reveal     float64
	scale      float64
	zIndex     int

	// Cached wrapped dimensions at scale=1 for Bounds().
	lastW, lastH float64
}

// NewRichText constructs a centered, multi-line RichText block wrapping at maxWidth.
func NewRichText(seed int64, maxWidth float64, spans ...TextSpan) *RichText {
	return &RichText{
		seed:       seed,
		spans:      append([]TextSpan(nil), spans...),
		maxWidth:   maxWidth,
		align:      render.AlignLeft,
		lineHeight: 1.35,
		reveal:     1,
		scale:      1,
	}
}

func (rt *RichText) MoveTo(x, y float64) *RichText          { rt.cx, rt.cy = x, y; return rt }
func (rt *RichText) SetPosition(x, y float64)               { rt.cx, rt.cy = x, y }
func (rt *RichText) Position() (float64, float64)           { return rt.cx, rt.cy }
func (rt *RichText) WithAlign(a render.TextAlign) *RichText { rt.align = a; return rt }
func (rt *RichText) WithLineHeight(mult float64) *RichText  { rt.lineHeight = mult; return rt }
func (rt *RichText) WithRole(r style.Role) *RichText        { rt.style.Role = r; return rt }
func (rt *RichText) WithStyle(s style.Style) *RichText      { rt.style = s; return rt }
func (rt *RichText) WithZIndex(z int) *RichText             { rt.zIndex = z; return rt }
func (rt *RichText) ZIndex() int                            { return rt.zIndex }
func (rt *RichText) Children() []Mobject                    { return nil }
func (rt *RichText) Seed() int64                            { return rt.seed }
func (rt *RichText) Style() *style.Style                    { return &rt.style }
func (rt *RichText) SetStyle(s style.Style)                 { rt.style = s }
func (rt *RichText) SetReveal(v float64)                    { rt.reveal = clampMobject(v) }
func (rt *RichText) Reveal() float64                        { return rt.reveal }
func (rt *RichText) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	rt.scale = s
}
func (rt *RichText) VisualScale() float64 { return rt.scale }

type wrappedPiece struct {
	span TextSpan
	w    float64
}

type wrappedLine struct {
	pieces []wrappedPiece
	width  float64
}

func (rt *RichText) layoutLines(ctx style.Context, fontPx, maxW float64, baseFace, monoFace render.FontFace) ([]wrappedLine, float64, float64) {
	measureSpan := func(s TextSpan, txt string) float64 {
		face := baseFace
		if s.Monospace && monoFace != nil {
			face = monoFace
		}
		if face != nil {
			if w, ok := render.MeasureTextBold(face, txt, fontPx, s.Bold); ok {
				return w
			}
		}
		return float64(len([]rune(txt))) * fontPx * 0.28
	}

	var lines []wrappedLine
	cur := wrappedLine{}
	flush := func() {
		// Trim trailing whitespace on wrapped lines for clean alignment.
		if len(cur.pieces) > 0 {
			last := &cur.pieces[len(cur.pieces)-1]
			trimmed := strings.TrimRight(last.span.Text, " ")
			if trimmed != last.span.Text {
				last.span.Text = trimmed
				last.w = measureSpan(last.span, trimmed)
				var total float64
				for _, p := range cur.pieces {
					total += p.w
				}
				cur.width = total
			}
		}
		lines = append(lines, cur)
		cur = wrappedLine{}
	}

	for _, sp := range rt.spans {
		hardLines := strings.Split(sp.Text, "\n")
		for hi, hl := range hardLines {
			if hi > 0 {
				flush()
			}
			words := splitWordsKeepingSpaces(hl)
			for _, word := range words {
				ww := measureSpan(sp, word)
				if maxW > 0 && len(cur.pieces) > 0 && cur.width+ww > maxW {
					// Start new line; drop leading spaces at wrap boundary.
					cleanWord := strings.TrimLeft(word, " ")
					if cleanWord == "" {
						flush()
						continue
					}
					flush()
					word = cleanWord
					ww = measureSpan(sp, word)
				}
				// Coalesce with previous piece if identical style.
				if n := len(cur.pieces); n > 0 && sameSpanStyle(cur.pieces[n-1].span, sp) {
					cur.pieces[n-1].span.Text += word
					cur.pieces[n-1].w = measureSpan(sp, cur.pieces[n-1].span.Text)
				} else {
					cur.pieces = append(cur.pieces, wrappedPiece{
						span: TextSpan{
							Text:        word,
							Color:       sp.Color,
							Bold:        sp.Bold,
							Monospace:   sp.Monospace,
							HighlightBg: sp.HighlightBg,
						},
						w: ww,
					})
				}
				var total float64
				for _, p := range cur.pieces {
					total += p.w
				}
				cur.width = total
			}
		}
	}
	if len(cur.pieces) > 0 || len(lines) == 0 {
		flush()
	}

	lh := rt.lineHeight
	if lh <= 0 {
		lh = 1.35
	}
	lineStep := fontPx * 0.40 * lh
	if baseFace != nil {
		if m, ok := render.MeasureTextMetrics(baseFace, fontPx, false); ok && (m.Ascent+m.Descent) > 0 {
			lineStep = (m.Ascent + m.Descent) * lh
		}
	}
	totalH := float64(len(lines)) * lineStep
	maxLineW := 0.0
	for _, l := range lines {
		if l.width > maxLineW {
			maxLineW = l.width
		}
	}
	return lines, maxLineW, totalH
}

// MeasureWith computes and caches wrapped paragraph width and height using real
// font metrics from ctx so StageLayout.PlaceInRegion sizes RichText accurately.
func (rt *RichText) MeasureWith(ctx style.Context) (float64, float64) {
	eff := ctx.Resolve(rt.style)
	tok := style.TokensFor(eff)
	baseFace := ctx.FontFace(eff.FontFamily)
	monoFace := ctx.Fonts[style.FontMono]
	if monoFace == nil {
		monoFace = render.DefaultMono()
	}
	_, natW, natH := rt.layoutLines(ctx, tok.FontSizePx, rt.maxWidth, baseFace, monoFace)
	rt.lastW, rt.lastH = natW, natH
	return natW, natH
}

func sameSpanStyle(a, b TextSpan) bool {
	return a.Color == b.Color && a.Bold == b.Bold && a.Monospace == b.Monospace && a.HighlightBg == b.HighlightBg
}

func splitWordsKeepingSpaces(s string) []string {
	var out []string
	var cur strings.Builder
	inSpace := false
	for i, r := range s {
		isSp := r == ' ' || r == '\t'
		if i == 0 {
			inSpace = isSp
		}
		if isSp != inSpace && cur.Len() > 0 {
			if isSp {
				// Attach trailing space to word? Wait: splitting spaces separately makes wrap trimming clean.
				out = append(out, cur.String())
				cur.Reset()
			} else {
				out = append(out, cur.String())
				cur.Reset()
			}
			inSpace = isSp
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// Bounds returns the bounding box of the wrapped paragraph.
func (rt *RichText) Bounds() geometry.Rect {
	s := rt.scale
	if s <= 0 {
		s = 1
	}
	if rt.lastW > 0 && rt.lastH > 0 {
		return geometry.RectFromCenter(geometry.Pt(rt.cx, rt.cy), rt.lastW*s, rt.lastH*s)
	}
	eff := rt.style.Merge(style.PresetExcalidraw)
	tok := style.TokensFor(eff)
	lines, w, h := rt.layoutLines(style.NewContext(), tok.FontSizePx, rt.maxWidth, nil, nil)
	_ = lines
	if rt.maxWidth > 0 && w < rt.maxWidth*0.6 {
		w = rt.maxWidth
	}
	return geometry.RectFromCenter(geometry.Pt(rt.cx, rt.cy), w*s, h*s)
}

func (rt *RichText) Render(r render.Renderer, ctx style.Context) {
	if rt.reveal <= 0 || rt.scale <= 0 {
		return
	}
	eff := ctx.Resolve(rt.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * rt.reveal
	if op <= 0 {
		return
	}
	baseFace := ctx.FontFace(eff.FontFamily)
	monoFace := ctx.Fonts[style.FontMono]
	if monoFace == nil {
		monoFace = render.DefaultMono()
	}

	// Layout in natural coordinates so Bounds stays proportional under scale.
	lines, natW, natH := rt.layoutLines(ctx, tok.FontSizePx, rt.maxWidth, baseFace, monoFace)
	rt.lastW, rt.lastH = natW, natH

	s := rt.scale
	fontPx := tok.FontSizePx * s
	lh := rt.lineHeight
	if lh <= 0 {
		lh = 1.35
	}
	lineStep := fontPx * 0.40 * lh
	if baseFace != nil {
		if m, ok := render.MeasureTextMetrics(baseFace, fontPx, false); ok && (m.Ascent+m.Descent) > 0 {
			lineStep = (m.Ascent + m.Descent) * lh
		}
	}
	blockW := natW * s
	totalH := float64(len(lines)) * lineStep
	topY := rt.cy + totalH/2 - lineStep/2

	for li, line := range lines {
		y := topY - float64(li)*lineStep
		lineW := line.width * s
		var startX float64
		switch rt.align {
		case render.AlignCenter:
			startX = rt.cx - lineW/2
		case render.AlignRight:
			startX = rt.cx + blockW/2 - lineW
		default:
			startX = rt.cx - blockW/2
		}

		x := startX
		for _, p := range line.pieces {
			pw := p.w * s
			if p.span.HighlightBg != nil && pw > 0 {
				padX := fontPx * 0.05
				pillH := fontPx * 0.44
				pill := geometry.RectanglePath(x-padX, y-pillH/2, pw+2*padX, pillH, 5*s)
				r.DrawPath(pill, render.PathStyle{
					Fill: style.ApplyOpacity(p.span.HighlightBg, op),
				})
			}
			col := p.span.Color
			if col == nil {
				col = eff.StrokeColor
			}
			face := baseFace
			if p.span.Monospace && monoFace != nil {
				face = monoFace
			}
			r.DrawText(p.span.Text, x, y, render.TextStyle{
				Face:     face,
				Size:     fontPx,
				Color:    style.ApplyOpacity(col, op),
				Bold:     p.span.Bold,
				Align:    render.AlignLeft,
				Baseline: render.BaselineMiddle,
			})
			x += pw
		}
	}
}
