package systemdesign

import (
	"testing"

	"github.com/ankitsinghchadda/goanim/core/geometry"
	"github.com/ankitsinghchadda/goanim/core/mobject"
)

func TestArrowPathMatchesEndpoints(t *testing.T) {
	a := mobject.NewRectangle(1, 80, 60).MoveTo(-300, -100)
	b := mobject.NewRectangle(2, 80, 60).MoveTo(300, 200)
	for _, rt := range []RoutingStyle{RoutingStraight, RoutingOrthogonal, RoutingCurved} {
		ar := NewArrow(3, a, b).WithRouting(rt)
		p1, p2 := ar.Endpoints()
		path := ar.Path()
		if d := geometry.PointAlongPath(path, 0).Distance(p1); d > 1e-6 {
			t.Errorf("routing %d start off by %v", rt, d)
		}
		if d := geometry.PointAlongPath(path, 1e9).Distance(p2); d > 1e-6 {
			t.Errorf("routing %d end off by %v", rt, d)
		}
	}
}
