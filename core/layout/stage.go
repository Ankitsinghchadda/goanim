package layout

import (
	"math"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
)

// RegionFitMode selects how PlaceInRegion sizes and centers a mobject
// inside a target layout rectangle.
type RegionFitMode uint8

const (
	// RegionFitCenter keeps natural scale (1.0) and centers inside region.
	RegionFitCenter RegionFitMode = iota
	// RegionFitContain shrinks mobject if larger than region, never scales above 1.0.
	RegionFitContain
	// RegionFitFill scales mobject uniformly up or down to fill ~92% of region,
	// clamped to [0.4, 2.5].
	RegionFitFill
)

// StageLayout divides a video frame (16:9 desktop or 9:16 Shorts) into
// responsive safe zones and non-overlapping layout regions.
type StageLayout struct {
	Width, Height int
	SafeRect      geometry.Rect
}

// NewStageLayout creates a responsive StageLayout for pixel dimensions (w, h).
// Shorts/vertical frames (h > w) automatically reserve taller vertical safe margins.
func NewStageLayout(w, h int) *StageLayout {
	marginX := 0.05
	marginY := 0.06
	if h > w {
		marginX = 0.06
		marginY = 0.12
	}
	fw, fh := float64(w), float64(h)
	sw := fw * (1 - 2*marginX)
	sh := fh * (1 - 2*marginY)
	return &StageLayout{
		Width:    w,
		Height:   h,
		SafeRect: geometry.RectFromCenter(geometry.Pt(0, 0), sw, sh),
	}
}

// SafeArea returns the usable canvas bounds inside platform safe margins.
func (s *StageLayout) SafeArea() geometry.Rect { return s.SafeRect }

// Header returns a horizontal strip at the top of SafeArea occupying frac of its height (default 0.13).
func (s *StageLayout) Header(frac float64) geometry.Rect {
	if frac <= 0 {
		frac = 0.13
	}
	sh := s.SafeRect.Height()
	h := sh * frac
	return geometry.Rect{
		Min: geometry.Pt(s.SafeRect.Min.X, s.SafeRect.Max.Y-h),
		Max: geometry.Pt(s.SafeRect.Max.X, s.SafeRect.Max.Y),
	}
}

// Footer returns a horizontal strip at the bottom of SafeArea occupying frac of its height (default 0.12).
func (s *StageLayout) Footer(frac float64) geometry.Rect {
	if frac <= 0 {
		frac = 0.12
	}
	sh := s.SafeRect.Height()
	h := sh * frac
	return geometry.Rect{
		Min: geometry.Pt(s.SafeRect.Min.X, s.SafeRect.Min.Y),
		Max: geometry.Pt(s.SafeRect.Max.X, s.SafeRect.Min.Y+h),
	}
}

// Main returns the middle content area remaining after headerFrac and footerFrac
// (pass <0 for defaults 0.13 / 0.12, or 0 to omit either band).
func (s *StageLayout) Main(headerFrac, footerFrac float64) geometry.Rect {
	if headerFrac < 0 {
		headerFrac = 0.13
	}
	if footerFrac < 0 {
		footerFrac = 0.12
	}
	sh := s.SafeRect.Height()
	topPad := sh * headerFrac
	botPad := sh * footerFrac
	if topPad > 0 {
		topPad += 16
	}
	if botPad > 0 {
		botPad += 16
	}
	return geometry.Rect{
		Min: geometry.Pt(s.SafeRect.Min.X, s.SafeRect.Min.Y+botPad),
		Max: geometry.Pt(s.SafeRect.Max.X, s.SafeRect.Max.Y-topPad),
	}
}

