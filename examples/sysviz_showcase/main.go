// Command sysviz_showcase renders the sysviz kit: a set of still frames
// covering the usual system design chapters, and a short animated story
// built on one persistent Board.
//
//	go run ./examples/sysviz_showcase -out /tmp/sysviz          # stills
//	go run ./examples/sysviz_showcase -out /tmp/sysviz -video   # + story.mp4
package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/scene"
	"github.com/ankitsinghchadda/goanim/mobjects/code"
	sv "github.com/ankitsinghchadda/goanim/mobjects/sysviz"
)

const W, H = 1920, 1080

func newScene() (*scene.Scene, *render.CanvasRenderer) {
	r := render.NewCanvasRenderer(render.Options{Supersample: 1})
	s := scene.NewScene(W, H).WithRenderer(r)
	s.FPS = 30
	sv.Setup(s)
	return s, r
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	out := flag.String("out", "out_sysviz", "output directory")
	video := flag.Bool("video", false, "also render the animated story")
	flag.Parse()
	must(os.MkdirAll(*out, 0o755))
	for _, f := range []struct {
		name  string
		build func(s *scene.Scene)
	}{
		{"01_cast", cast}, {"02_stateless", stateless}, {"03_sharding", sharding},
		{"04_cdn", cdn}, {"05_queue", queue}, {"06_ratelimit", rateLimit},
		{"07_breaker", breaker}, {"08_whiteboard", whiteboard}, {"09_glyphs", glyphs},
	} {
		s, r := newScene()
		f.build(s)
		r.BeginFrame(W, H, s.BgColor)
		s.RenderFrame()
		w, err := os.Create(filepath.Join(*out, f.name+".png"))
		must(err)
		must(r.EncodePNG(w))
		must(w.Close())
	}
	if *video {
		must(story(filepath.Join(*out, "story.mp4")))
	}
}

func panel(seed int64, title, src string, x, top float64) *code.CodeBlock {
	c := code.NewCodeBlock(seed, code.LangPseudo, src).WithTheme(code.ThemeCharcoal).
		WithTitle(title).WithFontSize(48).WithWidth(560).WithPadding(16)
	c.MoveTo(x, top-c.Bounds().Height()/2)
	return c
}

const serverSrc = `on GET /snacks: ...

on POST /votes (ticket):
  user = sessions[ticket]
  save the vote in database
  reply 200 OK

on GET /results: ...

on GET /health:
  reply 200 OK`

func phoneApp(seed int64, label string) *sv.Phone {
	return sv.NewPhone(seed, label, "Snack Poll",
		sv.AppRow{Glyph: sv.GlyphPizza, Count: 2, ShowCount: true, Button: "Vote"},
		sv.AppRow{Glyph: sv.GlyphSushi, Count: 0, ShowCount: true, Button: "Vote"},
		sv.AppRow{Glyph: sv.GlyphTaco, Count: 1, ShowCount: true, Button: "Vote"},
	).WithAppIcon(sv.GlyphStar)
}

