package geometry

import "math"

// Path morphing: interpolate one path into another by flattening both
// to polylines, resampling each subpath to a matched point count,
// aligning closed loops (start-point rotation + winding), and lerping
// point-wise. This is what animation.Morph renders per frame.

// morphSamples is the per-subpath resolution morphs interpolate at.
// High enough that straight edges and curves both read cleanly at
// 1080p; cheap enough to compute per frame.
const morphSamples = 96

// subpathPoints is one flattened subpath.
type subpathPoints struct {
	pts    []Point
	closed bool
}

// flattenForMorph splits p into per-subpath polylines. Cubic segments
// are sampled uniformly — morphs re-render every frame anyway, so
// adaptive flattening buys nothing here.
func flattenForMorph(p *Path) []subpathPoints {
	var subs []subpathPoints
	var cur *subpathPoints
	var pos Point
	for _, c := range p.Cmds {
		switch c.Kind {
		case CmdMove:
			subs = append(subs, subpathPoints{pts: []Point{c.P0}})
			cur = &subs[len(subs)-1]
			pos = c.P0
		case CmdLine:
			if cur == nil {
				subs = append(subs, subpathPoints{pts: []Point{pos}})
				cur = &subs[len(subs)-1]
			}
			cur.pts = append(cur.pts, c.P0)
			pos = c.P0
		case CmdCurve:
			if cur == nil {
				subs = append(subs, subpathPoints{pts: []Point{pos}})
				cur = &subs[len(subs)-1]
			}
			const steps = 12
			for i := 1; i <= steps; i++ {
				t := float64(i) / steps
				cur.pts = append(cur.pts, cubicAt(pos, c.P0, c.P1, c.P2, t))
			}
			pos = c.P2
		case CmdClose:
			if cur != nil {
				cur.closed = true
				cur = nil
			}
		}
	}
	// Drop degenerate single-point subpaths.
	out := subs[:0]
	for _, s := range subs {
		if len(s.pts) >= 2 {
			out = append(out, s)
		}
	}
	return out
}

func cubicAt(p0, c1, c2, p1 Point, t float64) Point {
	u := 1 - t
	return Point{
		X: u*u*u*p0.X + 3*u*u*t*c1.X + 3*u*t*t*c2.X + t*t*t*p1.X,
		Y: u*u*u*p0.Y + 3*u*u*t*c1.Y + 3*u*t*t*c2.Y + t*t*t*p1.Y,
	}
}

// resample returns n points evenly spaced by arc length along the
// polyline (which is treated as a loop when closed — the returned
// points then exclude the duplicate endpoint).
func resample(s subpathPoints, n int) []Point {
	pts := s.pts
	if s.closed && pts[0] != pts[len(pts)-1] {
		pts = append(append([]Point(nil), pts...), pts[0])
	}
	// Cumulative arc length.
	acc := make([]float64, len(pts))
	for i := 1; i < len(pts); i++ {
		acc[i] = acc[i-1] + dist(pts[i-1], pts[i])
	}
	total := acc[len(acc)-1]
	if total == 0 {
		out := make([]Point, n)
		for i := range out {
			out[i] = pts[0]
		}
		return out
	}
	denom := float64(n - 1)
	if s.closed {
		denom = float64(n) // last sample stops short of the seam
	}
	out := make([]Point, n)
	seg := 1
	for i := 0; i < n; i++ {
		want := total * float64(i) / denom
		for seg < len(pts)-1 && acc[seg] < want {
			seg++
		}
		span := acc[seg] - acc[seg-1]
		f := 0.0
		if span > 0 {
			f = (want - acc[seg-1]) / span
		}
		out[i] = Point{
			X: pts[seg-1].X + (pts[seg].X-pts[seg-1].X)*f,
			Y: pts[seg-1].Y + (pts[seg].Y-pts[seg-1].Y)*f,
		}
	}
	return out
}

func dist(a, b Point) float64 { return math.Hypot(b.X-a.X, b.Y-a.Y) }

func signedArea(pts []Point) float64 {
	var a float64
	for i := range pts {
		j := (i + 1) % len(pts)
		a += pts[i].X*pts[j].Y - pts[j].X*pts[i].Y
	}
	return a / 2
}

func reversePts(pts []Point) {
	for i, j := 0, len(pts)-1; i < j; i, j = i+1, j-1 {
		pts[i], pts[j] = pts[j], pts[i]
	}
}

func centroid(pts []Point) Point {
	var c Point
	for _, p := range pts {
		c.X += p.X
		c.Y += p.Y
	}
	c.X /= float64(len(pts))
	c.Y /= float64(len(pts))
	return c
}

// alignLoop rotates b's start index (and matches a's winding) so that
// point-wise interpolation doesn't twist the shape inside-out or spin
// it through itself.
func alignLoop(a, b []Point) {
	if signedArea(a)*signedArea(b) < 0 {
		reversePts(b)
	}
	n := len(b)
	bestOff, bestCost := 0, math.Inf(1)
	for off := 0; off < n; off++ {
		var cost float64
		for i := 0; i < n; i += 4 { // every 4th point is plenty to pick an offset
			d := dist(a[i], b[(i+off)%n])
			cost += d * d
		}
		if cost < bestCost {
			bestCost, bestOff = cost, off
		}
	}
	if bestOff != 0 {
		rot := make([]Point, n)
		for i := range rot {
			rot[i] = b[(i+bestOff)%n]
		}
		copy(b, rot)
	}
}

// MorphPaths returns the interpolation of from → to at t ∈ [0, 1].
// Subpaths are paired by index; a surplus subpath on either side
// collapses to (or grows from) its own centroid, so shapes with
// different subpath counts still morph without popping.
func MorphPaths(from, to *Path, t float64) *Path {
	if t <= 0 {
		return from
	}
	if t >= 1 {
		return to
	}
	fs := flattenForMorph(from)
	ts := flattenForMorph(to)
	count := len(fs)
	if len(ts) > count {
		count = len(ts)
	}
	out := NewPath()
	for i := 0; i < count; i++ {
		var a, b subpathPoints
		switch {
		case i < len(fs) && i < len(ts):
			a, b = fs[i], ts[i]
		case i < len(fs): // surplus source subpath: collapse to its centroid
			a = fs[i]
			b = subpathPoints{pts: []Point{centroid(fs[i].pts), centroid(fs[i].pts)}, closed: fs[i].closed}
		default: // surplus target subpath: grow from its centroid
			b = ts[i]
			a = subpathPoints{pts: []Point{centroid(ts[i].pts), centroid(ts[i].pts)}, closed: ts[i].closed}
		}
		n := morphSamples
		ap := resample(a, n)
		bp := resample(b, n)
		closed := a.closed || b.closed
		if a.closed && b.closed {
			alignLoop(ap, bp)
		}
		out.MoveTo(lerp(ap[0].X, bp[0].X, t), lerp(ap[0].Y, bp[0].Y, t))
		for k := 1; k < n; k++ {
			out.LineTo(lerp(ap[k].X, bp[k].X, t), lerp(ap[k].Y, bp[k].Y, t))
		}
		if closed {
			out.Close()
		}
	}
	return out
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }
