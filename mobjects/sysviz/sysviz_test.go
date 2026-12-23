package sysviz

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/scene"
)

const sec = time.Second

func testScene() *scene.Scene {
	r := render.NewCanvasRenderer(render.Options{Supersample: 1})
	s := scene.NewScene(480, 270).WithRenderer(r)
	Setup(s)
	r.BeginFrame(480, 270, s.BgColor)
	return s
}

// every returns one of each component, for whole-package checks.
func every() map[string]Component {
	m := NewWorldMap(1, 400)
	return map[string]Component{
		"title": NewTitle(1, "a", "b"), "slot": NewSlot(1, 100, 80, "x"), "chip": NewChip(1, "503", Red).WithGlyph(GlyphKey).WithMono(),
		"store": NewStore(1, "cache", "Redis", 300, 160, Entry{Glyph: GlyphPizza, Text: "a → b", Chip: "TTL 5 s"}),
		"table": NewTable(1, "votes", 300, "a", "b").WithRow("1", "2"),
		"queue": NewQueue(1, "q", 9, 5),
		"board": NewWhiteboard(1, "Five", 500, 400).WithItem(GlyphBulb, "why?", "tag", "because").ShowAll(),
		"gate":  NewGate(1, "limiter"), "bucket": NewTokenBucket(1, "ben", 3, 10), "breaker": NewBreaker(1, "b"),
		"service": NewService(1, "s", GlyphPhoto).SetStatus(Dead), "slots": NewRequestSlots(1, "r", 2, 3),
		"person": NewPerson(1, "p", LookBuilder), "bot": NewBot(1, "b"),
		"crowd": NewCrowd(1, "c", 20, 200, 100), "swarm": NewSwarm(1, "s", 200, 200, 100),
		"map": m, "pin": m.Pin(1, "Tokyo", 35, 139, Blue).WithGlyph(GlyphGlobe),
		"server": NewServer(1, "s").SetStatus(Overloaded).SetCPU(1), "db": NewDatabase(1, "d").WithCrown().WithReplicas(2),
		"lb": NewLoadBalancer(1, "lb"), "phone": NewPhone(1, "p", "App", AppRow{Glyph: GlyphTaco, ShowCount: true, Button: "Vote"}),
		"dial": NewLatencyDial(1, "l", 200), "rate": NewRateDial(1, "r", 10, 100).WithLimit(50),
	}
}

func TestEveryComponentRendersMovesAndScales(t *testing.T) {
	for name, c := range every() {
		s := testScene()
		c.SetPosition(30, -20)
		c.SetVisualScale(.5)
		s.Add(c)
		s.RenderFrame() // must not panic
		b := c.Bounds()
		if b.Width() <= 0 || b.Height() <= 0 || math.IsNaN(b.Width()) {
			t.Errorf("%s: bad bounds %v", name, b)
		}
		if ctr := b.Center(); name != "title" && name != "pin" && math.Hypot(ctr.X-30, ctr.Y+20) > .01 {
			t.Errorf("%s: center %v after SetPosition", name, ctr)
		}
	}
}

func TestGlyphsAllDraw(t *testing.T) {
	s := testScene()
	for g := GlyphNone; g < glyphEnd; g++ {
		s.Add(NewIcon(1, g, 40).WithLabel("x"))
	}
	s.RenderFrame()
}

// run applies a at several times, as a scene would.
func run(a animation.Animation) {
	for _, p := range []float64{0, .3, .7, 1} {
		a.Apply(p)
	}
}

func TestAnimationsEndOnTarget(t *testing.T) {
	srv := NewServer(1, "s")
	run(animation.Sequence(srv.CPUTo(.9, sec), srv.CPUTo(.2, sec)))
	if srv.cpu != .2 {
		t.Errorf("chained CPUTo ended at %v", srv.cpu)
	}
	b := NewTokenBucket(1, "x", 10, 10)
	run(b.TokensTo(99, sec))
	run(b.TokensTo(-5, sec))
	if b.tokens != 0 {
		t.Errorf("tokens = %v, want clamped 0", b.tokens)
	}
	c := NewPerson(1, "p", LookUser)
	run(c.WalkTo(-200, 10, sec))
	if x, y := c.Position(); x != -200 || y != 10 || c.flip != -1 || c.walking != 0 {
		t.Errorf("walk ended at %v,%v flip %v walking %v", x, y, c.flip, c.walking)
	}
	run(c.React(Shocked, Cheering, sec))
	if c.mood != Shocked || c.arms != gestures[Cheering] {
		t.Error("React did not reach its target")
	}
}

