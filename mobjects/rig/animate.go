package rig

import (
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/animation/easing"
	"github.com/ankitsinghchadda/goanim/core/mobject"
)

// Keyframe is one target pose in a pose track, with the time to reach
// it from the previous keyframe and the easing to use along the way.
type Keyframe struct {
	Pose *Pose
	Dur  time.Duration
	Ease easing.Func // nil → OutCubic
}

// PoseTo animates the figure from its current pose to target over dur.
//
// The "from" pose is captured (cloned) at construction, mirroring how
// animation.MoveTo captures the start position. Only Angle and Scale
// are interpolated — the Root transform (figure position/orientation)
// is left untouched so PoseTo composes in Parallel with MoveTo/Shift
// without the two fighting over Root.
func PoseTo(fig *Figure, target *Pose, dur time.Duration, ease easing.Func) animation.Animation {
	if ease == nil {
		ease = easing.OutCubic
	}
	return Animate(fig, Keyframe{Pose: target, Dur: dur, Ease: ease})
}

// Animate plays the figure through a sequence of keyframe poses as a
// single Animation. This is the right tool for multi-pose motion
// (windup → strike → settle): unlike a Sequence of PoseTo calls, the
// track interpolates between adjacent keyframes internally, so no
// segment clobbers another (a Sequence snaps earlier same-target
// children to their end state, which would erase intermediate poses).
//
// The first segment runs from the figure's current pose (captured at
// construction) to frames[0].Pose; each subsequent segment runs
// between consecutive keyframes. Only Angle and Scale are animated.
func Animate(fig *Figure, frames ...Keyframe) animation.Animation {
	segs := make([]segment, 0, len(frames))
	var total time.Duration
	for _, kf := range frames {
		e := kf.Ease
		if e == nil {
			e = easing.OutCubic
		}
		segs = append(segs, segment{to: kf.Pose.Clone(), dur: kf.Dur, ease: e})
		total += kf.Dur
	}
	return &poseTrack{
		fig:  fig,
		from: fig.pose.Clone(),
		segs: segs,
		dur:  total,
	}
}

type segment struct {
	to   *Pose
	dur  time.Duration
	ease easing.Func
}

type poseTrack struct {
	fig  *Figure
	from *Pose
	segs []segment
	dur  time.Duration
}

func (a *poseTrack) Apply(t float64) {
	if len(a.segs) == 0 {
		return
	}
	t = clamp01t(t)

	// Locate the active segment and the eased local progress within it.
	prev := a.from
	if a.dur == 0 {
		a.writeLerp(prev, a.segs[len(a.segs)-1].to, 1)
		return
	}
	scenePos := time.Duration(t * float64(a.dur))
	elapsed := time.Duration(0)
	for i, seg := range a.segs {
		end := elapsed + seg.dur
		if scenePos < end || i == len(a.segs)-1 {
			var local float64
			if seg.dur == 0 {
				local = 1
			} else {
				local = float64(scenePos-elapsed) / float64(seg.dur)
			}
			local = clamp01t(local)
			a.writeLerp(prev, seg.to, seg.ease(local))
			return
		}
		elapsed = end
		prev = seg.to
	}
}

// writeLerp sets the figure's pose to the interpolation of from→to at
// eased parameter e. Angles take the shortest path; scales are linear.
func (a *poseTrack) writeLerp(from, to *Pose, e float64) {
	cur := a.fig.pose
	for i := range cur.Angle {
		cur.Angle[i] = lerpAngle(from.Angle[i], to.Angle[i], e)
	}
	for i := range cur.Scale {
		cur.Scale[i] = from.Scale[i] + (to.Scale[i]-from.Scale[i])*e
	}
}

func (a *poseTrack) Duration() time.Duration    { return a.dur }
func (a *poseTrack) Targets() []mobject.Mobject { return []mobject.Mobject{a.fig} }

func clamp01t(t float64) float64 {
	if t < 0 {
		return 0
	}
	if t > 1 {
		return 1
	}
	return t
}
