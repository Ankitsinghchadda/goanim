package direction_test

import (
	"math"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/direction"
	"github.com/ankitsinghchadda/goanim/core/mobject"
)

func TestFrameMobjectsComputesTightCameraViewport(t *testing.T) {
	cam := direction.NewCamera()
	a := mobject.NewRectangle(1, 200, 120).MoveTo(300, 150)
	b := mobject.NewRectangle(2, 200, 120).MoveTo(600, 150)

	anim := cam.FrameMobjects([]mobject.Mobject{a, b}, 1920, 1080, 0.10, 500*time.Millisecond)
	anim.Apply(1.0)

	if math.Abs(cam.Cx-450) > 1e-3 || math.Abs(cam.Cy-150) > 1e-3 {
		t.Fatalf("expected camera centered at (450, 150), got (%v, %v)", cam.Cx, cam.Cy)
	}
	// Union width = 500; usableW = 1920*0.8 = 1536 -> zoom ~ 3.07 clamped to 3.0.
	if cam.Zoom < 2.0 || cam.Zoom > 3.0 {
		t.Fatalf("expected zoomed-in factor in [2.0, 3.0], got %v", cam.Zoom)
	}
}
