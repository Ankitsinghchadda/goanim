package cs

import (
	"fmt"
	"image/color"
	"math"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
)

type arrayPointer struct {
	idx   int
	label string
	above bool
	color color.Color
}

// DataArray renders an indexed array, FIFO queue, or ring-buffer strip with
// cell values, zero-based index labels, cell highlights, and named pointers.
type DataArray struct {
	seed       int64
	cells      []string
	cellW      float64
	cellH      float64
	title      string
	highlights map[int]color.Color
	pointers   []arrayPointer
	cx, cy     float64
	reveal     float64
	scale      float64
	zIndex     int
	style      style.Style
}

// NewDataArray builds a DataArray centered at (0, 0).
func NewDataArray(seed int64, cells []string, cellW, cellH float64) *DataArray {
	if cellW <= 0 {
		cellW = 92
	}
	if cellH <= 0 {
		cellH = 68
	}
	return &DataArray{
		seed:       seed,
		cells:      append([]string(nil), cells...),
		cellW:      cellW,
		cellH:      cellH,
		highlights: map[int]color.Color{},
		reveal:     1,
		scale:      1,
	}
}

func (da *DataArray) MoveTo(x, y float64) *DataArray { da.cx, da.cy = x, y; return da }
func (da *DataArray) SetPosition(x, y float64)       { da.cx, da.cy = x, y }
func (da *DataArray) Position() (float64, float64)   { return da.cx, da.cy }
func (da *DataArray) WithTitle(t string) *DataArray  { da.title = t; return da }
func (da *DataArray) SetCells(cells []string)        { da.cells = append([]string(nil), cells...) }
func (da *DataArray) WithHighlight(idx int, col color.Color) *DataArray {
	da.highlights[idx] = col
	return da
}
func (da *DataArray) WithPointer(idx int, label string, above bool, col color.Color) *DataArray {
	if col == nil {
		col = colAmber
	}
	da.pointers = append(da.pointers, arrayPointer{
		idx:   idx,
		label: label,
		above: above,
		color: col,
	})
	return da
}
func (da *DataArray) ClearPointers()              { da.pointers = da.pointers[:0] }
func (da *DataArray) WithZIndex(z int) *DataArray { da.zIndex = z; return da }
func (da *DataArray) ZIndex() int                 { return da.zIndex }
func (da *DataArray) Children() []mobject.Mobject { return nil }
func (da *DataArray) Seed() int64                 { return da.seed }
func (da *DataArray) Style() *style.Style         { return &da.style }
func (da *DataArray) SetStyle(s style.Style)      { da.style = s }
func (da *DataArray) SetReveal(v float64)         { da.reveal = clamp01(v) }
func (da *DataArray) Reveal() float64             { return da.reveal }
func (da *DataArray) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	da.scale = s
}
func (da *DataArray) VisualScale() float64 { return da.scale }

func (da *DataArray) Bounds() geometry.Rect {
	s := da.scale
	if s <= 0 {
		s = 1
	}
	n := len(da.cells)
	if n < 1 {
		n = 1
	}
	w := float64(n)*da.cellW*s + 20*s
	h := da.cellH*s + 96*s
	if da.title != "" {
		hasAbovePtr := false
		for _, ptr := range da.pointers {
			if ptr.above {
				hasAbovePtr = true
				break
			}
		}
		if hasAbovePtr {
			h += 76 * s
		} else {
			h += 36 * s
		}
	}
	return geometry.RectFromCenter(geometry.Pt(da.cx, da.cy), w, h)
}

