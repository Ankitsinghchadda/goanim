// Package ui provides polished editorial presentation mobjects for YouTube
// explainers: SectionHeader (eyebrow pill + Space Grotesk display title),
// StatCard (hero metric glass card with capacity bar), and DrawBadgePill.
package ui

import (
	"image/color"
	"math"
	"strings"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

var (
	colWhite  = color.RGBA{0xF8, 0xFA, 0xFC, 0xFF}
	colMuted  = color.RGBA{0x94, 0xA3, 0xB8, 0xFF}
	colCyan   = color.RGBA{0x22, 0xD3, 0xEE, 0xFF}
	colShadow = color.RGBA{0x02, 0x05, 0x10, 0xC0}
)

// DrawBadgePill renders a tinted rounded pill badge with glowing translucent
// background, crisp border, and bold tracked text.
func DrawBadgePill(r render.Renderer, cx, cy, fpx float64, face render.FontFace, text string, accent color.Color, op float64, letterSpacing float64, ignoreCam bool) float64 {
	if accent == nil {
		accent = colCyan
	}
	w := float64(len([]rune(text)))*fpx*0.30 + float64(len([]rune(text)))*letterSpacing
	if face != nil {
		if mw, ok := render.MeasureTextTracked(face, text, fpx, true, letterSpacing); ok && mw > 0 {
			w = mw
		}
	}
	padX := math.Max(14, fpx*0.42)
	pw := w + 2*padX
	ph := math.Max(26, fpx*0.64)
	r.DrawPath(geometry.RectanglePath(cx-pw/2, cy-ph/2, pw, ph, ph/2), render.PathStyle{
		Fill:         style.ApplyOpacity(accent, op*0.16),
		Stroke:       style.ApplyOpacity(accent, op*0.58),
		StrokeWidth:  1.4,
		IgnoreCamera: ignoreCam,
	})
	r.DrawText(text, cx, cy, render.TextStyle{
		Face:          face,
		Size:          fpx,
		Bold:          true,
		LetterSpacing: letterSpacing,
		Color:         style.ApplyOpacity(accent, op),
		Align:         render.AlignCenter,
		Baseline:      render.BaselineMiddle,
		IgnoreCamera:  ignoreCam,
	})
	return pw
}

// SectionHeader pairs an uppercase wide-tracked eyebrow badge over a bold,
// tight-tracked Space Grotesk editorial headline with subtle drop shadow.
type SectionHeader struct {
	seed        int64
	eyebrow     string
	title       string
	accentColor color.Color
	titleColor  color.Color
	cx, cy      float64
	align       render.TextAlign
	titleSize   float64
	reveal      float64
	scale       float64
	zIndex      int
	style       style.Style
}

// NewSectionHeader constructs a centered SectionHeader at (0, 0).
func NewSectionHeader(seed int64, eyebrow, title string) *SectionHeader {
	return &SectionHeader{
		seed:        seed,
		eyebrow:     strings.ToUpper(eyebrow),
		title:       title,
		accentColor: colCyan,
		titleColor:  colWhite,
		align:       render.AlignCenter,
		titleSize:   148,
		reveal:      1,
		scale:       1,
	}
}

func (sh *SectionHeader) MoveTo(x, y float64) *SectionHeader      { sh.cx, sh.cy = x, y; return sh }
func (sh *SectionHeader) SetPosition(x, y float64)                { sh.cx, sh.cy = x, y }
func (sh *SectionHeader) Position() (float64, float64)            { return sh.cx, sh.cy }
func (sh *SectionHeader) WithAccent(c color.Color) *SectionHeader { sh.accentColor = c; return sh }
func (sh *SectionHeader) WithTitleSize(px float64) *SectionHeader { sh.titleSize = px; return sh }
func (sh *SectionHeader) WithAlign(a render.TextAlign) *SectionHeader {
	sh.align = a
	return sh
}
func (sh *SectionHeader) WithZIndex(z int) *SectionHeader { sh.zIndex = z; return sh }
func (sh *SectionHeader) ZIndex() int                     { return sh.zIndex }
func (sh *SectionHeader) Children() []mobject.Mobject     { return nil }
func (sh *SectionHeader) Seed() int64                     { return sh.seed }
func (sh *SectionHeader) Style() *style.Style             { return &sh.style }
func (sh *SectionHeader) SetStyle(s style.Style)          { sh.style = s }
func (sh *SectionHeader) SetReveal(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	sh.reveal = v
}
func (sh *SectionHeader) Reveal() float64 { return sh.reveal }
func (sh *SectionHeader) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	sh.scale = s
}
func (sh *SectionHeader) VisualScale() float64 { return sh.scale }

