package main

import (
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/mobjects/code"
	sv "github.com/ankitsinghchadda/goanim/mobjects/sysviz"
)

const ms = time.Millisecond

// story is one full loop of the teaching pattern on a single Board: a
// healthy baseline, the thing that breaks, and the component that
// arrives to fix it.
func story(path string) error {
	s, _ := newScene()
	enc, err := render.NewVideoEncoder(path, render.VideoOptions{Width: W, Height: H, FPS: s.FPS, CRF: 18, Preset: "fast"})
	if err != nil {
		return err
	}
	var perr error
	play := func(a ...animation.Animation) {
		if perr == nil {
			_, perr = s.Play(enc, animation.Parallel(a...))
		}
	}

	b := sv.NewBoard(s)
	title := sv.NewTitleAt(1, "One server", "the healthy baseline")
	src := panel(2, "server · pseudocode", "on POST /votes:\n  save the vote in database\n  reply 200 OK\n\non GET /results:\n  count votes in database\n  reply the counts", -630, 390)
	lat := sv.NewLatencyDial(3, "latency", 200).MoveTo(-270, -340)
	rate := sv.NewRateDial(4, "throughput", 500, 3000).WithLimit(800).MoveTo(-90, -340)
	s.Add(title, src, lat, rate)
	b.Reserve("lb", 30, 45, 120, 120)
	b.Reserve("server 1", 330, 265, 130, 160)
	b.Reserve("server 3", 330, -175, 130, 160)

	phone := phoneApp(5, "Maya's phone").MoveTo(-190, 60)
	web := sv.NewServer(6, "server").MoveTo(330, 45)
	db := sv.NewDatabase(7, "database").MoveTo(720, 45)
	for _, x := range []struct {
		n string
		m sv.Component
	}{{"phone", phone}, {"web", web}, {"db", db}} {
		play(b.Place(x.n, x.m, 450*ms))
	}
	in := sv.NewLink(8, phone, web).WithColor(sv.Amber).WithTraffic(3, sv.Blue)
	play(b.AddLink("in", in, 400*ms), b.Connect("web-db", "web", "db", 400*ms))
	b.Link("web-db").WithTraffic(2, sv.Teal)
	votes := sv.NewTable(9, "votes", 440, "user", "group", "pick").WithRow("ravi", "42", "taco").MoveTo(690, 330)
	b.Add("votes", votes)
	play(phone.Press(0, 500*ms), src.HighlightAnim(400*ms, code.Lines(1, 3)))
	play(in.Flow(1, 1500*ms), b.Link("web-db").Flow(1, 1500*ms), web.Activity(1, 1500*ms),
		animation.Sequence(animation.Wait(800*ms), votes.Insert(false, 700*ms, "maya", "42", "pizza")))
	play(phone.CountTo(0, 3, 300*ms), phone.ToastIn("vote counted", sv.Green, 300*ms), in.Flow(-1, 800*ms))

	// Break it.
	crowd := sv.NewCrowd(10, "10,000 users", 0, 260, 330).MoveTo(-190, 60)
	b.Add("crowd", crowd)
	s.Remove(title)
	title = sv.NewTitleAt(11, "Noon rush", "one server, thousands of requests")
	s.Add(title)
	play(b.Remove("phone", 400*ms), src.HighlightAnim(400*ms), b.Remove("votes", 400*ms))
	in.WithJitter(30).SetTraffic(26)
	play(crowd.CountTo(70, 1500*ms), in.Flow(1, 2500*ms), b.Link("web-db").Flow(1, 2500*ms), lat.Remember(400*ms),
		web.StatusTo(sv.Overloaded, 1800*ms), web.CPUTo(1, 1800*ms), web.Activity(2, 2500*ms),
		animation.CountTo(lat, 8000, 2200*ms), animation.CountTo(rate, 800, 1200*ms), crowd.UpsetTo(.35, 2500*ms))
	err503 := sv.NewChip(12, "503 Service Unavailable", sv.Red).MoveTo(330, 395)
	play(animation.PopIn(err503, 300*ms), in.Flow(.5, 1200*ms), web.Activity(1, 1200*ms))

	// Fix it.
	s.Remove(title)
	s.Add(sv.NewTitleAt(13, "Load balancer", "share the work"))
	lb := sv.NewLoadBalancer(14, "load balancer")
	s1, s3 := sv.NewServer(15, ""), sv.NewServer(16, "")
	play(animation.FadeOut(err503, 300*ms), b.Remove("in", 300*ms), b.Place("lb", lb, 500*ms),
		b.Place("server 1", s1, 500*ms), b.Place("server 3", s3, 500*ms))
	in = sv.NewLink(17, crowd, lb).WithColor(sv.Amber).WithTraffic(8, sv.Blue).WithJitter(16)
	draws := []animation.Animation{b.AddLink("in2", in, 400*ms)}
	var flows []animation.Animation
	for i, n := range []string{"server 1", "web", "server 3"} {
		l := sv.NewLink(int64(20+i), lb, b.Get(n)).WithColor(sv.Amber).WithTraffic(2, sv.Blue)
		draws = append(draws, b.AddLink("lb-"+n, l, 400*ms))
		flows = append(flows, l.Flow(2, 2600*ms))
		if n != "web" {
			d := sv.NewLink(int64(30+i), b.Get(n), db).WithTraffic(2, sv.Teal).WithSides(mobject.SideRight, mobject.SideLeft)
			draws = append(draws, b.AddLink(n+"-db", d, 400*ms))
			flows = append(flows, d.Flow(1, 2600*ms))
		}
	}
	play(draws...)
	play(append(flows, in.Flow(1, 2600*ms), b.Link("web-db").Flow(1, 2600*ms), lb.Spin(1, 2600*ms),
		web.StatusTo(sv.Healthy, 900*ms), web.CPUTo(.4, 1500*ms), crowd.UpsetTo(0, 1200*ms),
		animation.CountTo(lat, 200, 1500*ms), animation.CountTo(rate, 700, 1500*ms))...)
	play(web.BadgeIn(true, 300*ms), s1.BadgeIn(true, 300*ms), s3.BadgeIn(true, 300*ms))
	play(b.Spotlight(500*ms, "lb", "lb-server 1", "lb-web", "lb-server 3"))
	play(animation.Wait(700 * ms))
	play(b.Spotlight(400 * ms))
	play(animation.Wait(500 * ms))
	if cerr := enc.Close(); perr == nil {
		perr = cerr
	}
	return perr
}
