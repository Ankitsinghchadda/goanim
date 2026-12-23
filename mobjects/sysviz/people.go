package sysviz

import (
	"image/color"
	"math"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/geometry"
)

// Hair picks a hairstyle.
type Hair uint8

const (
	HairShort Hair = iota
	HairLong
	HairBun
	HairCurly
	HairBald
)

// Look is a character's appearance. Give each recurring character one
// Look and reuse it for the whole video.
type Look struct {
	Skin, HairColor, Shirt, Pants color.RGBA
	Hair                          Hair
	Glasses                       bool
}

// Example looks. Define your own for a series' regular cast.
var (
	LookBuilder = Look{Skin: color.RGBA{0xE9, 0xC4, 0xA0, 0xFF}, HairColor: color.RGBA{0x3C, 0x2E, 0x28, 0xFF}, Shirt: color.RGBA{0x4E, 0x7C, 0xB4, 0xFF}, Pants: color.RGBA{0x8A, 0x55, 0x38, 0xFF}, Hair: HairShort, Glasses: true}
	LookUser    = Look{Skin: color.RGBA{0xC6, 0x8E, 0x65, 0xFF}, HairColor: color.RGBA{0x2A, 0x20, 0x1E, 0xFF}, Shirt: color.RGBA{0x6F, 0xA8, 0x78, 0xFF}, Pants: color.RGBA{0x4A, 0x52, 0x63, 0xFF}, Hair: HairCurly}
	LookCreator = Look{Skin: color.RGBA{0xF1, 0xD0, 0xB5, 0xFF}, HairColor: color.RGBA{0xB5, 0x5B, 0x3C, 0xFF}, Shirt: color.RGBA{0xB0, 0x70, 0xA8, 0xFF}, Pants: color.RGBA{0x3E, 0x44, 0x52, 0xFF}, Hair: HairLong}
)

// Mood sets the face.
type Mood uint8

const (
	Neutral Mood = iota
	Happy
	Sad
	Angry
	Shocked
)

// Gesture sets the arms.
type Gesture uint8

const (
	ArmsDown     Gesture = iota
	Pointing             // front arm forward
	Waving               // front arm up
	HoldingPhone         // front arm bent, phone in hand
	Shrugging            // both forearms out
	Cheering             // both arms up
)

// armPose is shoulder and elbow angles in degrees for the front and
// back arm; 0 hangs straight down, positive swings forward.
type armPose struct{ fs, fe, bs, be, phone float64 }

var gestures = map[Gesture]armPose{
	ArmsDown:     {8, 6, -8, 4, 0},
	Pointing:     {84, 4, -10, 4, 0},
	Waving:       {128, 40, -10, 4, 0},
	HoldingPhone: {36, 92, -8, 4, 1},
	Shrugging:    {32, 84, -32, -84, 0},
	Cheering:     {150, 14, -150, -14, 0},
}

// Person is a full-figure flat character.
type Person struct {
	Base[Person]
	name    string
	look    Look
	mood    Mood
	arms    armPose
	flip    float64
	walk    float64
	walking float64
	blink   float64
}

// NewPerson constructs a character facing right.
func NewPerson(seed int64, name string, look Look) *Person {
	c := &Person{name: name, look: look, arms: gestures[ArmsDown], flip: 1}
	c.init(c, seed, 84, 232, c.paint)
	return c
}

// FacingLeft mirrors the figure.
func (c *Person) FacingLeft() *Person { c.flip = -1; return c }

// WithMood sets the face immediately.
func (c *Person) WithMood(m Mood) *Person { c.mood = m; return c }

// WithGesture sets the arms immediately.
func (c *Person) WithGesture(g Gesture) *Person { c.arms = gestures[g]; return c }

// React changes face and arms together. The face switches behind a
// blink; the arms swing.
func (c *Person) React(m Mood, g Gesture, dur time.Duration) animation.Animation {
	return tween(c, dur, func() func(float64) {
		from, to, old := c.arms, gestures[g], c.mood
		return func(p float64) {
			c.blink = math.Max(0, 1-math.Abs(p-.35)*8)
			c.mood = old
			if p >= .35 {
				c.mood = m
			}
			l := func(a, b float64) float64 { return lerp(a, b, p) }
			c.arms = armPose{l(from.fs, to.fs), l(from.fe, to.fe), l(from.bs, to.bs), l(from.be, to.be), l(from.phone, to.phone)}
		}
	})
}

// WalkTo moves the character while it steps.
func (c *Person) WalkTo(x, y float64, dur time.Duration) animation.Animation {
	return tween(c, dur, func() func(float64) {
		x0, y0 := c.x, c.y
		if x != x0 {
			c.flip = math.Copysign(1, x-x0)
		}
		steps := math.Max(1, math.Round(math.Hypot(x-x0, y-y0)/95))
		return func(p float64) {
			c.x, c.y = lerp(x0, x, p), lerp(y0, y, p)
			c.walk = p * steps
			c.walking = clamp01(math.Min(p, 1-p) * 10)
		}
	})
}

func (c *Person) paint(p *pen) {
	f := c.flip
	k := c.look
	swing := math.Sin(2*math.Pi*c.walk) * 24 * c.walking
	bob := math.Abs(math.Cos(2*math.Pi*c.walk)) * 3 * c.walking
	dark := func(col color.RGBA) color.RGBA { return mix(col, Background, .28) }

	limb := func(x, y, a1, a2, l1, l2, w float64, upper, lower color.RGBA) (float64, float64) {
		s1, c1 := math.Sincos(a1 * math.Pi / 180)
		mx, my := x+f*l1*s1, y-l1*c1
		s2, c2 := math.Sincos((a1 + a2) * math.Pi / 180)
		ex, ey := mx+f*l2*s2, my-l2*c2
		p.line(mx, my, ex, ey, lower, w*.86)
		p.line(x, y, mx, my, upper, w)
		return ex, ey
	}
	leg := func(x, a float64, col color.RGBA) {
		ex, ey := limb(x, -34+bob, a, -math.Abs(a)*.5, 38, 36, 19, col, col)
		p.rect(ex+5*f, ey-3, 25, 11, 5, ink{fill: dark(Border)})
	}

	// Back arm and leg sit behind the torso.
	bx, by := limb(-17*f, 32+bob, c.arms.bs-swing, c.arms.be, 34, 32, 15, dark(k.Shirt), dark(k.Skin))
	p.circle(bx, by, 7.5, ink{fill: dark(k.Skin)})
	leg(-9*f, -swing, dark(k.Pants))
	leg(9*f, swing, k.Pants)
	p.rect(0, 2+bob, 54, 84, 17, ink{fill: k.Shirt})
	p.rect(0, 44+bob, 15, 18, 4, ink{fill: dark(k.Skin)})
	c.head(p, 3*f, 78+bob, f)
	ex, ey := limb(17*f, 32+bob, c.arms.fs+swing, c.arms.fe, 34, 32, 15, mix(k.Shirt, Ink, .1), k.Skin)
	if c.arms.phone > 0 {
		s := c.arms.phone
		p.rect(ex+4*f, ey+13*s, 19*s, 33*s, 4, ink{fill: PanelDeep, stroke: Ink, w: 2})
		p.rect(ex+4*f, ey+13*s, 11*s, 21*s, 1, ink{fill: Blue})
	}
	p.circle(ex, ey, 7.5, ink{fill: k.Skin})
	p.caption(c.name, -134)
}

func (c *Person) head(p *pen, x, y, f float64) {
	k := c.look
	if k.Hair == HairLong {
		p.rect(x-3*f, y-10, 62, 66, 25, ink{fill: k.HairColor})
	}
	if k.Hair == HairBun {
		p.circle(x-10*f, y+37, 13, ink{fill: k.HairColor})
	}
	p.circle(x, y, 28, ink{fill: k.Skin})
	switch k.Hair {
	case HairCurly:
		for i := 0; i < 8; i++ {
			s, co := math.Sincos((15 + float64(i)*24) * math.Pi / 180)
			p.circle(x-2*f+25*co, y+4+23*s, 10, ink{fill: k.HairColor})
		}
	case HairShort, HairLong, HairBun:
		cap := geometry.NewPath().MoveTo(x-29*f, y-3).
			CurveTo(x-34*f, y+34, x+26*f, y+42, x+29*f, y+8).
			CurveTo(x+12*f, y+13, x-6*f, y+20, x-17*f, y+9).
			CurveTo(x-19*f, y+3, x-24*f, y, x-29*f, y-3).Close()
		p.path(cap, ink{fill: k.HairColor})
	}
	dark := color.RGBA{0x2B, 0x24, 0x22, 0xFF}
	eye := 4.0 * (1 - .85*c.blink)
	if c.mood == Shocked {
		eye *= 1.45
	}
	for i, ex := range []float64{x + 1*f, x + 17*f} {
		p.ellipse(ex, y-1, 3.2, eye, ink{fill: dark})
		if k.Glasses {
			p.circle(ex, y-1, 8, ink{stroke: dark, w: 2})
		}
		in := float64(1-2*i) * f // brow slope mirrors across the nose
		switch c.mood {
		case Angry:
			p.line(ex-5*in, y+11, ex+5*in, y+6, dark, 2.8)
		case Sad:
			p.line(ex-5*in, y+7, ex+5*in, y+11, dark, 2.4)
		case Shocked:
			p.line(ex-5, y+13, ex+5, y+13, dark, 2.4)
		}
	}
	m := x + 9*f
	switch c.mood {
	case Happy:
		p.path(arcPath(m, y-9, 9, 200, 340), ink{stroke: dark, w: 2.8})
	case Sad, Angry:
		p.path(arcPath(m, y-21, 8, 30, 150), ink{stroke: dark, w: 2.8})
	case Shocked:
		p.ellipse(m, y-15, 4.5, 6, ink{fill: dark})
	default:
		p.line(m-6, y-13, m+6, y-13, dark, 2.6)
	}
}

// Bot is a boxy robot for scripts, scrapers and abuse.
type Bot struct {
	Base[Bot]
	name  string
	angry float64
	phase float64
}

// NewBot constructs a robot.
func NewBot(seed int64, name string) *Bot {
	b := &Bot{name: name}
	b.init(b, seed, 110, 190, b.paint)
	return b
}

// AngryTo turns the eyes red (1) or calm (0).
func (b *Bot) AngryTo(v float64, dur time.Duration) animation.Animation {
	return valueTo(b, dur, &b.angry, clamp01(v))
}

// Hammer pumps the arms n times: rapid, mindless clicking.
func (b *Bot) Hammer(n float64, dur time.Duration) animation.Animation {
	return loop(b, dur, &b.phase, n)
}