// SplitH divides r horizontally into left (leftRatio of usable width) and right,
// separated by gap user-space units.
func (s *StageLayout) SplitH(r geometry.Rect, leftRatio, gap float64) (left, right geometry.Rect) {
	if leftRatio <= 0 || leftRatio >= 1 {
		leftRatio = 0.5
	}
	if gap < 0 {
		gap = 0
	}
	usable := r.Width() - gap
	if usable < 2 {
		usable = 2
	}
	lw := usable * leftRatio
	left = geometry.Rect{
		Min: geometry.Pt(r.Min.X, r.Min.Y),
		Max: geometry.Pt(r.Min.X+lw, r.Max.Y),
	}
	right = geometry.Rect{
		Min: geometry.Pt(r.Min.X+lw+gap, r.Min.Y),
		Max: geometry.Pt(r.Max.X, r.Max.Y),
	}
	return left, right
}

// SplitV divides r vertically (Y-up: top is higher Y, bottom is lower Y) with top
// taking topRatio of usable height, separated by gap.
func (s *StageLayout) SplitV(r geometry.Rect, topRatio, gap float64) (top, bottom geometry.Rect) {
	if topRatio <= 0 || topRatio >= 1 {
		topRatio = 0.5
	}
	if gap < 0 {
		gap = 0
	}
	usable := r.Height() - gap
	if usable < 2 {
		usable = 2
	}
	th := usable * topRatio
	top = geometry.Rect{
		Min: geometry.Pt(r.Min.X, r.Max.Y-th),
		Max: geometry.Pt(r.Max.X, r.Max.Y),
	}
	bottom = geometry.Rect{
		Min: geometry.Pt(r.Min.X, r.Min.Y),
		Max: geometry.Pt(r.Max.X, r.Max.Y-th-gap),
	}
	return top, bottom
}

// HeroWithSidebar splits r into a dominant hero region (default 64% width)
// and a companion sidebar (default 36px gap).
func (s *StageLayout) HeroWithSidebar(r geometry.Rect, heroRatio, gap float64) (hero, sidebar geometry.Rect) {
	if heroRatio <= 0 || heroRatio >= 1 {
		heroRatio = 0.64
	}
	if gap <= 0 {
		gap = 36
	}
	return s.SplitH(r, heroRatio, gap)
}

// GridRegions divides r into rows × cols cells ordered top-to-bottom, left-to-right.
func (s *StageLayout) GridRegions(r geometry.Rect, rows, cols int, gapX, gapY float64) [][]geometry.Rect {
	if rows < 1 {
		rows = 1
	}
	if cols < 1 {
		cols = 1
	}
	cellW := (r.Width() - gapX*float64(cols-1)) / float64(cols)
	cellH := (r.Height() - gapY*float64(rows-1)) / float64(rows)
	grid := make([][]geometry.Rect, rows)
	for row := 0; row < rows; row++ {
		grid[row] = make([]geometry.Rect, cols)
		top := r.Max.Y - float64(row)*(cellH+gapY)
		for col := 0; col < cols; col++ {
			left := r.Min.X + float64(col)*(cellW+gapX)
			grid[row][col] = geometry.Rect{
				Min: geometry.Pt(left, top-cellH),
				Max: geometry.Pt(left+cellW, top),
			}
		}
	}
	return grid
}

// PlaceInRegion fits and centers m inside region according to mode,
// returning the applied visual scale factor.
func (s *StageLayout) PlaceInRegion(m mobject.Mobject, region geometry.Rect, mode RegionFitMode) float64 {
	if m == nil || region.Empty() {
		return 1
	}
	scale := 1.0
	if mode != RegionFitCenter {
		if sc, ok := m.(interface{ SetVisualScale(float64) }); ok {
			sc.SetVisualScale(1.0)
			b := m.Bounds()
			if bw, bh := b.Width(), b.Height(); bw > 0 && bh > 0 {
				sx := (region.Width() * 0.92) / bw
				sy := (region.Height() * 0.92) / bh
				fit := math.Min(sx, sy)
				switch mode {
				case RegionFitContain:
					if fit < 1.0 {
						scale = math.Max(0.35, fit)
					}
				case RegionFitFill:
					scale = math.Max(0.4, math.Min(2.5, fit))
				}
				sc.SetVisualScale(scale)
			}
		}
	}
	c := region.Center()
	posMove(m, c.X, c.Y)
	return scale
}
