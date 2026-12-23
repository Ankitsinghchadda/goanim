// Package cs provides animated computer-science and distributed-systems
// teaching primitives: SequenceDiagram, PacketStream, and DataArray.
package cs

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

type seqMsg struct {
	fromIdx int
	toIdx   int
	label   string
	color   color.Color
	dashed  bool
}

type seqBracket struct {
	startMsg int
	endMsg   int
	label    string
	color    color.Color
}

// SequenceDiagram renders actor lifelines, progressive animated message arrows,
// self-calls, and optional side-bracket callouts for race/latency windows.
type SequenceDiagram struct {
	seed        int64
	actors      []string
	msgs        []seqMsg
	brackets    []seqBracket
	cx, cy      float64
	w, h        float64
	visibleMsgs float64
	reveal      float64
	scale       float64
	zIndex      int
	style       style.Style
}

// NewSequenceDiagram constructs a SequenceDiagram centered at (0, 0).
func NewSequenceDiagram(seed int64, actors []string, w, h float64) *SequenceDiagram {
	return &SequenceDiagram{
		seed:   seed,
		actors: append([]string(nil), actors...),
		w:      w,
		h:      h,
		reveal: 1,
		scale:  1,
	}
}

// AddMessage appends a message arrow from actor fromIdx to toIdx.
func (sd *SequenceDiagram) AddMessage(fromIdx, toIdx int, label string, col color.Color, dashed bool) *SequenceDiagram {
	sd.msgs = append(sd.msgs, seqMsg{
		fromIdx: fromIdx,
		toIdx:   toIdx,
		label:   label,
		color:   col,
		dashed:  dashed,
	})
	sd.visibleMsgs = float64(len(sd.msgs))
	return sd
}

// AddBracket adds a right-side bracket spanning [startMsg, endMsg] inclusive.
func (sd *SequenceDiagram) AddBracket(startMsg, endMsg int, label string, col color.Color) *SequenceDiagram {
	if endMsg < startMsg {
		startMsg, endMsg = endMsg, startMsg
	}
	sd.brackets = append(sd.brackets, seqBracket{
		startMsg: startMsg,
		endMsg:   endMsg,
		label:    label,
		color:    col,
	})
	return sd
}

func (sd *SequenceDiagram) MoveTo(x, y float64) *SequenceDiagram { sd.cx, sd.cy = x, y; return sd }
func (sd *SequenceDiagram) SetPosition(x, y float64)             { sd.cx, sd.cy = x, y }
func (sd *SequenceDiagram) Position() (float64, float64)         { return sd.cx, sd.cy }
func (sd *SequenceDiagram) WithZIndex(z int) *SequenceDiagram    { sd.zIndex = z; return sd }
func (sd *SequenceDiagram) ZIndex() int                          { return sd.zIndex }
func (sd *SequenceDiagram) Children() []mobject.Mobject          { return nil }
func (sd *SequenceDiagram) Seed() int64                          { return sd.seed }
func (sd *SequenceDiagram) Style() *style.Style                  { return &sd.style }
func (sd *SequenceDiagram) SetStyle(s style.Style)               { sd.style = s }
func (sd *SequenceDiagram) SetReveal(v float64)                  { sd.reveal = clamp01(v) }
func (sd *SequenceDiagram) Reveal() float64                      { return sd.reveal }
func (sd *SequenceDiagram) SetVisibleMessages(f float64) {
	if f < 0 {
		f = 0
	}
	if f > float64(len(sd.msgs)) {
		f = float64(len(sd.msgs))
	}
	sd.visibleMsgs = f
}
func (sd *SequenceDiagram) SetVisualScale(s float64) {
	if s < 0 {
		s = 0
	}
	sd.scale = s
}
func (sd *SequenceDiagram) VisualScale() float64 { return sd.scale }

// PlayMessagesAnim sequentially animates message arrows from 0 to len(msgs).
func (sd *SequenceDiagram) PlayMessagesAnim(dur time.Duration) animation.Animation {
	sd.visibleMsgs = 0
	return animation.Tween(dur, nil, func(p float64) {
		sd.SetVisibleMessages(p * float64(len(sd.msgs)))
	})
}

func (sd *SequenceDiagram) Bounds() geometry.Rect {
	s := sd.scale
	if s <= 0 {
		s = 1
	}
	return geometry.RectFromCenter(geometry.Pt(sd.cx, sd.cy), sd.w*s, sd.h*s)
}