func (b *Bot) paint(p *pen) {
	steel, line := color.RGBA{0x7D, 0x87, 0x96, 0xFF}, color.RGBA{0x4A, 0x51, 0x5C, 0xFF}
	k := ink{fill: steel, stroke: line, w: 3}
	eye := mix(Blue, Red, b.angry)
	p.line(0, 80, 0, 98, steel, 4)
	p.circle(0, 100, 6, ink{fill: eye})
	pump := math.Abs(math.Sin(math.Pi*b.phase)) * 26
	for _, s := range []float64{-1, 1} {
		y := 0.0
		if s > 0 {
			y = pump
		}
		p.poly(ink{stroke: steel, w: 9}, false, 34*s, 18, 52*s, -4+y*.5, 50*s+10, -26+y)
		p.circle(50*s+10, -28+y, 8, k)
		p.rect(16*s, -66, 13, 44, 3, k)
		p.rect(16*s+3, -91, 26, 10, 4, k)
	}
	p.rect(0, -8, 72, 74, 8, k)
	p.rect(0, 2, 42, 22, 4, ink{fill: PanelDeep, stroke: line, w: 2})
	for i := 0; i < 3; i++ {
		p.circle(-12+float64(i)*12, 2, 3.4, ink{fill: mix(line, eye, .4+.6*math.Abs(math.Sin(math.Pi*(b.phase+float64(i)/3))))})
	}
	p.rect(0, 57, 64, 48, 9, k)
	for _, x := range []float64{-14, 14} {
		p.circle(x, 60, 8, ink{fill: PanelDeep})
		p.circle(x, 60, 4.5, ink{fill: eye})
		if b.angry > 0 {
			d := math.Copysign(1, -x)
			p.line(x-9*d, 72, x+9*d, 72-7*b.angry, line, 4)
		}
	}
	p.rect(0, 42, 28, 6, 2, ink{fill: PanelDeep})
	p.caption(b.name, -116)
}

// Crowd is a cluster of outlined users whose size stands for load.
type Crowd struct {
	Base[Crowd]
	label string
	count float64
	upset float64
	dots  bool
	color color.RGBA
}

// NewCrowd constructs n people filling a w x h ellipse.
func NewCrowd(seed int64, label string, n int, w, h float64) *Crowd {
	c := &Crowd{label: label, count: float64(n), color: Muted}
	c.init(c, seed, w, h, c.paint)
	return c
}

// NewSwarm is a Crowd drawn as dots, for hundreds or thousands.
func NewSwarm(seed int64, label string, n int, w, h float64) *Crowd {
	c := NewCrowd(seed, label, n, w, h)
	c.dots, c.color = true, Blue
	return c
}

// WithColor sets the outline or dot color.
func (c *Crowd) WithColor(col color.RGBA) *Crowd { c.color = col; return c }

// SetLabel replaces the caption, e.g. "10,000 users".
func (c *Crowd) SetLabel(s string) { c.label = s }

// CountTo grows or shrinks the crowd from its center outwards.
func (c *Crowd) CountTo(n int, dur time.Duration) animation.Animation {
	return valueTo(c, dur, &c.count, float64(n))
}

// UpsetTo turns a share (0..1) of the crowd red.
func (c *Crowd) UpsetTo(share float64, dur time.Duration) animation.Animation {
	return valueTo(c, dur, &c.upset, clamp01(share))
}

func (c *Crowd) paint(p *pen) {
	// A sunflower spiral keeps spacing even at every count, so people
	// already on screen never move when more arrive.
	const golden = 2.39996323
	pitch := 31.0
	if c.dots {
		pitch = 11
	}
	maxR := pitch * .56 * math.Sqrt(c.count)
	// Stretch toward the requested shape without changing density.
	a := clampf(math.Sqrt(c.w/c.h), .6, 1.7)
	sx, sy := math.Min(a, c.w/2/math.Max(maxR, 1)), math.Min(1/a, c.h/2/math.Max(maxR, 1))
	size := math.Max(.45, math.Min(1, math.Sqrt(sx*sy)))
	for i := int(math.Ceil(c.count)) - 1; i >= 0; i-- {
		v := clamp01(c.count - float64(i))
		r := pitch * .56 * math.Sqrt(float64(i)+.5)
		s, k := math.Sincos(float64(i) * golden)
		x, y := r*k*sx, r*s*sy
		col := c.color
		if hash01(c.seed, i) < c.upset {
			col = Red
		}
		if c.dots {
			p.circle(x, y, 3.6*v*size, ink{fill: col})
			continue
		}
		z := v * size
		p.circle(x, y+7*z, 6.5*z, ink{fill: Background, stroke: col, w: 2.2})
		p.path(arcPath(x, y-12*z, 11*z, 0, 180), ink{fill: Background, stroke: col, w: 2.2})
	}
	p.caption(c.label, -c.h/2-26)
}
