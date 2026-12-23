// Package sysviz is a detailed, flat-dark visual kit for long-form
// system design explainers: server racks with live status, databases,
// phones running a mock app, telemetry dials, request links with
// traffic, characters, a world map, and a Board that keeps one diagram
// on screen while components arrive.
//
// Every mobject here shares the same contract through Base: MoveTo,
// WithScale and WithZ are chainable, the whole drawing (inner details
// and text included) scales about its center, and it works with every
// core animation (FadeIn, PopIn, MoveTo, CountTo, camera Focus...).
//
// Start a scene with Setup, which installs the background, default
// style and fonts:
//
//	r := render.NewCanvasRenderer(render.Options{})
//	s := scene.NewScene(1920, 1080).WithRenderer(r)
//	sysviz.Setup(s)
//
//	web := sysviz.NewServer(1, "server").MoveTo(200, 0)
//	db := sysviz.NewDatabase(2, "database").MoveTo(600, 0)
//	link := sysviz.NewLink(3, web, db).WithTraffic(3, sysviz.Blue)
//	s.Add(link, web, db)
//	s.Play(sink, animation.Parallel(
//		link.Flow(4, 2*time.Second),
//		web.StatusTo(sysviz.Overloaded, 600*time.Millisecond),
//	))
//
// The coastline in WorldMap comes from Natural Earth (public domain).
package sysviz
