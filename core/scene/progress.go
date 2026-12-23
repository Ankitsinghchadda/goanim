package scene

import (
	"fmt"
	"os"
	"time"
)

// ProgressFunc receives frame progress during Play / PlayStill. done
// and total count frames WITHIN the current Play call; implementations
// that want a whole-video counter keep their own cumulative state (see
// StderrProgress). With parallel rendering the callback runs on the
// player's writer goroutine, never concurrently with itself.
type ProgressFunc func(done, total int)

// StderrProgress returns a ProgressFunc that prints a cumulative
// single-line frame counter with throughput to stderr, updated at most
// four times per second:
//
//	goanim: 1284 frames (212.4 fps)
//
// Attach it once with WithProgress; the counter spans all Play calls
// of the video. Long renders stop feeling opaque:
//
//	sc := scene.NewScene(w, h).WithProgress(scene.StderrProgress())
func StderrProgress() ProgressFunc {
	start := time.Now()
	cum := 0
	var lastPrint time.Time
	return func(done, total int) {
		cum++
		now := time.Now()
		if now.Sub(lastPrint) < 250*time.Millisecond && done != total {
			return
		}
		lastPrint = now
		elapsed := now.Sub(start).Seconds()
		if elapsed <= 0 {
			elapsed = 1e-9
		}
		fmt.Fprintf(os.Stderr, "\rgoanim: %d frames (%.1f fps)", cum, float64(cum)/elapsed)
	}
}
