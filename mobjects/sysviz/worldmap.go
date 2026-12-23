package sysviz

import (
	_ "embed"
	"encoding/binary"
	"image/color"
	"math"
	"sync"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
)

// land110m.bin is Natural Earth 1:110m land (public domain) without
// Antarctica: u16 ring count, then per ring a u16 point count and
// little-endian int16 lon, lat pairs in hundredths of a degree.
//
//go:embed land110m.bin
var landData []byte

var landRings = sync.OnceValue(func() [][]geometry.Point {
	b := landData
	u16 := func() int { v := binary.LittleEndian.Uint16(b); b = b[2:]; return int(v) }
	rings := make([][]geometry.Point, u16())
	for i := range rings {
		rings[i] = make([]geometry.Point, u16())
		for k := range rings[i] {
			lon, lat := int16(u16()), int16(u16())
			rings[i][k] = geometry.Pt(float64(lon)/100, float64(lat)/100)
		}
	}
	return rings
})

// WorldMap is a flat world map that places things by latitude and
// longitude.
type WorldMap struct {
	Base[WorldMap]
	pins []*Pin
	path *geometry.Path
}

// NewWorldMap constructs a map w units wide. It covers 78°N to 56°S.
func NewWorldMap(seed int64, w float64) *WorldMap {
	m := &WorldMap{}
	m.init(m, seed, w, w*mapSpan/360, m.paint)
	m.z = -3 // under links
	return m
}

const mapTop, mapBottom = 78.0, -56.0

// mapSpan is the map height in projected degrees: the equirectangular
// latitudes stretched by 1.15 to look natural at mid-latitudes.
const mapSpan = (mapTop - mapBottom) * 1.15

func (m *WorldMap) local(lat, lon float64) geometry.Point {
	u := m.w / 360
	return geometry.Pt(lon*u, (lat-(mapTop+mapBottom)/2)*1.15*u)
}

// At converts a latitude and longitude to scene coordinates.
func (m *WorldMap) At(lat, lon float64) geometry.Point {
	p := m.local(lat, lon).Scale(m.scale)
	return geometry.Pt(m.x+p.X, m.y+p.Y)
}

// Pin marks a place on a WorldMap. It is a mobject, so links can attach
// to it, and it follows its map.
type Pin struct {
	Base[Pin]
	m        *WorldMap
	lat, lon float64
	label    string
	color    color.RGBA
	glyph    Glyph
	left     bool
	pulse    float64
}

// Pin adds a dot at a place. Add the returned mobject to the scene.
func (m *WorldMap) Pin(seed int64, label string, lat, lon float64, c color.RGBA) *Pin {
	n := &Pin{m: m, lat: lat, lon: lon, label: label, color: c}
	n.init(n, seed, 16, 16, n.paint)
	n.z = 1
	m.pins = append(m.pins, n)
	m.place()
	return n
}

// WithGlyph draws the pin as a tile, e.g. GlyphGlobe for an edge server.
func (n *Pin) WithGlyph(g Glyph) *Pin { n.glyph, n.w, n.h = g, 46, 46; return n }

// WithLabelLeft puts the label to the left of the pin.
func (n *Pin) WithLabelLeft() *Pin { n.left = true; return n }

// Ping sends n rings out from the pin.
func (n *Pin) Ping(rings float64, dur time.Duration) animation.Animation {
	return loop(n, dur, &n.pulse, rings)
}

func (n *Pin) paint(p *pen) {
	if f := n.pulse - math.Floor(n.pulse); f > 0 {
		p.circle(0, 0, 10+36*f, ink{stroke: mix(n.color, Background, f), w: 2.5})
	}
	r := 8.0
	if n.glyph != GlyphNone {
		r = 25
		p.rect(0, 0, 46, 46, 7, ink{fill: tint(n.color, .22), stroke: n.color, w: 2.4})
		drawGlyph(p, n.glyph, 0, 0, 28, mix(n.color, Ink, .4))
	} else {
		p.circle(0, 0, 8, ink{fill: n.color, stroke: Background, w: 2})
	}
	if n.left {
		p.text(n.label, -r-9, 0, 21, serif, Ink, render.AlignRight, false)
	} else {
		p.text(n.label, r+9, 0, 21, serif, Ink, render.AlignLeft, false)
	}
}