func cast(s *scene.Scene) {
	s.Add(sv.NewTitleAt(1, "The cast", "characters, crowds, props"),
		sv.NewPerson(2, "builder", sv.LookBuilder).MoveTo(-780, 100).WithMood(sv.Happy).WithGesture(sv.Pointing),
		sv.NewPerson(3, "user", sv.LookUser).MoveTo(-560, 100).WithMood(sv.Angry).WithGesture(sv.HoldingPhone),
		sv.NewPerson(4, "creator", sv.LookCreator).MoveTo(-340, 100).WithMood(sv.Shocked).WithGesture(sv.Cheering),
		sv.NewPerson(5, "shrug", sv.Look{Skin: sv.LookUser.Skin, HairColor: sv.LookUser.HairColor, Shirt: sv.Orange, Pants: sv.LookUser.Pants, Hair: sv.HairBun}).MoveTo(-120, 100).WithMood(sv.Sad).WithGesture(sv.Shrugging).FacingLeft(),
		sv.NewBot(6, "bot").MoveTo(110, 90),
		sv.NewCrowd(7, "60 users", 60, 280, 300).MoveTo(380, 110),
		sv.NewSwarm(8, "900 users", 900, 360, 300).MoveTo(740, 110),
		sv.NewServer(9, "healthy").MoveTo(-800, -270).SetCPU(.25),
		sv.NewServer(10, "overloaded").MoveTo(-530, -270).SetStatus(sv.Overloaded).SetCPU(1),
		sv.NewServer(11, "dead").MoveTo(-260, -270).SetStatus(sv.Dead),
		sv.NewDatabase(12, "primary").MoveTo(0, -270).WithCrown().WithReplicas(2).SetLoad(.4),
		sv.NewDatabase(13, "failed").MoveTo(270, -270).SetStatus(sv.Dead),
		sv.NewLatencyDial(14, "latency", 200).MoveTo(480, -260),
		sv.NewLatencyDial(15, "latency", 8000).MoveTo(650, -260),
		sv.NewRateDial(16, "throughput", 1500, 3000).WithLimit(2000).MoveTo(830, -260),
	)
}

// cluster adds three servers behind a load balancer and returns them.
func cluster(s *scene.Scene, lb mobject.Mobject, x float64) []*sv.Server {
	var out []*sv.Server
	for i, y := range []float64{255, 45, -165} {
		v := sv.NewServer(int64(100+i), []string{"server 1", "server 2", "server 3"}[i]).MoveTo(x, y)
		s.Add(v, sv.NewLink(int64(110+i), lb, v).WithColor(sv.Amber).WithTraffic(1, sv.Teal))
		out = append(out, v)
	}
	return out
}

func stateless(s *scene.Scene) {
	c := panel(2, "server · pseudocode", serverSrc, -630, 390)
	c.SetHighlights(code.Line(4), code.Line(11))
	phone := phoneApp(3, "Maya's phone").MoveTo(-190, 60)
	lb := sv.NewLoadBalancer(4, "load balancer").MoveTo(50, 45)
	s.Add(sv.NewTitleAt(1, "Stateless servers", "sessions in a shared store"), c, phone, lb,
		sv.NewLink(5, phone, lb).WithColor(sv.Amber).WithTraffic(2, sv.Blue))
	db := sv.NewDatabase(6, "database").MoveTo(700, 45)
	store := sv.NewStore(7, "sessions", "", 440, 116, sv.Entry{Text: "ticket → maya"}).WithAccent(sv.Ink).MoveTo(300, -390)
	for i, v := range cluster(s, lb, 330) {
		s.Add(sv.NewLink(int64(20+i), v, db).WithTraffic(2, sv.Teal),
			sv.NewLink(int64(30+i), v, store).WithShape(sv.Elbow).WithSides(mobject.SideRight, mobject.SideTop).
				WithColor(sv.Border).WithDashes().WithOffsets(-40, 130+float64(i)*22))
	}
	s.Add(db, store,
		sv.NewLatencyDial(8, "latency", 200).MoveTo(-270, -340),
		sv.NewRateDial(9, "throughput", 1500, 3000).WithLimit(2200).MoveTo(-90, -340),
		sv.NewSlot(10, 330, 190, "cache?").MoveTo(720, -350))
}