func (sh *SectionHeader) Bounds() geometry.Rect {
	s := sh.scale
	if s <= 0 {
		s = 1
	}
	disp := render.DefaultDisplay()
	tpx := sh.titleSize * s
	w := float64(len([]rune(sh.title))) * tpx * 0.28
	if disp != nil {
		if mw, ok := render.MeasureTextTracked(disp, sh.title, tpx, true, -0.6*s); ok && mw > 0 {
			w = mw
		}
	}
	h := tpx * 0.48
	if sh.eyebrow != "" {
		h += 38 * s
	}
	return geometry.RectFromCenter(geometry.Pt(sh.cx, sh.cy), w, h)
}

func (sh *SectionHeader) Render(r render.Renderer, ctx style.Context) {
	if sh.reveal <= 0 || sh.scale <= 0 {
		return
	}
	eff := ctx.Resolve(sh.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * sh.reveal
	if op <= 0 {
		return
	}
	s := sh.scale
	disp := ctx.Fonts[style.FontHeadline]
	if disp == nil {
		disp = render.DefaultDisplay()
	}
	sans := ctx.Fonts[style.FontSans]
	if sans == nil {
		sans = render.DefaultInter()
	}
	if disp == nil {
		disp = sans
	}

	tpx := sh.titleSize * s
	titleY := sh.cy
	if sh.eyebrow != "" {
		titleY = sh.cy - 14*s
		ebY := sh.cy + tpx*0.20 + 18*s
		ebPx := math.Max(34*s, tpx*0.24)
		DrawBadgePill(r, sh.cx, ebY, ebPx, sans, sh.eyebrow, sh.accentColor, op, 2.2*s, false)
	}

	r.DrawText(sh.title, sh.cx, titleY, render.TextStyle{
		Face:          disp,
		Size:          tpx,
		Bold:          true,
		LetterSpacing: -0.6 * s,
		Color:         style.ApplyOpacity(sh.titleColor, op),
		ShadowColor:   style.ApplyOpacity(colShadow, op*0.65),
		ShadowOffsetX: 0,
		ShadowOffsetY: -3 * s,
		Align:         sh.align,
		Baseline:      render.BaselineMiddle,
	})
}

// StatCard renders an editorial glass metric card pairing an eyebrow pill,
// oversized Space Grotesk value + unit, delta pill, and bottom progress bar.
type StatCard struct {
	seed        int64
	eyebrow     string
	valueStr    string
	unit        string
	delta       string
	accentColor color.Color
	fillFrac    float64 // 0..1 bottom progress bar fill
	cx, cy      float64
	w, h        float64
	reveal      float64
	scale       float64
	zIndex      int
	style       style.Style
}

// NewStatCard creates a studio glass StatCard centered at (0, 0).
func NewStatCard(seed int64, eyebrow, valueStr, unit, delta string, w, h float64) *StatCard {
	return &StatCard{
		seed:        seed,
		eyebrow:     strings.ToUpper(eyebrow),
		valueStr:    valueStr,
		unit:        unit,
		delta:       delta,
		accentColor: colCyan,
		fillFrac:    0.85,
		w:           w,
		h:           h,
		reveal:      1,
		scale:       1,
	}
}

func (sc *StatCard) MoveTo(x, y float64) *StatCard      { sc.cx, sc.cy = x, y; return sc }
func (sc *StatCard) SetPosition(x, y float64)           { sc.cx, sc.cy = x, y }
func (sc *StatCard) Position() (float64, float64)       { return sc.cx, sc.cy }
func (sc *StatCard) WithAccent(c color.Color) *StatCard { sc.accentColor = c; return sc }
func (sc *StatCard) WithFillFraction(f float64) *StatCard {
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	sc.fillFrac = f
	return sc
}
func (sc *StatCard) WithZIndex(z int) *StatCard  { sc.zIndex = z; return sc }
func (sc *StatCard) ZIndex() int                 { return sc.zIndex }
func (sc *StatCard) Children() []mobject.Mobject { return nil }
func (sc *StatCard) Seed() int64                 { return sc.seed }
func (sc *StatCard) Style() *style.Style         { return &sc.style }
func (sc *StatCard) SetStyle(s style.Style)      { sc.style = s }
func (sc *StatCard) SetReveal(v float64) {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	sc.reveal = v
}
func (sc *StatCard) Reveal() float64 { return sc.reveal }
func (sc *StatCard) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	sc.scale = s
}
func (sc *StatCard) VisualScale() float64 { return sc.scale }

