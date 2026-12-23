package charts

import (
	"image/color"
	"strings"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

// CompareTable renders an educational algorithm/system comparison table with
// status-tinted cells, progressive row reveal, and optional cell spotlighting.
type CompareTable struct {
	seed        int64
	headers     []string
	rows        [][]string
	cx, cy      float64
	width       float64
	rowH        float64
	fontSize    float64
	visibleRows int
	hlRow       int // -1 = none
	hlCol       int // -1 = none
	reveal      float64
	scale       float64
	zIndex      int
	style       style.Style
}

// NewCompareTable builds a rounded dark comparison table centered at (0, 0).
func NewCompareTable(seed int64, headers []string, rows [][]string, w float64) *CompareTable {
	rCopy := make([][]string, len(rows))
	for i, row := range rows {
		rCopy[i] = append([]string(nil), row...)
	}
	return &CompareTable{
		seed:        seed,
		headers:     append([]string(nil), headers...),
		rows:        rCopy,
		width:       w,
		rowH:        54,
		fontSize:    42,
		visibleRows: len(rows),
		hlRow:       -1,
		hlCol:       -1,
		reveal:      1,
		scale:       1,
	}
}

func (ct *CompareTable) MoveTo(x, y float64) *CompareTable     { ct.cx, ct.cy = x, y; return ct }
func (ct *CompareTable) SetPosition(x, y float64)              { ct.cx, ct.cy = x, y }
func (ct *CompareTable) Position() (float64, float64)          { return ct.cx, ct.cy }
func (ct *CompareTable) WithRowHeight(h float64) *CompareTable { ct.rowH = h; return ct }
func (ct *CompareTable) WithFontSize(px float64) *CompareTable { ct.fontSize = px; return ct }
func (ct *CompareTable) WithZIndex(z int) *CompareTable        { ct.zIndex = z; return ct }
func (ct *CompareTable) ZIndex() int                           { return ct.zIndex }
func (ct *CompareTable) Children() []mobject.Mobject           { return nil }
func (ct *CompareTable) Seed() int64                           { return ct.seed }
func (ct *CompareTable) Style() *style.Style                   { return &ct.style }
func (ct *CompareTable) SetStyle(s style.Style)                { ct.style = s }
func (ct *CompareTable) SetReveal(v float64)                   { ct.reveal = clamp01(v) }
func (ct *CompareTable) Reveal() float64                       { return ct.reveal }
func (ct *CompareTable) SetVisibleRows(n int) {
	if n < 0 {
		n = 0
	}
	if n > len(ct.rows) {
		n = len(ct.rows)
	}
	ct.visibleRows = n
}
func (ct *CompareTable) SetHighlightCell(row, col int) { ct.hlRow, ct.hlCol = row, col }
func (ct *CompareTable) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	ct.scale = s
}
func (ct *CompareTable) VisualScale() float64 { return ct.scale }

// RevealRowsAnim reveals rows sequentially from 0 to len(rows) over dur.
func (ct *CompareTable) RevealRowsAnim(dur time.Duration) animation.Animation {
	ct.visibleRows = 0
	return animation.Tween(dur, nil, func(p float64) {
		n := int(p*float64(len(ct.rows)) + 0.999)
		ct.SetVisibleRows(n)
	})
}

func (ct *CompareTable) Bounds() geometry.Rect {
	s := ct.scale
	if s <= 0 {
		s = 1
	}
	h := float64(len(ct.rows)+1) * ct.rowH * s
	return geometry.RectFromCenter(geometry.Pt(ct.cx, ct.cy), ct.width*s, h)
}