func sharding(s *scene.Scene) {
	c := panel(2, "server · pseudocode", `on POST /votes (ticket):
  user = sessions[ticket]
  shard = shards[group % 4]
  save the vote in shard
  delete the cached count
  reply 200 OK

on GET /results:
  count = cache.get(group)
  if count is missing:
    count = replica.count(group)
    cache.set(group, count, 5 s)
  reply count`, -630, 390)
	c.SetHighlights(code.Lines(3, 4))
	router := sv.NewStore(3, "shard router", "", 380, 146, sv.Entry{Text: "shard = group % 4"}, sv.Entry{Text: "42 % 4 = 2", Color: sv.Amber}).
		WithAccent(sv.Ink).MoveTo(307, 270)
	s.Add(sv.NewTitleAt(1, "Sharding", "shard = group % 4"), c, router)
	for i := 0; i < 4; i++ {
		col := sv.ShardColors[i]
		db := sv.NewDatabase(int64(10+i), "shard "+string(rune('0'+i))).WithAccent(col).WithReplicas(1).WithCrown().
			SetLoad([]float64{.4, .35, .5, .3}[i]).MoveTo(-60+float64(i)*245, -190)
		s.Add(db, sv.NewLink(int64(20+i), router, db).WithSides(mobject.SideBottom, mobject.SideTop).
			WithOffsets(-60+float64(i)*40, 0).WithColor(sv.Amber).WithTraffic(2, sv.Amber))
	}
	s.Add(sv.NewLatencyDial(30, "per vote", 216).MoveTo(-760, -350), sv.NewChip(31, "shard key", sv.Amber).MoveTo(307, 385))
}

func cdn(s *scene.Scene) {
	a := panel(2, "phone · pseudocode", "on open (page):\n  for each preview link:\n    load image from link", -630, 390)
	a.SetHighlights(code.Lines(2, 3))
	b := panel(3, "edge · pseudocode", "on GET (url):\n  if url in copies:  # hit\n    reply copy\n  copy = origin.get(url)\n  keep copy\n  reply copy", -630, 130)
	b.SetHighlights(code.Lines(2, 3))
	m := sv.NewWorldMap(4, 1220).MoveTo(300, 150)
	ny := m.Pin(5, "New York", 40.7, -74, sv.Amber).WithLabelLeft()
	tokyo := m.Pin(6, "", 35.7, 139.7, sv.Blue).WithGlyph(sv.GlyphGlobe)
	eu := m.Pin(7, "", 50.1, 8.7, sv.Blue).WithGlyph(sv.GlyphGlobe)
	sp := m.Pin(8, "", -23.5, -46.6, sv.Blue).WithGlyph(sv.GlyphGlobe)
	origin := sv.NewService(9, "object storage (origin)", sv.GlyphPhoto, sv.GlyphPhoto, sv.GlyphPhoto).MoveTo(-40, -350)
	phone := sv.NewPhone(10, "a phone in Tokyo", "Snack Poll", sv.AppRow{Glyph: sv.GlyphPhoto, Name: "pizza"}, sv.AppRow{Glyph: sv.GlyphPhoto, Name: "sushi"}).
		WithAppIcon(sv.GlyphStar).WithScale(.8).MoveTo(830, -330)
	s.Add(sv.NewTitleAt(1, "CDN", "copies next to the users"), a, b, m, ny, tokyo, eu, sp, origin, phone,
		sv.NewLink(11, ny, tokyo).WithSides(mobject.SideTop, mobject.SideTop).WithBend(150).WithColor(sv.Amber).WithDashes(),
		sv.NewLink(12, ny, origin).WithSides(mobject.SideBottom, mobject.SideTop).WithColor(sv.Amber),
		sv.NewLink(13, tokyo, phone).WithSides(mobject.SideBottom, mobject.SideTop).WithColor(sv.Green).WithTraffic(3, sv.Green),
		sv.NewLatencyDial(14, "page load", 900).MoveTo(560, -330),
		sv.NewStore(15, "Tokyo edge", "its copies", 330, 116, sv.Entry{Glyph: sv.GlyphPhoto, Text: "pizza", Chip: "kept"}).WithAccent(sv.Blue).MoveTo(270, -350))
}