// place moves pins with the map.
func (m *WorldMap) place() {
	for _, n := range m.pins {
		pt := m.At(n.lat, n.lon)
		n.x, n.y = pt.X, pt.Y
	}
}

// MoveTo centers the map and carries its pins along.
func (m *WorldMap) MoveTo(x, y float64) *WorldMap { m.SetPosition(x, y); return m }

// SetPosition implements animation.Positioner.
func (m *WorldMap) SetPosition(x, y float64) { m.x, m.y = x, y; m.place() }

// WithScale scales the map; pins keep their size but stay in place.
func (m *WorldMap) WithScale(s float64) *WorldMap { m.SetVisualScale(s); return m }

// SetVisualScale implements animation.Scaler.
func (m *WorldMap) SetVisualScale(s float64) { m.scale = math.Max(0, s); m.place() }

var _ mobject.Attachable = (*Pin)(nil)

func (m *WorldMap) paint(p *pen) {
	if m.path == nil {
		m.path = geometry.NewPath()
		for _, ring := range landRings() {
			for _, q := range wrapRing(ring) {
				for i, v := range q {
					pt := m.local(v.Y, v.X)
					if i == 0 {
						m.path.MoveTo(pt.X, pt.Y)
					} else {
						m.path.LineTo(pt.X, pt.Y)
					}
				}
				m.path.Close()
			}
		}
	}
	p.path(m.path, ink{fill: color.RGBA{0x2A, 0x2E, 0x31, 0xFF}, stroke: color.RGBA{0x4C, 0x52, 0x55, 0xFF}, w: 1.4})
}

// wrapRing returns the parts of a lon/lat ring visible on the map. Land
// that crosses the date line (Russia, Fiji) is unrolled into continuous
// longitudes and shown at both edges.
func wrapRing(ring []geometry.Point) [][]geometry.Point {
	un := append([]geometry.Point(nil), ring...)
	lo, hi := un[0].X, un[0].X
	for i := 1; i < len(un); i++ {
		for un[i].X-un[i-1].X > 180 {
			un[i].X -= 360
		}
		for un[i].X-un[i-1].X < -180 {
			un[i].X += 360
		}
		lo, hi = math.Min(lo, un[i].X), math.Max(hi, un[i].X)
	}
	var out [][]geometry.Point
	for _, shift := range []float64{-360, 0, 360} {
		if hi+shift <= -180 || lo+shift >= 180 {
			continue
		}
		q := make([]geometry.Point, len(un))
		for i, v := range un {
			q[i] = geometry.Pt(v.X+shift, v.Y)
		}
		q = clipHalf(q, 1, 0, 180)
		q = clipHalf(q, -1, 0, 180)
		q = clipHalf(q, 0, 1, mapTop)
		q = clipHalf(q, 0, -1, -mapBottom)
		if len(q) > 2 {
			out = append(out, q)
		}
	}
	return out
}

// clipHalf keeps the part of polygon q where a*x + b*y <= c.
func clipHalf(q []geometry.Point, a, b, c float64) []geometry.Point {
	var out []geometry.Point
	for i, p := range q {
		n := q[(i+1)%len(q)]
		dp, dn := a*p.X+b*p.Y-c, a*n.X+b*n.Y-c
		if dp <= 0 {
			out = append(out, p)
		}
		if (dp < 0) != (dn < 0) && dp != dn && dp != 0 && dn != 0 {
			out = append(out, p.Lerp(n, dp/(dp-dn)))
		}
	}
	return out
}
