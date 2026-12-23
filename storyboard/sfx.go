package storyboard

import (
	"encoding/binary"
	"fmt"
	"math"
)

// SFXCue records a sound-effect trigger at a specific timestamp (seconds)
// on the story timeline.
type SFXCue struct {
	Name string  `json:"name"`
	T    float64 `json:"t_seconds"`
	Gain float64 `json:"gain"`
}

// SFX records an SFXCue at the current stage clock with default gain (0.45).
func (st *Stage) SFX(name string) {
	st.SFXWithGain(name, 0.45)
}

// SFXWithGain records an SFXCue at the current stage clock with custom gain in [0, 1].
func (st *Stage) SFXWithGain(name string, gain float64) {
	if gain <= 0 {
		gain = 0.45
	}
	st.sfxCues = append(st.sfxCues, SFXCue{
		Name: name,
		T:    st.elapsed.Seconds(),
		Gain: gain,
	})
}

// SFXCues returns all recorded SFX cues in timeline order.
func (st *Stage) SFXCues() []SFXCue {
	return append([]SFXCue(nil), st.sfxCues...)
}

// SynthesizeSFX generates a clean 16-bit mono PCM waveform at sampleRate for
// one of the built-in sound effects: "whoosh", "pop", "click", "alert",
// "chime", or "tick".
func SynthesizeSFX(name string, sampleRate int) ([]int16, error) {
	if sampleRate <= 0 {
		sampleRate = 24000
	}
	var durSec float64
	var gen func(t float64) float64

	switch name {
	case "pop":
		durSec = 0.14
		gen = func(t float64) float64 {
			env := math.Exp(-t * 32)
			freq := 240 + 480*math.Exp(-t*45)
			return env * math.Sin(2*math.Pi*freq*t) * 0.85
		}
	case "click":
		durSec = 0.045
		gen = func(t float64) float64 {
			env := math.Exp(-t * 95)
			return env * (0.6*math.Sin(2*math.Pi*1600*t) + 0.4*math.Sin(2*math.Pi*3200*t))
		}
	case "tick":
		durSec = 0.035
		gen = func(t float64) float64 {
			env := math.Exp(-t * 110)
			return env * math.Sin(2*math.Pi*1150*t) * 0.75
		}
	case "whoosh":
		durSec = 0.28
		var state uint32 = 0x13579BDF
		var lp float64
		gen = func(t float64) float64 {
			env := math.Sin(math.Pi * (t / durSec))
			state = state*1664525 + 1013904223
			white := (float64(state>>16)/32768.0 - 1.0)
			alpha := 0.08 + 0.28*math.Sin(math.Pi*(t/durSec))
			lp += alpha * (white - lp)
			sweep := math.Sin(2 * math.Pi * (140 + 260*(t/durSec)) * t)
			return env * (0.75*lp + 0.15*sweep)
		}
	case "alert":
		durSec = 0.36
		gen = func(t float64) float64 {
			env := math.Exp(-t * 7.5)
			// Double pulse warning tone
			if t > 0.14 && t < 0.17 {
				env *= 0.25
			}
			f1 := math.Sin(2 * math.Pi * 520 * t)
			f2 := math.Sin(2 * math.Pi * 780 * t)
			return env * (0.55*f1 + 0.35*f2)
		}
	case "chime":
		durSec = 0.55
		gen = func(t float64) float64 {
			env := math.Exp(-t*5.5) * math.Min(1, t/0.01)
			c5 := math.Sin(2 * math.Pi * 523.25 * t)
			g5 := math.Sin(2 * math.Pi * 783.99 * t)
			c6 := math.Sin(2 * math.Pi * 1046.50 * t)
			return env * (0.45*c5 + 0.35*g5 + 0.20*c6)
		}
	default:
		return nil, fmt.Errorf("storyboard: unknown SFX %q", name)
	}

	n := int(math.Round(durSec * float64(sampleRate)))
	if n < 1 {
		n = 1
	}
	out := make([]int16, n)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(sampleRate)
		s := math.Tanh(gen(t))
		out[i] = int16(math.Round(s * 32000))
	}
	return out, nil
}

// MixSFXIntoWAV overlays all cues onto inWAV and writes the result to outWAV
// using smooth tanh soft clipping so peaks never wrap.
func MixSFXIntoWAV(inWAV string, cues []SFXCue, outWAV string) error {
	w, err := readWAV(inWAV)
	if err != nil {
		return fmt.Errorf("storyboard: mix sfx: %w", err)
	}
	if w.bitsPerSample != 16 {
		return fmt.Errorf("storyboard: mix sfx requires 16-bit PCM WAV, got %d-bit", w.bitsPerSample)
	}
	totalSamples := len(w.data) / 2
	buf := make([]float64, totalSamples)
	for i := 0; i < totalSamples; i++ {
		v := int16(binary.LittleEndian.Uint16(w.data[i*2 : i*2+2]))
		buf[i] = float64(v) / 32768.0
	}

	sfxCache := map[string][]int16{}
	for _, cue := range cues {
		if cue.Name == "" || cue.T < 0 {
			continue
		}
		gain := cue.Gain
		if gain <= 0 {
			gain = 0.45
		}
		pcm, ok := sfxCache[cue.Name]
		if !ok {
			pcm, err = SynthesizeSFX(cue.Name, w.sampleRate)
			if err != nil {
				return err
			}
			sfxCache[cue.Name] = pcm
		}
		startFrame := int(math.Round(cue.T * float64(w.sampleRate)))
		for i, s := range pcm {
			frame := startFrame + i
			if frame < 0 || frame*w.channels >= totalSamples {
				break
			}
			fv := (float64(s) / 32768.0) * gain
			for ch := 0; ch < w.channels; ch++ {
				buf[frame*w.channels+ch] += fv
			}
		}
	}

	outBytes := make([]byte, len(w.data))
	for i, s := range buf {
		clamped := math.Tanh(s)
		iv := int16(math.Round(clamped * 32767.0))
		binary.LittleEndian.PutUint16(outBytes[i*2:i*2+2], uint16(iv))
	}

	return writeWAV(outWAV, &wavData{
		channels:      w.channels,
		sampleRate:    w.sampleRate,
		bitsPerSample: 16,
		data:          outBytes,
	})
}
