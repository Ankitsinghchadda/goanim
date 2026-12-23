package scene

import (
	"fmt"
	"image"
	"sync"

	"github.com/ankitsinghchadda/goanim/core/render"
)

// frameJob is one frame of work flowing through the parallel pipeline.
// snap == nil means "this frame is pixel-identical to the previous
// one" (hash match) — the writer re-emits its last image and no
// rasterization happens at all.
type frameJob struct {
	snap   *render.FrameSnapshot
	repeat int           // how many times to write the frame (stride)
	img    image.Image   // set by the worker that rasterized snap
	done   chan struct{} // closed by the worker when img is ready
}

// runFramesParallel is the multi-core frame loop. The division of
// labor mirrors what makes parallelism safe here:
//
//   - Producer (this goroutine): applies the animation — which MUTATES
//     mobject state and therefore must stay sequential — and records
//     each frame's display list into an immutable FrameSnapshot.
//   - Workers: rasterize snapshots concurrently. Snapshots contain
//     only path layers (text is decomposed at record time), so
//     rasterization touches no shared state.
//   - Writer: consumes jobs strictly in production order, waits for
//     each frame's pixels, and streams them to the sink. Output is
//     byte-identical to the sequential path.
//
// Frames whose snapshot hash matches the previous frame skip the
// worker pool entirely — the writer just re-emits its last image.
func (s *Scene) runFramesParallel(sink FrameWriter, numFrames, stride int, applyAt func(t float64), snapper render.Snapshotter, workers int) (int, error) {
	queueLen := workers * 2
	work := make(chan *frameJob, queueLen)
	pending := make(chan *frameJob, queueLen)
	stop := make(chan struct{}) // closed by the writer on sink error

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range work {
				j.img = j.snap.Rasterize()
				close(j.done)
			}
		}()
	}

	type writerResult struct {
		written int
		err     error
		lastImg image.Image
	}
	resCh := make(chan writerResult, 1)
	go func() {
		res := writerResult{lastImg: s.lastFrameImg}
		defer func() { resCh <- res }()
		for j := range pending {
			if j.snap != nil {
				<-j.done
				res.lastImg = j.img
			}
			if res.err != nil {
				continue // sink already failed; drain remaining jobs
			}
			for k := 0; k < j.repeat; k++ {
				if err := sink.WriteFrame(res.lastImg); err != nil {
					res.err = fmt.Errorf("write frame %d: %w", res.written, err)
					close(stop)
					break
				}
				res.written++
				if s.Progress != nil {
					s.Progress(res.written, numFrames)
				}
			}
		}
	}()

	prevHash, havePrev := s.lastFrameHash, s.lastFrameImg != nil
produce:
	for i := 0; i < numFrames; i += stride {
		t := 1.0
		if numFrames > 1 {
			t = float64(i) / float64(numFrames-1)
		}
		applyAt(t)
		s.buildFrame()
		snap := snapper.Snapshot()
		repeat := stride
		if i+repeat > numFrames {
			repeat = numFrames - i
		}
		j := &frameJob{repeat: repeat}
		if !havePrev || snap.Hash() != prevHash {
			j.snap = snap
			j.done = make(chan struct{})
		}
		prevHash, havePrev = snap.Hash(), true
		if j.snap != nil {
			select {
			case work <- j:
			case <-stop:
				break produce
			}
		}
		select {
		case pending <- j:
		case <-stop:
			break produce
		}
	}
	close(work)
	close(pending)
	wg.Wait()
	res := <-resCh
	s.lastFrameHash, s.lastFrameImg = prevHash, res.lastImg
	if res.err == nil && stride > 1 {
		// Coarse strides may not land on the final frame; leave the
		// scene in its exact end state so subsequent animations (which
		// capture state when they start) compose correctly.
		applyAt(1)
	}
	return res.written, res.err
}