func (sd *SequenceDiagram) Render(r render.Renderer, ctx style.Context) {
	if sd.reveal <= 0 || sd.scale <= 0 || len(sd.actors) == 0 {
		return
	}
	eff := ctx.Resolve(sd.style)
	tok := style.TokensFor(eff)
	op := tok.OpacityScale * sd.reveal
	if op <= 0 {
		return
	}
	face := resolveSans(ctx)
	s := sd.scale
	b := sd.Bounds()
	w, h := b.Width(), b.Height()
	x0, y0 := b.Min.X, b.Min.Y

	// Studio glass card backdrop
	co := render.DefaultStudioCardOptions()
	co.CornerRadius = 14 * s
	co.BorderColor = colBorder
	co.AccentColor = colCyan
	co.AccentAlpha = 0.09
	co.Opacity = op
	render.DrawStudioCard(r, b, co)

	rightReserve := 0.0
	if len(sd.brackets) > 0 {
		rightReserve = math.Min(w*0.20, 170*s)
	}
	padX := 34 * s
	padY := 26 * s
	usableW := w - 2*padX - rightReserve
	headerH := 50 * s
	headerY := y0 + h - padY - headerH/2
	lifelineTop := headerY - headerH/2 - 6*s
	lifelineBot := y0 + padY

	nActors := len(sd.actors)
	actorW := math.Min((usableW/float64(nActors))*0.74, 190*s)
	actorX := make([]float64, nActors)
	for i := 0; i < nActors; i++ {
		if nActors == 1 {
			actorX[i] = x0 + padX + usableW/2
		} else {
			span := usableW - actorW
			actorX[i] = x0 + padX + actorW/2 + span*(float64(i)/float64(nActors-1))
		}
	}

	// Actor boxes + vertical dashed lifelines
	for i, name := range sd.actors {
		ax := actorX[i]
		r.DrawPath(geometry.LinePath(geometry.Pt(ax, lifelineTop), geometry.Pt(ax, lifelineBot)), render.PathStyle{
			Stroke:      style.ApplyOpacity(colBorder, op*0.9),
			StrokeWidth: 2 * s,
			DashArray:   []float64{8 * s, 6 * s},
		})
		actorOpts := render.DefaultStudioCardOptions()
		actorOpts.CornerRadius = 10 * s
		actorOpts.TopColor = color.RGBA{0x1E, 0x29, 0x3B, 0xFF}
		actorOpts.BottomColor = color.RGBA{0x12, 0x1A, 0x2B, 0xFF}
		actorOpts.BorderColor = colCyan
		actorOpts.BorderWidth = 1.8 * s
		actorOpts.AccentColor = colCyan
		actorOpts.AccentAlpha = 0.14
		actorOpts.Opacity = op
		render.DrawStudioCard(r, geometry.RectFromCenter(geometry.Pt(ax, headerY), actorW, headerH), actorOpts)
		r.DrawText(name, ax, headerY, render.TextStyle{
			Face:     face,
			Size:     42 * s,
			Bold:     true,
			Color:    style.ApplyOpacity(colWhite, op),
			Align:    render.AlignCenter,
			Baseline: render.BaselineMiddle,
		})
	}

	nMsgs := len(sd.msgs)
	if nMsgs == 0 {
		return
	}
	msgTop := lifelineTop - 22*s
	msgBot := lifelineBot + 18*s
	rowStep := (msgTop - msgBot) / math.Max(1, float64(nMsgs))
	rowY := func(idx int) float64 {
		return msgTop - (float64(idx)+0.5)*rowStep
	}

	for i, msg := range sd.msgs {
		prog := sd.visibleMsgs - float64(i)
		if prog <= 0 {
			continue
		}
		if prog > 1 {
			prog = 1
		}
		if msg.fromIdx < 0 || msg.fromIdx >= nActors || msg.toIdx < 0 || msg.toIdx >= nActors {
			continue
		}
		y := rowY(i)
		fx := actorX[msg.fromIdx]
		tx := actorX[msg.toIdx]
		col := msg.color
		if col == nil {
			col = colWhite
		}
		st := render.PathStyle{
			Stroke:      style.ApplyOpacity(col, op),
			StrokeWidth: 2.8 * s,
			StrokeCap:   render.CapRound,
		}
		if msg.dashed {
			st.DashArray = []float64{8 * s, 6 * s}
		}

		if msg.fromIdx == msg.toIdx {
			// Self-call loop on actor lifeline
			loopW := 48 * s * prog
			loopH := math.Min(rowStep*0.55, 28*s)
			p := &geometry.Path{}
			p.MoveTo(fx, y+loopH/2)
			p.LineTo(fx+loopW, y+loopH/2)
			p.LineTo(fx+loopW, y-loopH/2)
			p.LineTo(fx, y-loopH/2)
			r.DrawPath(p, st)
			if prog > 0.75 {
				drawArrowHead(r, fx+loopW, y-loopH/2, fx, y-loopH/2, 9*s, style.ApplyOpacity(col, op))
			}
			r.DrawText(msg.label, fx+loopW+10*s, y, render.TextStyle{
				Face:     face,
				Size:     36 * s,
				Bold:     true,
				Color:    style.ApplyOpacity(col, op*prog),
				Align:    render.AlignLeft,
				Baseline: render.BaselineMiddle,
			})
			continue
		}

		curX := fx + (tx-fx)*prog
		st.GlowColor = style.ApplyOpacity(col, op*0.7)
		st.GlowRadius = 3.5 * s
		r.DrawPath(geometry.LinePath(geometry.Pt(fx, y), geometry.Pt(curX, y)), st)
		if prog > 0.25 {
			drawArrowHead(r, fx, y, curX, y, 10*s, style.ApplyOpacity(col, op))
		}
		if msg.label != "" {
			midX := (fx + tx) / 2
			r.DrawText(msg.label, midX, y+15*s, render.TextStyle{
				Face:     face,
				Size:     36 * s,
				Bold:     true,
				Color:    style.ApplyOpacity(col, op*math.Min(1, prog*1.5)),
				Align:    render.AlignCenter,
				Baseline: render.BaselineMiddle,
			})
		}
	}

	// Render right-side callout brackets (e.g. race window)
	for _, br := range sd.brackets {
		if sd.visibleMsgs < float64(br.startMsg)+0.5 {
			continue
		}
		yHi := rowY(br.startMsg) + rowStep*0.28
		yLo := rowY(br.endMsg) - rowStep*0.28
		bx := x0 + w - rightReserve - 6*s
		bCol := br.color
		if bCol == nil {
			bCol = colAmber
		}
		tick := 12 * s
		bp := &geometry.Path{}
		bp.MoveTo(bx, yHi)
		bp.LineTo(bx+tick, yHi)
		bp.LineTo(bx+tick, yLo)
		bp.LineTo(bx, yLo)
		r.DrawPath(bp, render.PathStyle{
			Stroke:      style.ApplyOpacity(bCol, op),
			StrokeWidth: 2.8 * s,
			StrokeJoin:  render.JoinRound,
		})
		midY := (yHi + yLo) / 2
		lx := bx + tick + 14*s
		bw := float64(len([]rune(br.label)))*36*s*0.32 + 24*s
		if face != nil {
			if mw, ok := render.MeasureTextBold(face, br.label, 34*s, true); ok && mw > 0 {
				bw = mw + 24*s
			}
		}
		bh := 28 * s
		r.DrawPath(geometry.RectanglePath(lx, midY-bh/2, bw, bh, bh/2), render.PathStyle{
			Fill:        style.ApplyOpacity(bCol, op*0.18),
			Stroke:      style.ApplyOpacity(bCol, op*0.60),
			StrokeWidth: 1.4 * s,
		})
		r.DrawText(br.label, lx+bw/2, midY, render.TextStyle{
			Face:     face,
			Size:     34 * s,
			Bold:     true,
			Color:    style.ApplyOpacity(bCol, op),
			Align:    render.AlignCenter,
			Baseline: render.BaselineMiddle,
		})
	}
}