func queue(s *scene.Scene) {
	a := panel(2, "server · pseudocode", "on POST /close (group):\n  for each member:\n    send notification\n  enqueue \"voting ended\" (group)\n  reply \"done\"", -630, 390)
	a.SetStrikes(code.Lines(2, 3))
	a.SetHighlights(code.Lines(4, 5))
	b := panel(3, "worker · pseudocode", "on \"voting ended\" (group):\n  for each member:  # 200,000\n    send notification", -630, 60)
	b.SetHighlights(code.Line(1))
	phone := phoneApp(4, "creator's phone").MoveTo(-190, 60).WithAccent(sv.Green)
	phone.ToastIn("Done", sv.Green, 1).Apply(1)
	srv := sv.NewServer(5, "server").WithAccent(sv.Amber).MoveTo(80, 60)
	q := sv.NewQueue(6, "message queue", 3, 5).MoveTo(400, 60)
	s.Add(sv.NewTitleAt(1, "Message queue", "a to-do list machines share"), a, b, phone, srv, q,
		sv.NewLink(7, phone, srv).WithColor(sv.Amber).WithTraffic(2, sv.Blue),
		sv.NewLink(8, srv, q).WithTraffic(1, sv.Amber).WithArrowhead())
	for i := 0; i < 3; i++ {
		w := sv.NewServer(int64(10+i), "").WithScale(.7).MoveTo(720, 210-float64(i)*150)
		s.Add(w, sv.NewLink(int64(20+i), q, w).WithTraffic(1, sv.Amber))
	}
	swarm := sv.NewSwarm(30, "200,000 members", 500, 1000, 110).MoveTo(330, 370)
	dlq := sv.NewQueue(31, "dead letter queue", 1, 3).WithAccent(sv.Red).MoveTo(400, -180)
	d := sv.NewLatencyDial(32, "creator waits", 200).MoveTo(-190, -330)
	d.SetValue(100000)
	d.Remember(1).Apply(1)
	d.SetValue(200)
	s.Add(swarm, dlq, d, sv.NewLink(33, q, dlq).WithSides(mobject.SideRight, mobject.SideRight).WithColor(sv.Red).WithDashes(),
		sv.NewChip(34, "producer", sv.Amber).MoveTo(80, 180), sv.NewChip(35, "workers", sv.Teal).MoveTo(720, -190))
}

func rateLimit(s *scene.Scene) {
	c := panel(2, "server · pseudocode", `on POST /votes (ticket, key):
  if bucket[ticket] is empty:
    reply 429
  user = sessions[ticket]
  if key in keys:
    reply keys[key]
  save vote (insert or update)
  keys[key] = "vote counted"
  reply "vote counted"`, -630, 390)
	c.SetHighlights(code.Lines(2, 3))
	c.SetStrikes(code.Lines(5, 9))
	bot := sv.NewBot(3, "bot").MoveTo(-250, 230)
	bot.AngryTo(1, 1).Apply(1)
	user := sv.NewPerson(4, "Maya", sv.LookUser).WithGesture(sv.HoldingPhone).WithMood(sv.Happy).MoveTo(-250, -90)
	gate := sv.NewGate(5, "rate limiter").MoveTo(20, 60)
	lb := sv.NewLoadBalancer(6, "load balancer").MoveTo(220, 45)
	s.Add(sv.NewTitleAt(1, "Token bucket", "10 tokens, +1 per second"), c, bot, user, gate, lb,
		sv.NewLink(7, bot, gate).WithSides(mobject.SideRight, mobject.SideLeft).WithColor(sv.Red).WithTraffic(12, sv.Red).WithJitter(26),
		sv.NewLink(8, user, gate).WithSides(mobject.SideRight, mobject.SideLeft).WithColor(sv.Green).WithTraffic(1, sv.Green),
		sv.NewLink(9, gate, lb).WithColor(sv.Amber).WithTraffic(1, sv.Green))
	cluster(s, lb, 470)
	s.Add(sv.NewTokenBucket(10, "maya", 10, 10).MoveTo(700, 150), sv.NewTokenBucket(11, "bot", 0, 10).MoveTo(860, 150),
		sv.NewChip(12, "429 too many requests  × 9,990", sv.Red).MoveTo(-630, -120),
		sv.NewTable(13, "votes", 330, "user", "group", "pick").WithRow("maya", "42", "pizza").WithRow("ravi", "42", "taco").MoveTo(735, -110),
		sv.NewStore(14, "keys", "shared store", 420, 116, sv.Entry{Glyph: sv.GlyphKey, Text: "k7f2 → vote counted"}).WithAccent(sv.Ink).MoveTo(250, -360),
		sv.NewStore(15, "cache", "Redis", 420, 160, sv.Entry{Glyph: sv.GlyphPizza, Text: "pizza: 248", Chip: "TTL 5 s"}, sv.Entry{Glyph: sv.GlyphSushi, Text: "sushi: 31", Chip: "TTL 5 s"}).WithIcon(sv.GlyphBolt).MoveTo(710, -370),
		sv.NewLatencyDial(16, "latency", 200).MoveTo(-250, -370))
}

