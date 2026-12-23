package mobject

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// NumberThreshold overrides AnimatedNumber text color when Value >= Min.
type NumberThreshold struct {
	Min   float64
	Color color.Color
}

// AnimatedNumber is a kinetic numeric readout (e.g. "50,000 req/s", "99.9%")
// supporting prefixes/suffixes, comma formatting, decimal precision, threshold
// color shifts, and live interpolation via animation.CountTo.
type AnimatedNumber struct {
	seed       int64
	cx, cy     float64
	value      float64
	prefix     string
	suffix     string
	decimals   int
	useCommas  bool
	bold       bool
	thresholds []NumberThreshold
	align      render.TextAlign
	style      style.Style
	reveal     float64
	scale      float64
	zIndex     int

	measuredW float64
	measuredH float64
}

// NewAnimatedNumber constructs a bold centered AnimatedNumber at (0, 0).
func NewAnimatedNumber(seed int64, initial float64) *AnimatedNumber {
	return &AnimatedNumber{
		seed:      seed,
		value:     initial,
		useCommas: true,
		bold:      true,
		align:     render.AlignCenter,
		reveal:    1,
		scale:     1,
	}
}

func (n *AnimatedNumber) Value() float64                          { return n.value }
func (n *AnimatedNumber) SetValue(v float64)                      { n.value = v }
func (n *AnimatedNumber) MoveTo(x, y float64) *AnimatedNumber     { n.cx, n.cy = x, y; return n }
func (n *AnimatedNumber) SetPosition(x, y float64)                { n.cx, n.cy = x, y }
func (n *AnimatedNumber) Position() (float64, float64)            { return n.cx, n.cy }
func (n *AnimatedNumber) WithPrefix(p string) *AnimatedNumber     { n.prefix = p; return n }
func (n *AnimatedNumber) WithSuffix(s string) *AnimatedNumber     { n.suffix = s; return n }
func (n *AnimatedNumber) WithDecimals(d int) *AnimatedNumber      { n.decimals = d; return n }
func (n *AnimatedNumber) WithCommas(b bool) *AnimatedNumber       { n.useCommas = b; return n }
func (n *AnimatedNumber) WithBold(b bool) *AnimatedNumber         { n.bold = b; return n }
func (n *AnimatedNumber) WithRole(r style.Role) *AnimatedNumber   { n.style.Role = r; return n }
func (n *AnimatedNumber) WithStyle(s style.Style) *AnimatedNumber { n.style = s; return n }
func (n *AnimatedNumber) WithZIndex(z int) *AnimatedNumber        { n.zIndex = z; return n }
func (n *AnimatedNumber) WithThresholds(th ...NumberThreshold) *AnimatedNumber {
	n.thresholds = append([]NumberThreshold(nil), th...)
	return n
}
func (n *AnimatedNumber) ZIndex() int         { return n.zIndex }
func (n *AnimatedNumber) Children() []Mobject { return nil }
func (n *AnimatedNumber) Seed() int64         { return n.seed }
func (n *AnimatedNumber) Style() *style.Style { return &n.style }
func (n *AnimatedNumber) SetStyle(s style.Style) {
	n.style = s
}
func (n *AnimatedNumber) SetReveal(v float64) { n.reveal = clampMobject(v) }
func (n *AnimatedNumber) Reveal() float64     { return n.reveal }
func (n *AnimatedNumber) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	n.scale = s
}
func (n *AnimatedNumber) VisualScale() float64 { return n.scale }

// Formatted returns the rendered text string for the current Value.
func (n *AnimatedNumber) Formatted() string {
	neg := n.value < 0
	absVal := math.Abs(n.value)
	dec := n.decimals
	if dec < 0 {
		dec = 0
	}
	raw := fmt.Sprintf("%.*f", dec, absVal)
	intPart, fracPart := raw, ""
	if dot := strings.IndexByte(raw, '.'); dot >= 0 {
		intPart = raw[:dot]
		fracPart = raw[dot:]
	}
	if n.useCommas && len(intPart) > 3 {
		var b strings.Builder
		rem := len(intPart) % 3
		if rem > 0 {
			b.WriteString(intPart[:rem])
		}
		for i := rem; i < len(intPart); i += 3 {
			if b.Len() > 0 {
				b.WriteByte(',')
			}
			b.WriteString(intPart[i : i+3])
		}
		intPart = b.String()
	}
	sign := ""
	if neg {
		sign = "-"
	}
	return n.prefix + sign + intPart + fracPart + n.suffix
}

func (n *AnimatedNumber) activeColor(def color.Color) color.Color {
	col := def
	bestMin := -math.MaxFloat64
	for _, th := range n.thresholds {
		if n.value >= th.Min && th.Min >= bestMin && th.Color != nil {
			bestMin = th.Min
			col = th.Color
		}
	}
	return col
}

func (n *AnimatedNumber) Bounds() geometry.Rect {
	s := n.scale
	if s <= 0 {
		s = 1
	}
	tok := style.TokensFor(n.style.Merge(style.PresetExcalidraw))
	w := n.measuredW * s
	if w <= 0 {
		w = float64(len([]rune(n.Formatted()))) * tok.FontSizePx * 0.30 * s
	}
	h := n.measuredH * s
	if h <= 0 {
		h = tok.FontSizePx * 0.42 * s
	}
	return geometry.RectFromCenter(geometry.Pt(n.cx, n.cy), w, h)
}

func (n *AnimatedNumber) Render(r render.Renderer, ctx style.Context) {
	if n.reveal <= 0 || n.scale <= 0 {
		return
	}
	eff := ctx.Resolve(n.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * n.reveal
	if op <= 0 {
		return
	}
	txt := n.Formatted()
	face := ctx.FontFace(eff.FontFamily)
	if face != nil {
		if w, ok := render.MeasureTextBold(face, txt, tok.FontSizePx, n.bold); ok && w > 0 {
			n.measuredW = w
		}
		if m, ok := render.MeasureTextMetrics(face, tok.FontSizePx, n.bold); ok && (m.Ascent+m.Descent) > 0 {
			n.measuredH = m.Ascent + m.Descent
		}
	}
	col := n.activeColor(eff.StrokeColor)
	r.DrawText(txt, n.cx, n.cy, render.TextStyle{
		Face:     face,
		Size:     tok.FontSizePx * n.scale,
		Color:    style.ApplyOpacity(col, op),
		Bold:     n.bold,
		Align:    n.align,
		Baseline: render.BaselineMiddle,
	})
}
