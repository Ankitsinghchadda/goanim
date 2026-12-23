package systemdesign

import (
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
)

// OutlinePath implementations make the systemdesign mobjects morphable
// (mobject.Outliner): a Client box can melt into a Database cylinder
// mid-story via animation.Morph. Labels are Group children — they hide
// with SetReveal during the morph and pop back on the target.

// OutlinePath returns the client box's clean outline.
func (c *Client) OutlinePath() *geometry.Path { return c.box.rect.OutlinePath() }

// OutlinePath returns the server box's clean outline.
func (s *Server) OutlinePath() *geometry.Path { return s.box.rect.OutlinePath() }

// OutlinePath returns the database cylinder's silhouette: left edge,
// front bottom arc, right edge, and the arc over the top cap — one
// closed path tracing the shape's visual hull, which is what reads as
// "the database" when morphing.
func (d *Database) OutlinePath() *geometry.Path {
	w := d.w * d.scale
	h := d.h * d.scale
	rx := w / 2
	ry := 36.0 * d.scale // cap depth — matches Render
	topCY := d.cy + h/2 - ry
	botCY := d.cy - h/2 + ry
	const k = 0.5523 // cubic-Bezier circle constant

	p := geometry.NewPath()
	p.MoveTo(d.cx-rx, topCY)
	p.LineTo(d.cx-rx, botCY)
	// Front bottom arc, bulging downward, left → right.
	p.CurveTo(d.cx-rx, botCY-k*ry, d.cx-k*rx, botCY-ry, d.cx, botCY-ry)
	p.CurveTo(d.cx+k*rx, botCY-ry, d.cx+rx, botCY-k*ry, d.cx+rx, botCY)
	p.LineTo(d.cx+rx, topCY)
	// Arc over the top cap, bulging upward, right → left.
	p.CurveTo(d.cx+rx, topCY+k*ry, d.cx+k*rx, topCY+ry, d.cx, topCY+ry)
	p.CurveTo(d.cx-k*rx, topCY+ry, d.cx-rx, topCY+k*ry, d.cx-rx, topCY)
	p.Close()
	return p
}

// Interface checks: the domain mobjects are morphable.
var (
	_ mobject.Outliner = (*Client)(nil)
	_ mobject.Outliner = (*Server)(nil)
	_ mobject.Outliner = (*Database)(nil)
)