func breaker(s *scene.Scene) {
	c := panel(2, "server · pseudocode", `on GET /page:
  if breaker is open:
    skip, show gray boxes
  call menu service
    give up after 1 s
    wait 1, 2, 4 s  # + jitter

on POST /votes:
  save the vote`, -630, 390)
	c.SetHighlights(code.Lines(2, 3), code.Lines(8, 9))
	br := sv.NewBreaker(3, "breaker").MoveTo(400, 55)
	br.OpenTo(1, 1).Apply(1)
	svc := sv.NewService(4, "menu service", sv.GlyphCutlery, sv.GlyphPhoto, sv.GlyphStar).SetStatus(sv.Dead).MoveTo(740, 45)
	s.Add(sv.NewTitleAt(1, "Circuit breaker", "stop calling a broken part"), c, br, svc,
		sv.NewLink(5, br, svc).WithShape(sv.Straight).WithColor(sv.Border))
	for i := 0; i < 3; i++ {
		y := 270 - float64(i)*225
		ph := phoneApp(int64(10+i), "").WithScale(.5).MoveTo(-270, y)
		for r := 0; r < 3; r++ {
			ph.GrayTo(r, 1, 1).Apply(1)
		}
		srv := sv.NewServer(int64(20+i), "").MoveTo(-110, y)
		sl := sv.NewRequestSlots(int64(30+i), "", 0, 3).MoveTo(120, y)
		s.Add(ph, srv, sl, sv.NewLink(int64(40+i), ph, srv).WithColor(sv.Blue), sv.NewLink(int64(50+i), sl, br).WithColor(sv.Blue).WithTraffic(1, sv.Red))
	}
	states := sv.NewStore(60, "breaker", "5 failures in a row", 400, 196, sv.Entry{Text: "closed", Color: sv.Green}, sv.Entry{Text: "open", Chip: "22 s", Color: sv.Red}, sv.Entry{Text: "half-open", Color: sv.Amber}).WithAccent(sv.Muted).MoveTo(500, -210)
	states.ActivateRow(1, 1).Apply(1)
	s.Add(states, sv.NewLatencyDial(61, "user waits", 200).MoveTo(-270, -400))
}

func whiteboard(s *scene.Scene) {
	s.Add(sv.NewWhiteboard(1, "Five questions", 1640, 860).
		WithItem(sv.GlyphPhone, "What are we building?", "requirements", "one vote per person, counted once").
		WithItem(sv.GlyphUsers, "How big?", "estimate", "1,000,000 users at noon").
		WithItem(sv.GlyphServer, "Where will it break first?", "bottleneck", "one server, then the database").
		WithItem(sv.GlyphScales, "What are we trading?", "trade-off", "a few seconds of freshness").
		WithItem(sv.GlyphChart, "How will we know?", "monitoring", "p99 of a vote").ShowAll())
}

func glyphs(s *scene.Scene) {
	s.Add(sv.NewTitleAt(1, "Glyphs", "vector pictograms"))
	names := []string{"pizza", "sushi", "taco", "ramen", "key", "envelope", "ticket", "lock", "bolt", "globe", "check", "cross", "clock", "crown", "link", "photo", "cutlery", "bulb", "star", "camera", "bell", "users", "scales", "chart", "server", "phone"}
	for i, n := range names {
		s.Add(sv.NewIcon(int64(10+i), sv.Glyph(i+1), 110).WithLabel(n).MoveTo(-790+float64(i%9)*197, 270-float64(i/9)*250))
	}
}