func (ct *CompareTable) Render(r render.Renderer, ctx style.Context) {
	if ct.reveal <= 0 || ct.scale <= 0 || len(ct.headers) == 0 {
		return
	}
	eff := ctx.Resolve(ct.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * ct.reveal
	if op <= 0 {
		return
	}
	face := resolveSans(ctx)
	s := ct.scale
	b := ct.Bounds()
	w, h := b.Width(), b.Height()
	x0, y0 := b.Min.X, b.Min.Y
	rowH := ct.rowH * s
	fpx := ct.fontSize * s

	drawCardShell(r, x0, y0, w, h, 14*s, op)

	cols := len(ct.headers)
	colW := w / float64(cols)

	// Header strip
	hdrY := y0 + h - rowH
	r.DrawPath(geometry.RectanglePath(x0+2*s, hdrY, w-4*s, rowH-2*s, 10*s), render.PathStyle{
		Fill: style.ApplyOpacity(colChrome, op),
	})
	for ci, hdr := range ct.headers {
		cx := x0 + (float64(ci)+0.5)*colW
		r.DrawText(hdr, cx, hdrY+rowH/2, render.TextStyle{
			Face:     face,
			Size:     fpx,
			Bold:     true,
			Color:    style.ApplyOpacity(colCyan, op),
			Align:    render.AlignCenter,
			Baseline: render.BaselineMiddle,
		})
	}

	// Rows
	for ri := 0; ri < ct.visibleRows && ri < len(ct.rows); ri++ {
		ry := hdrY - float64(ri+1)*rowH
		if ri%2 == 1 {
			r.DrawPath(geometry.RectanglePath(x0+2*s, ry, w-4*s, rowH, 0), render.PathStyle{
				Fill: style.ApplyOpacity(color.RGBA{0x14, 0x1D, 0x33, 0xFF}, op*0.55),
			})
		}
		r.DrawPath(geometry.LinePath(geometry.Pt(x0+8*s, ry+rowH), geometry.Pt(x0+w-8*s, ry+rowH)), render.PathStyle{
			Stroke:      style.ApplyOpacity(colBorder, op*0.7),
			StrokeWidth: 1 * s,
		})
		row := ct.rows[ri]
		for ci := 0; ci < cols && ci < len(row); ci++ {
			cell := row[ci]
			cx := x0 + (float64(ci)+0.5)*colW
			if ri == ct.hlRow && ci == ct.hlCol {
				r.DrawPath(geometry.RectanglePath(x0+float64(ci)*colW+4*s, ry+4*s, colW-8*s, rowH-8*s, 8*s), render.PathStyle{
					Fill:        style.ApplyOpacity(color.RGBA{0x1E, 0x3A, 0x5F, 0xFF}, op),
					Stroke:      style.ApplyOpacity(colAmber, op),
					StrokeWidth: 2.5 * s,
					GlowColor:   style.ApplyOpacity(colAmber, op),
					GlowRadius:  5 * s,
				})
			}
			col := classifyCellColor(cell, ci == 0)
			if col != colWhite && !(ri == ct.hlRow && ci == ct.hlCol) {
				drawPillBadge(r, cx, ry+rowH/2, fpx*0.86, face, cell, col, op)
				continue
			}
			r.DrawText(cell, cx, ry+rowH/2, render.TextStyle{
				Face:     face,
				Size:     fpx * 0.94,
				Bold:     ci == 0 || col != colWhite,
				Color:    style.ApplyOpacity(col, op),
				Align:    render.AlignCenter,
				Baseline: render.BaselineMiddle,
			})
		}
	}
}

func classifyCellColor(s string, isFirstCol bool) color.Color {
	if isFirstCol {
		return colWhite
	}
	low := strings.ToLower(s)
	switch {
	case strings.Contains(s, "✓") || strings.Contains(s, "O(1)") || strings.Contains(low, "atomic") ||
		strings.Contains(low, "ok") || strings.Contains(low, "best") || strings.Contains(low, "exact") || strings.Contains(low, "0.003%"):
		return colGreen
	case strings.Contains(s, "✗") || strings.Contains(s, "O(N)") || strings.Contains(low, "2x") ||
		strings.Contains(low, "race") || strings.Contains(low, "fail") || strings.Contains(low, "spike"):
		return colRed
	case strings.Contains(s, "~") || strings.Contains(low, "queue") || strings.Contains(low, "heavy"):
		return colAmber
	default:
		return colWhite
	}
}