func TestTableGrowsDownwards(t *testing.T) {
	tb := NewTable(1, "votes", 300, "a").MoveTo(0, 100)
	top := tb.Bounds().Max.Y
	run(tb.Insert(false, sec, "1"))
	run(tb.Insert(true, sec, "2"))
	if got := tb.Bounds().Max.Y; math.Abs(got-top) > 1e-6 {
		t.Errorf("top moved from %v to %v", top, got)
	}
	run(tb.Update(1, sec, "3"))
	run(tb.Remove(0, sec))
	if len(tb.rows) != 1 || tb.rows[0].cells[0] != "3" || tb.rows[0].bad {
		t.Errorf("rows after update and remove: %+v", tb.rows)
	}
}

func TestStorePutReplacesByKey(t *testing.T) {
	s := NewStore(1, "cache", "", 300, 200, Entry{Text: "pizza: 1"})
	run(s.Put("pizza", Entry{Text: "pizza: 2"}, sec))
	run(s.Put("sushi", Entry{Text: "sushi: 1"}, sec))
	if len(s.entries) != 2 || s.Entry(0).Text != "pizza: 2" {
		t.Fatalf("entries: %d, first %q", len(s.entries), s.Entry(0).Text)
	}
	run(s.Evict(0, sec))
	if len(s.entries) != 1 || s.Entry(0).Text != "sushi: 1" {
		t.Error("Evict removed the wrong row")
	}
}

func TestWorldMapNeverDrawsAcrossTheDateLine(t *testing.T) {
	n := 0
	for _, ring := range landRings() {
		for _, q := range wrapRing(ring) {
			n++
			for i, p := range q {
				if p.X < -180.001 || p.X > 180.001 || p.Y > mapTop+.001 || p.Y < mapBottom-.001 {
					t.Fatalf("point %v is off the map", p)
				}
				if d := math.Abs(p.X - q[(i+1)%len(q)].X); d > 60 {
					t.Fatalf("segment jumps %v degrees of longitude", d)
				}
			}
		}
	}
	if n < 100 {
		t.Fatalf("only %d land parts", n)
	}
}

func TestPinsFollowTheMap(t *testing.T) {
	m := NewWorldMap(1, 720)
	p := m.Pin(2, "x", 11, 90, Blue)
	m.MoveTo(100, 50).WithScale(2)
	if x, y := p.Position(); x != 100+360 || y != 50 {
		t.Errorf("pin at %v,%v", x, y)
	}
}

func TestLinkFollowsMovingEnds(t *testing.T) {
	a, b := NewServer(1, "a").MoveTo(-200, 0), NewServer(2, "b").MoveTo(200, 0)
	l := NewLink(3, a, b)
	end := func() float64 { return geometry.PointAlongPath(l.Path(), geometry.PathLength(l.Path())).X }
	x := end()
	b.MoveTo(300, 0)
	if got := end(); math.Abs(got-x-100) > 1 {
		t.Errorf("link end moved %v, want 100", got-x)
	}
}

func has(s *scene.Scene, m mobject.Mobject) bool {
	for _, x := range s.Mobjects {
		if x == m {
			return true
		}
	}
	return false
}

func TestBoardLifecycle(t *testing.T) {
	s := testScene()
	b := NewBoard(s)
	slot := b.Reserve("db", 200, 100, 60, 60)
	db := NewDatabase(1, "db")
	run(b.Place("db", db, sec))
	if x, y := db.Position(); x != 200 || y != 100 {
		t.Errorf("placed at %v,%v", x, y)
	}
	if r := db.Bounds(); r.Width() > 60.01 || r.Height() > 60.01 {
		t.Errorf("does not fit its slot: %v", r)
	}
	if has(s, slot) {
		t.Error("slot still on the scene")
	}
	run(b.Place("web", NewServer(2, "web"), sec))
	run(b.Connect("web-db", "web", "db", sec))
	if b.Link("web-db").reveal != 1 {
		t.Error("link not fully drawn")
	}
	run(b.Spotlight(sec, "web"))
	if opacityOf(db) >= .5 || opacityOf(b.Get("web")) != 1 {
		t.Error("spotlight did not dim the rest")
	}
	run(b.Spotlight(sec))
	if opacityOf(db) != 1 {
		t.Error("spotlight did not reset")
	}
	run(b.Remove("web-db", sec))
	defer func() {
		if r := recover(); r == nil || !strings.Contains(r.(string), "web-db") {
			t.Errorf("Get of a removed item: %v", r)
		}
	}()
	b.Get("web-db")
}