func (sc *StatCard) Bounds() geometry.Rect {
	s := sc.scale
	if s <= 0 {
		s = 1
	}
	return geometry.RectFromCenter(geometry.Pt(sc.cx, sc.cy), sc.w*s, sc.h*s)
}

func (sc *StatCard) Render(r render.Renderer, ctx style.Context) {
	if sc.reveal <= 0 || sc.scale <= 0 {
		return
	}
	eff := ctx.Resolve(sc.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * sc.reveal
	if op <= 0 {
		return
	}
	s := sc.scale
	b := sc.Bounds()

	cardOpts := render.DefaultStudioCardOptions()
	cardOpts.CornerRadius = 16 * s
	cardOpts.AccentColor = sc.accentColor
	cardOpts.AccentAlpha = 0.16
	cardOpts.Opacity = op
	render.DrawStudioCard(r, b, cardOpts)

	sans := ctx.Fonts[style.FontSans]
	if sans == nil {
		sans = render.DefaultInter()
	}
	disp := ctx.Fonts[style.FontHeadline]
	if disp == nil {
		disp = render.DefaultDisplay()
	}
	if disp == nil {
		disp = sans
	}

	padX := 28 * s
	leftX := b.Min.X + padX

	// Top eyebrow label + right delta pill
	topY := b.Max.Y - 34*s
	if sc.eyebrow != "" {
		r.DrawText(sc.eyebrow, leftX, topY, render.TextStyle{
			Face:          sans,
			Size:          38 * s,
			Bold:          true,
			LetterSpacing: 1.8 * s,
			Color:         style.ApplyOpacity(colMuted, op),
			Align:         render.AlignLeft,
			Baseline:      render.BaselineMiddle,
		})
	}
	if sc.delta != "" {
		dPx := 34 * s
		dw, _ := render.MeasureTextTracked(sans, sc.delta, dPx, true, 0.4*s)
		if dw <= 0 {
			dw = float64(len(sc.delta)) * dPx * 0.3
		}
		DrawBadgePill(r, b.Max.X-padX-dw/2-14*s, topY, dPx, sans, sc.delta, sc.accentColor, op, 0.4*s, false)
	}

	// Main hero metric value + paired unit
	valPx := math.Min(156*s, b.Height()*0.55)
	valY := sc.cy - 4*s
	valW := float64(len(sc.valueStr)) * valPx * 0.28
	if mw, ok := render.MeasureTextBold(disp, sc.valueStr, valPx, true); ok && mw > 0 {
		valW = mw
	}
	r.DrawText(sc.valueStr, leftX, valY, render.TextStyle{
		Face:          disp,
		Size:          valPx,
		Bold:          true,
		LetterSpacing: -1.0 * s,
		Color:         style.ApplyOpacity(colWhite, op),
		ShadowColor:   style.ApplyOpacity(colShadow, op*0.65),
		ShadowOffsetY: -3 * s,
		Align:         render.AlignLeft,
		Baseline:      render.BaselineMiddle,
	})
	if sc.unit != "" {
		r.DrawText(sc.unit, leftX+valW+12*s, valY-valPx*0.04, render.TextStyle{
			Face:     sans,
			Size:     valPx * 0.42,
			Bold:     true,
			Color:    style.ApplyOpacity(sc.accentColor, op),
			Align:    render.AlignLeft,
			Baseline: render.BaselineMiddle,
		})
	}

	// Bottom glowing capacity bar
	barW := b.Width() - 2*padX
	barH := 7 * s
	barY := b.Min.Y + 24*s
	r.DrawPath(geometry.RectanglePath(leftX, barY, barW, barH, barH/2), render.PathStyle{
		Fill: style.ApplyOpacity(color.RGBA{0x1E, 0x29, 0x3B, 0xFF}, op),
	})
	if sc.fillFrac > 0 {
		fw := math.Max(barH, barW*sc.fillFrac*sc.reveal)
		r.DrawPath(geometry.RectanglePath(leftX, barY, fw, barH, barH/2), render.PathStyle{
			Fill:       style.ApplyOpacity(sc.accentColor, op),
			GlowColor:  style.ApplyOpacity(sc.accentColor, op),
			GlowRadius: 5 * s,
		})
	}
}