func drawArrowHead(r render.Renderer, fx, fy, tx, ty, size float64, col color.Color) {
	dx, dy := tx-fx, ty-fy
	dist := math.Hypot(dx, dy)
	if dist < 1e-3 {
		return
	}
	ux, uy := dx/dist, dy/dist
	px, py := -uy, ux
	p1 := geometry.Pt(tx-ux*size+px*size*0.55, ty-uy*size+py*size*0.55)
	p2 := geometry.Pt(tx-ux*size-px*size*0.55, ty-uy*size-py*size*0.55)
	head := &geometry.Path{}
	head.MoveTo(tx, ty)
	head.LineTo(p1.X, p1.Y)
	head.LineTo(p2.X, p2.Y)
	head.Close()
	r.DrawPath(head, render.PathStyle{Fill: col})
}

var (
	colBorder = color.RGBA{0x33, 0x41, 0x55, 0xFF}
	colWhite  = color.RGBA{0xF8, 0xFA, 0xFC, 0xFF}
	colMuted  = color.RGBA{0x94, 0xA3, 0xB8, 0xFF}
	colCyan   = color.RGBA{0x22, 0xD3, 0xEE, 0xFF}
	colAmber  = color.RGBA{0xFB, 0xBF, 0x24, 0xFF}
	colRed    = color.RGBA{0xF8, 0x71, 0x71, 0xFF}
)

func resolveSans(ctx style.Context) render.FontFace {
	if f := ctx.Fonts[style.FontSans]; f != nil {
		return f
	}
	if def := render.DefaultInter(); def != nil {
		return def
	}
	if f := ctx.FontFace(style.FontHandDrawn); f != nil {
		return f
	}
	return render.DefaultMono()
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
