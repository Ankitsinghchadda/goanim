package layout_test

import (
	"image/color"
	"testing"

	"github.com/ankitsinghchadda/goanim/core/layout"
	"github.com/ankitsinghchadda/goanim/core/mobject"
	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/scene"
	"github.com/ankitsinghchadda/goanim/core/style"
)

func TestStageLayoutRegionsAndPlaceInRegion(t *testing.T) {
	st := layout.NewStageLayout(1920, 1080)
	hdr := st.Header(0.12)
	ftr := st.Footer(0.10)
	main := st.Main(0.12, 0.10)
	if hdr.Overlaps(main) || ftr.Overlaps(main) {
		t.Fatalf("expected non-overlapping header/main/footer")
	}

	hero, side := st.HeroWithSidebar(main, 0.64, 36)
	if hero.Overlaps(side) {
		t.Fatalf("expected non-overlapping hero/sidebar")
	}
	if hero.Width() <= side.Width() {
		t.Fatalf("expected hero wider than sidebar: hero=%.1f side=%.1f", hero.Width(), side.Width())
	}

	grid := st.GridRegions(main, 2, 3, 20, 20)
	if len(grid) != 2 || len(grid[0]) != 3 {
		t.Fatalf("unexpected grid shape")
	}

	// PlaceInRegion should scale a small Rectangle up cleanly under RegionFitFill.
	box := mobject.NewRectangle(1, 200, 100)
	sc := st.PlaceInRegion(box, side, layout.RegionFitFill)
	if sc <= 1.0 {
		t.Fatalf("expected RegionFitFill to scale small box up, got %v", sc)
	}
	cx, cy := box.Position()
	rc := side.Center()
	if cx != rc.X || cy != rc.Y {
		t.Fatalf("expected box centered in region (%v,%v), got (%v,%v)", rc.X, rc.Y, cx, cy)
	}

	// Verify Shorts (9:16) uses wider vertical safe margins.
	shorts := layout.NewStageLayout(1080, 1920)
	if shorts.SafeArea().Height() >= 1920*0.85 {
		t.Fatalf("expected taller vertical safe margins for 9:16 Shorts")
	}
}

func TestLintSceneCatchesDefectsAndPassesCleanScene(t *testing.T) {
	inter, err := render.Inter()
	if err != nil {
		t.Fatal(err)
	}
	sc := scene.NewScene(1920, 1080).WithFont(style.FontSans, inter).WithFont(style.FontHandDrawn, inter)

	tiny := mobject.NewText(1, "unreadable label").MoveTo(0, 0).WithStyle(style.Style{FontSize: style.FontSmall})
	offscreen := mobject.NewRectangle(2, 300, 200).MoveTo(1880, 0)
	overlapA := mobject.NewRectangle(3, 300, 200).MoveTo(-200, 0)
	overlapB := mobject.NewRectangle(4, 300, 200).MoveTo(-180, 0)
	sc.Add(tiny, offscreen, overlapA, overlapB)

	issues := layout.LintScene(sc, layout.DefaultLintOptions())
	var gotSmall, gotOOB, gotOverlap bool
	for _, is := range issues {
		switch is.Kind {
		case layout.IssueSmallText:
			gotSmall = true
		case layout.IssueOutOfBounds:
			gotOOB = true
		case layout.IssueOverlap:
			gotOverlap = true
		}
	}
	if !gotSmall || !gotOOB || !gotOverlap {
		t.Fatalf("expected all 3 lint issue kinds, got small=%v oob=%v overlap=%v (%+v)", gotSmall, gotOOB, gotOverlap, issues)
	}

	// Clean scene built via StageLayout must pass with 0 issues.
	clean := scene.NewScene(1920, 1080).WithFont(style.FontSans, inter).WithFont(style.FontHandDrawn, inter)
	st := layout.NewStageLayout(1920, 1080)
	l, r := st.SplitH(st.Main(0.12, 0.12), 0.5, 48)
	cardA := mobject.NewRectangle(5, 420, 280).WithStyle(style.Style{FillColor: color.White})
	cardB := mobject.NewRectangle(6, 420, 280)
	title := mobject.NewText(7, "Clean Stage Layout").WithRole(style.RoleHeading)
	st.PlaceInRegion(title, st.Header(0.12), layout.RegionFitContain)
	st.PlaceInRegion(cardA, l, layout.RegionFitContain)
	st.PlaceInRegion(cardB, r, layout.RegionFitContain)
	clean.Add(title, cardA, cardB)

	if cleanIssues := layout.LintScene(clean, layout.DefaultLintOptions()); len(cleanIssues) != 0 {
		t.Fatalf("expected 0 issues in clean StageLayout scene, got %+v", cleanIssues)
	}
}
