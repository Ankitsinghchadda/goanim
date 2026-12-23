package layout

import (
	"fmt"
	"math"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/scene"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// LintSeverity classifies how critical a layout QA finding is.
type LintSeverity uint8

const (
	LintWarn LintSeverity = iota
	LintError
)

// LintKind identifies the category of layout defect.
type LintKind uint8

const (
	IssueSmallText LintKind = iota
	IssueOutOfBounds
	IssueOverlap
)

// LintIssue reports a readability, clipping, or overlap issue found by LintScene.
type LintIssue struct {
	Kind     LintKind
	Severity LintSeverity
	Message  string
	Target   mobject.Mobject
}

// LintOptions tunes readability and layout geometry checks.
type LintOptions struct {
	MinTextPx      float64 // minimum rendered cap height in output pixels (default 24)
	SafeMarginFrac float64 // normalized inset margin from canvas edge (default 0.03)
	MaxOverlapFrac float64 // max allowed pairwise intersection/minArea fraction (default 0.15)
}

// DefaultLintOptions returns mobile-readable 1080p QA defaults (18px real
// rendered cap height corresponds to ~48–72pt nominal body/label copy).
func DefaultLintOptions() LintOptions {
	return LintOptions{
		MinTextPx:      18,
		SafeMarginFrac: 0.03,
		MaxOverlapFrac: 0.15,
	}
}

// LintScene runs fast geometry and typography checks across all visible mobjects
// in sc without rasterizing pixels.
func LintScene(sc *scene.Scene, opts LintOptions) []LintIssue {
	if sc == nil {
		return nil
	}
	if opts.MinTextPx <= 0 {
		opts.MinTextPx = 18
	}
	if opts.SafeMarginFrac <= 0 {
		opts.SafeMarginFrac = 0.03
	}
	if opts.MaxOverlapFrac <= 0 {
		opts.MaxOverlapFrac = 0.15
	}

	ctx := sc.Context()
	camCx, camCy, camZoom := 0.0, 0.0, 1.0
	if sc.Camera != nil {
		camCx, camCy = sc.Camera.Position()
		if z := sc.Camera.ZoomLevel(); z > 0 {
			camZoom = z
		}
	}
	screenSafe := geometry.RectFromCenter(
		geometry.Pt(0, 0),
		float64(sc.Width)*(1-2*opts.SafeMarginFrac),
		float64(sc.Height)*(1-2*opts.SafeMarginFrac),
	)

	var issues []LintIssue
	type boxEntry struct {
		m mobject.Mobject
		r geometry.Rect
		z int
	}
	var boxes []boxEntry

	var walkText func(m mobject.Mobject)
	walkText = func(m mobject.Mobject) {
		if m == nil || !isVisible(m, ctx) {
			return
		}
		capHeightFor := func(face render.FontFace, fontPx float64, bold bool) float64 {
			if face != nil {
				if fm, ok := render.MeasureTextMetrics(face, fontPx, bold); ok && fm.CapHeight > 0 {
					return fm.CapHeight
				}
			}
			return fontPx * 0.255
		}
		switch tm := m.(type) {
		case *mobject.Text:
			if tm.Content != "" {
				tm.MeasureWith(ctx)
				eff := ctx.Resolve(*tm.Style())
				tok := style.TokensFor(eff)
				face := ctx.FontFace(eff.FontFamily)
				effPx := capHeightFor(face, tok.FontSizePx*tm.VisualScale(), false) * camZoom
				if effPx < opts.MinTextPx {
					issues = append(issues, LintIssue{
						Kind:     IssueSmallText,
						Severity: LintWarn,
						Message:  fmt.Sprintf("text %q renders at ~%.1fpx cap height (< %.1fpx minimum)", tm.Content, effPx, opts.MinTextPx),
						Target:   tm,
					})
				}
			}
		case *mobject.RichText:
			tm.MeasureWith(ctx)
			eff := ctx.Resolve(*tm.Style())
			tok := style.TokensFor(eff)
			face := ctx.FontFace(eff.FontFamily)
			effPx := capHeightFor(face, tok.FontSizePx*tm.VisualScale(), false) * camZoom
			if effPx < opts.MinTextPx {
				issues = append(issues, LintIssue{
					Kind:     IssueSmallText,
					Severity: LintWarn,
					Message:  fmt.Sprintf("RichText renders at ~%.1fpx cap height (< %.1fpx minimum)", effPx, opts.MinTextPx),
					Target:   tm,
				})
			}
		}
		for _, ch := range m.Children() {
			walkText(ch)
		}
	}

	for _, m := range sc.Mobjects {
		if m == nil || !isVisible(m, ctx) {
			continue
		}
		z := 0
		if zi, ok := m.(mobject.ZIndexed); ok {
			z = zi.ZIndex()
		}
		if z < 0 {
			continue // ignore grid/background layer
		}
		walkText(m)

		b := m.Bounds()
		if b.Empty() {
			continue
		}
		// Map world bounds through camera transform into frame space.
		frameRect := geometry.Rect{
			Min: geometry.Pt((b.Min.X-camCx)*camZoom, (b.Min.Y-camCy)*camZoom),
			Max: geometry.Pt((b.Max.X-camCx)*camZoom, (b.Max.Y-camCy)*camZoom),
		}
		if z < mobject.LayerHUD {
			if frameRect.Min.X < screenSafe.Min.X || frameRect.Max.X > screenSafe.Max.X ||
				frameRect.Min.Y < screenSafe.Min.Y || frameRect.Max.Y > screenSafe.Max.Y {
				sev := LintWarn
				halfW, halfH := float64(sc.Width)/2, float64(sc.Height)/2
				if frameRect.Min.X < -halfW || frameRect.Max.X > halfW ||
					frameRect.Min.Y < -halfH || frameRect.Max.Y > halfH {
					sev = LintError
				}
				issues = append(issues, LintIssue{
					Kind:     IssueOutOfBounds,
					Severity: sev,
					Message:  fmt.Sprintf("mobject %T extends outside safe area (bounds=%+v safe=%+v)", m, frameRect, screenSafe),
					Target:   m,
				})
			}
		}
		boxes = append(boxes, boxEntry{m: m, r: frameRect, z: z})
	}

	for i := 0; i < len(boxes); i++ {
		for j := i + 1; j < len(boxes); j++ {
			a, b := boxes[i], boxes[j]
			// Intentional overlay layers (annotations/HUD) may overlap world items.
			if a.z >= mobject.LayerAnnotation || b.z >= mobject.LayerAnnotation {
				continue
			}
			inter := a.r.Intersect(b.r)
			if inter.Empty() {
				continue
			}
			interArea := inter.Width() * inter.Height()
			areaA := a.r.Width() * a.r.Height()
			areaB := b.r.Width() * b.r.Height()
			minArea := math.Min(areaA, areaB)
			if minArea > 0 && interArea/minArea > opts.MaxOverlapFrac {
				issues = append(issues, LintIssue{
					Kind:     IssueOverlap,
					Severity: LintWarn,
					Message:  fmt.Sprintf("mobjects %T and %T overlap by %.0f%%", a.m, b.m, (interArea/minArea)*100),
					Target:   b.m,
				})
			}
		}
	}

	return issues
}

func isVisible(m mobject.Mobject, ctx style.Context) bool {
	if rv, ok := m.(interface{ Reveal() float64 }); ok && rv.Reveal() <= 0 {
		return false
	}
	eff := ctx.Resolve(*m.Style())
	if eff.Opacity != nil && *eff.Opacity <= 0 {
		return false
	}
	return true
}
