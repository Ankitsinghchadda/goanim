package mobject

import (
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// Text is a single line of text positioned at (x, y).
//
// The font face and size come from the resolved style (FontFamily +
// FontSize). The text color comes from the stroke color, since "stroke"
// is the natural mapping for type. Override by setting a per-mobject
// StrokeColor.
type Text struct {
	seed             int64
	cx, cy           float64
	Content          string
	Align            render.TextAlign
	Baseline         render.TextBaseline
	style            style.Style
	bold             bool
	reveal           float64
	typeReveal       float64 // fraction of characters shown; 1 = all
	scale            float64
	scaleSet         bool
	measuredNaturalW float64
	measuredNaturalH float64
}

// NewText constructs a centered, middle-baseline text run.
func NewText(seed int64, content string) *Text {
	return &Text{
		seed:       seed,
		Content:    content,
		Align:      render.AlignCenter,
		Baseline:   render.BaselineMiddle,
		reveal:     1,
		typeReveal: 1,
		scale:      1,
		scaleSet:   true,
	}
}

// MoveTo sets the anchor point.
func (t *Text) MoveTo(x, y float64) *Text { t.cx, t.cy = x, y; return t }

// SetPosition is the imperative form of MoveTo for animation use.
func (t *Text) SetPosition(x, y float64) { t.cx, t.cy = x, y }

// Position returns the anchor point.
func (t *Text) Position() (float64, float64) { return t.cx, t.cy }

// SetReveal sets the reveal fraction. For Text, this fades the
// overall opacity rather than revealing glyph-by-glyph.
func (t *Text) SetReveal(v float64) { t.reveal = clampMobject(v) }

// Reveal returns the current reveal fraction.
func (t *Text) Reveal() float64 { return t.reveal }

// SetTypeReveal reveals the first fraction v of the text's characters
// (typewriter reveal — see animation.TypeOn). 1 (the default) shows
// the whole string. The anchor stays fixed: the full string's width
// is measured at render time so centered/right-aligned text doesn't
// slide while it types.
func (t *Text) SetTypeReveal(v float64) { t.typeReveal = clampMobject(v) }

// WithBold toggles bold font weight for this text run (when supported by
// the resolved FontFace).
func (t *Text) WithBold(b bool) *Text { t.bold = b; return t }

// SetVisualScale sets a uniform visual multiplier on the text size.
func (t *Text) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	t.scale = s
	t.scaleSet = true
}

// VisualScale returns the current uniform visual scale (default 1).
func (t *Text) VisualScale() float64 {
	if !t.scaleSet {
		return 1
	}
	return t.scale
}

// MeasureWith measures and caches the natural (scale=1) text width and
// height using the resolved font face from ctx.
func (t *Text) MeasureWith(ctx style.Context) float64 {
	eff := ctx.Resolve(t.style)
	tok := style.TokensFor(eff)
	face := ctx.FontFace(eff.FontFamily)
	if face != nil {
		if w, ok := render.MeasureTextBold(face, t.Content, tok.FontSizePx, t.bold); ok && w > 0 {
			t.measuredNaturalW = w
		}
		if m, ok := render.MeasureTextMetrics(face, tok.FontSizePx, t.bold); ok && (m.Ascent+m.Descent) > 0 {
			t.measuredNaturalH = m.Ascent + m.Descent
		}
	}
	return t.measuredNaturalW
}

// Bounds returns a bounding box centered at the text anchor, using measured
// font metrics once available (or calibrated glyph estimates before measurement),
// scaled by VisualScale.
func (t *Text) Bounds() geometry.Rect {
	tok := style.TokensFor(t.style.Merge(style.PresetExcalidraw))
	s := t.VisualScale()
	w := t.measuredNaturalW * s
	if w <= 0 {
		w = float64(len([]rune(t.Content))) * tok.FontSizePx * 0.28 * s
	}
	h := t.measuredNaturalH * s
	if h <= 0 {
		h = tok.FontSizePx * 0.42 * s
	}
	return geometry.RectFromCenter(geometry.Pt(t.cx, t.cy), w, h)
}

func (t *Text) Children() []Mobject           { return nil }
func (t *Text) Seed() int64                   { return t.seed }
func (t *Text) Style() *style.Style           { return &t.style }
func (t *Text) SetStyle(s style.Style)        { t.style = s }
func (t *Text) WithStyle(s style.Style) *Text { t.SetStyle(s); return t }

// WithRole sets the Phase-9 text role (Title, Heading, Body, Label, …)
// which picks a style-aware absolute pixel size from
// style.SizePxForRole. Use this instead of WithStyle when the only
// thing you need from the style system is "this is a title" /
// "this is a label" / etc.; the library handles the actual size,
// adapting to sketchy vs crisp metrics.
//
//	mobject.NewText(0, "BGMI Architecture").WithRole(style.RoleTitle)
func (t *Text) WithRole(r style.Role) *Text {
	t.style.Role = r
	return t
}

func (t *Text) Render(r render.Renderer, ctx style.Context) {
	s := t.VisualScale()
	if t.reveal <= 0 || t.typeReveal <= 0 || s <= 0 {
		return
	}
	eff := ctx.Resolve(t.style)
	tok := style.TokensFor(eff)
	// Label fades in with reveal — cube it so it stays mostly invisible
	// until the parent shape's outline is well underway.
	op := tok.OpacityScale * t.reveal * t.reveal * t.reveal
	face := ctx.FontFace(eff.FontFamily)
	if face != nil {
		if nw, ok := render.MeasureTextBold(face, t.Content, tok.FontSizePx, t.bold); ok && nw > 0 {
			t.measuredNaturalW = nw
		}
		if m, ok := render.MeasureTextMetrics(face, tok.FontSizePx, t.bold); ok && (m.Ascent+m.Descent) > 0 {
			t.measuredNaturalH = m.Ascent + m.Descent
		}
	}
	fontPx := tok.FontSizePx * s
	content, x, align := t.Content, t.cx, t.Align

	// Typewriter reveal: draw the first k characters, left-anchored at
	// where the FULL string starts so the text doesn't slide as it
	// types. Falls back to the configured alignment (which may shift)
	// if the face can't be measured.
	if t.typeReveal < 1 {
		runes := []rune(t.Content)
		k := int(t.typeReveal*float64(len(runes)) + 0.5)
		if k <= 0 {
			return
		}
		if k > len(runes) {
			k = len(runes)
		}
		content = string(runes[:k])
		if full, ok := render.MeasureTextBold(face, t.Content, fontPx, t.bold); ok {
			switch t.Align {
			case render.AlignCenter:
				x, align = t.cx-full/2, render.AlignLeft
			case render.AlignRight:
				x, align = t.cx-full, render.AlignLeft
			}
		}
	}

	r.DrawText(content, x, t.cy, render.TextStyle{
		Face:     face,
		Size:     fontPx,
		Color:    style.ApplyOpacity(eff.StrokeColor, op),
		Bold:     t.bold,
		Align:    align,
		Baseline: t.Baseline,
	})
}