func (da *DataArray) Render(r render.Renderer, ctx style.Context) {
	if da.reveal <= 0 || da.scale <= 0 || len(da.cells) == 0 {
		return
	}
	eff := ctx.Resolve(da.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * da.reveal
	if op <= 0 {
		return
	}
	face := resolveSans(ctx)
	mono := ctx.Fonts[style.FontMono]
	if mono == nil {
		mono = render.DefaultMono()
	}

	s := da.scale
	n := len(da.cells)
	cw := da.cellW * s
	ch := da.cellH * s
	totalW := float64(n) * cw
	startX := da.cx - totalW/2

	if da.title != "" {
		titleY := da.cy + ch/2 + 58*s
		for _, ptr := range da.pointers {
			if ptr.above {
				titleY = da.cy + ch/2 + 92*s
				break
			}
		}
		r.DrawText(da.title, da.cx, titleY, render.TextStyle{
			Face:     face,
			Size:     44 * s,
			Bold:     true,
			Color:    style.ApplyOpacity(colWhite, op),
			Align:    render.AlignCenter,
			Baseline: render.BaselineMiddle,
		})
	}

	for i, val := range da.cells {
		cx := startX + (float64(i)+0.5)*cw
		bx := startX + float64(i)*cw
		cellOpts := render.DefaultStudioCardOptions()
		cellOpts.CornerRadius = 9 * s
		cellOpts.Shadow = false
		cellOpts.BorderColor = colBorder
		cellOpts.BorderWidth = 1.8 * s
		cellOpts.Opacity = op
		if hc, ok := da.highlights[i]; ok && hc != nil {
			cellOpts.TopColor = color.RGBA{0x1B, 0x32, 0x54, 0xFF}
			cellOpts.BottomColor = color.RGBA{0x0F, 0x1D, 0x35, 0xFF}
			cellOpts.BorderColor = hc
			cellOpts.BorderWidth = 2.4 * s
			cellOpts.AccentColor = hc
			cellOpts.AccentAlpha = 0.22
		}
		render.DrawStudioCard(r, geometry.Rect{
			Min: geometry.Pt(bx+2*s, da.cy-ch/2),
			Max: geometry.Pt(bx+cw-2*s, da.cy+ch/2),
		}, cellOpts)
		r.DrawText(val, cx, da.cy, render.TextStyle{
			Face:     mono,
			Size:     math.Min(44*s, cw*0.52),
			Bold:     true,
			Color:    style.ApplyOpacity(colWhite, op),
			Align:    render.AlignCenter,
			Baseline: render.BaselineMiddle,
		})
		// Index label beneath cell
		r.DrawText(fmt.Sprintf("%d", i), cx, da.cy-ch/2-18*s, render.TextStyle{
			Face:     mono,
			Size:     32 * s,
			Color:    style.ApplyOpacity(colMuted, op),
			Align:    render.AlignCenter,
			Baseline: render.BaselineMiddle,
		})
	}

	// Render pointers above/below specified cell indices.
	for _, ptr := range da.pointers {
		if ptr.idx < 0 || ptr.idx >= n {
			continue
		}
		cx := startX + (float64(ptr.idx)+0.5)*cw
		if ptr.above {
			tipY := da.cy + ch/2 + 4*s
			tailY := tipY + 26*s
			r.DrawPath(geometry.LinePath(geometry.Pt(cx, tailY), geometry.Pt(cx, tipY)), render.PathStyle{
				Stroke:      style.ApplyOpacity(ptr.color, op),
				StrokeWidth: 2.5 * s,
			})
			drawArrowHead(r, cx, tailY, cx, tipY, 8*s, style.ApplyOpacity(ptr.color, op))
			r.DrawText(ptr.label, cx, tailY+14*s, render.TextStyle{
				Face:     mono,
				Size:     36 * s,
				Bold:     true,
				Color:    style.ApplyOpacity(ptr.color, op),
				Align:    render.AlignCenter,
				Baseline: render.BaselineMiddle,
			})
		} else {
			tipY := da.cy - ch/2 - 32*s
			tailY := tipY - 26*s
			r.DrawPath(geometry.LinePath(geometry.Pt(cx, tailY), geometry.Pt(cx, tipY)), render.PathStyle{
				Stroke:      style.ApplyOpacity(ptr.color, op),
				StrokeWidth: 2.5 * s,
			})
			drawArrowHead(r, cx, tailY, cx, tipY, 8*s, style.ApplyOpacity(ptr.color, op))
			r.DrawText(ptr.label, cx, tailY-14*s, render.TextStyle{
				Face:     mono,
				Size:     36 * s,
				Bold:     true,
				Color:    style.ApplyOpacity(ptr.color, op),
				Align:    render.AlignCenter,
				Baseline: render.BaselineMiddle,
			})
		}
	}
}
