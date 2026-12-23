package storyboard

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Audio helpers for the narration pipeline, in pure Go (no ffprobe /
// ffmpeg needed). They understand the simple PCM WAV files the TTS
// step produces (audio/clips_<name>/NNN.wav — 24 kHz mono 16-bit) and
// replicate the pad/concat semantics of audio/*_narrate.py:
//
//   - MeasureClips → the per-beat duration manifest (clip + breath pad)
//   - BuildNarrationWAV → the master track: each clip placed at its
//     beat's start time, trailing silence filling each beat window.
//
// The master WAV then muxes into the video either during the encode
// (render.VideoOptions.AudioFile) or afterwards (render.MuxAudio).

// ClipPad is the "breath" appended to each measured clip duration so
// beats don't feel clipped. Matches PAD_S in the Python pipeline.
const ClipPad = 180 * time.Millisecond

// wavData is one decoded PCM WAV: format parameters + raw sample bytes.
type wavData struct {
	channels      int
	sampleRate    int
	bitsPerSample int
	data          []byte
}

func (w *wavData) bytesPerSecond() int {
	return w.sampleRate * w.channels * (w.bitsPerSample / 8)
}

func (w *wavData) duration() float64 {
	bps := w.bytesPerSecond()
	if bps == 0 {
		return 0
	}
	return float64(len(w.data)) / float64(bps)
}

// readWAV parses a PCM WAV file (RIFF, format 1 = uncompressed PCM).
func readWAV(path string) (*wavData, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) < 44 || string(raw[0:4]) != "RIFF" || string(raw[8:12]) != "WAVE" {
		return nil, fmt.Errorf("%s: not a RIFF/WAVE file", path)
	}
	var w wavData
	// Walk chunks: "fmt " gives the format, "data" the samples.
	off := 12
	for off+8 <= len(raw) {
		id := string(raw[off : off+4])
		size := int(binary.LittleEndian.Uint32(raw[off+4 : off+8]))
		body := off + 8
		if body+size > len(raw) {
			size = len(raw) - body // tolerate truncated final chunk
		}
		switch id {
		case "fmt ":
			if size < 16 {
				return nil, fmt.Errorf("%s: short fmt chunk", path)
			}
			format := binary.LittleEndian.Uint16(raw[body : body+2])
			if format != 1 {
				return nil, fmt.Errorf("%s: WAV format %d unsupported (want PCM)", path, format)
			}
			w.channels = int(binary.LittleEndian.Uint16(raw[body+2 : body+4]))
			w.sampleRate = int(binary.LittleEndian.Uint32(raw[body+4 : body+8]))
			w.bitsPerSample = int(binary.LittleEndian.Uint16(raw[body+14 : body+16]))
		case "data":
			w.data = raw[body : body+size]
		}
		off = body + size
		if size%2 == 1 {
			off++ // chunks are word-aligned
		}
	}
	if w.sampleRate == 0 || w.data == nil {
		return nil, fmt.Errorf("%s: missing fmt or data chunk", path)
	}
	return &w, nil
}

// writeWAV writes PCM samples with the given format as a WAV file.
func writeWAV(path string, w *wavData) error {
	blockAlign := w.channels * (w.bitsPerSample / 8)
	hdr := make([]byte, 44)
	copy(hdr[0:4], "RIFF")
	binary.LittleEndian.PutUint32(hdr[4:8], uint32(36+len(w.data)))
	copy(hdr[8:12], "WAVE")
	copy(hdr[12:16], "fmt ")
	binary.LittleEndian.PutUint32(hdr[16:20], 16)
	binary.LittleEndian.PutUint16(hdr[20:22], 1) // PCM
	binary.LittleEndian.PutUint16(hdr[22:24], uint16(w.channels))
	binary.LittleEndian.PutUint32(hdr[24:28], uint32(w.sampleRate))
	binary.LittleEndian.PutUint32(hdr[28:32], uint32(w.sampleRate*blockAlign))
	binary.LittleEndian.PutUint16(hdr[32:34], uint16(blockAlign))
	binary.LittleEndian.PutUint16(hdr[34:36], uint16(w.bitsPerSample))
	copy(hdr[36:40], "data")
	binary.LittleEndian.PutUint32(hdr[40:44], uint32(len(w.data)))
	out := append(hdr, w.data...)
	return os.WriteFile(path, out, 0o644)
}

// clipPath returns the conventional per-beat clip path: <dir>/NNN.wav.
func clipPath(dir string, idx int) string {
	return filepath.Join(dir, fmt.Sprintf("%03d.wav", idx))
}

// MeasureClips measures the per-beat TTS clips in dir (000.wav,
// 001.wav, … — one per beat, contiguous from 0) and returns the
// duration manifest: clip length + ClipPad, in seconds per beat. This
// replaces the manifest JSON round-trip — pace a story directly off
// its clips dir:
//
//	durs, err := storyboard.MeasureClips("audio/clips_caching")
func MeasureClips(dir string) ([]float64, error) {
	var durs []float64
	for idx := 0; ; idx++ {
		p := clipPath(dir, idx)
		if _, err := os.Stat(p); err != nil {
			if idx == 0 {
				return nil, fmt.Errorf("storyboard: no clips found in %s (want 000.wav, 001.wav, …)", dir)
			}
			return durs, nil
		}
		w, err := readWAV(p)
		if err != nil {
			return nil, fmt.Errorf("storyboard: measure clip: %w", err)
		}
		durs = append(durs, w.duration()+ClipPad.Seconds())
	}
}

// BuildNarrationWAV lays each beat's clip at its start time on a
// single master track: leading silence up to the first beat, then
// each clip padded with trailing silence to fill its beat window
// (clips longer than their window are truncated — shouldn't happen
// when the video was paced to the clips). videoDur is the rendered
// video's total length in seconds (Stage.Elapsed().Seconds()).
//
// Beats whose clip is missing get silence and are returned in
// missing — the normal state after editing a story's narration but
// before re-running TTS. All present clips must share one PCM format
// (the TTS pipeline's clips do).
func BuildNarrationWAV(beats []Beat, clipsDir string, videoDur float64, outPath string) (missing []int, err error) {
	if len(beats) == 0 {
		return nil, fmt.Errorf("storyboard: no beats to build narration from")
	}
	first, err := readWAV(clipPath(clipsDir, beats[0].Idx))
	if err != nil {
		return nil, fmt.Errorf("storyboard: narration: %w", err)
	}
	master := &wavData{
		channels:      first.channels,
		sampleRate:    first.sampleRate,
		bitsPerSample: first.bitsPerSample,
	}
	blockAlign := master.channels * (master.bitsPerSample / 8)
	// appendWindow adds PCM bytes for exactly `seconds` of audio,
	// using src's samples first and silence for the remainder.
	appendWindow := func(src []byte, seconds float64) {
		want := int(seconds*float64(master.sampleRate)+0.5) * blockAlign
		if len(src) > want {
			src = src[:want]
		}
		master.data = append(master.data, src...)
		if pad := want - len(src); pad > 0 {
			master.data = append(master.data, make([]byte, pad)...)
		}
	}

	if lead := beats[0].T; lead > 0.01 {
		appendWindow(nil, lead)
	}
	for k, b := range beats {
		end := videoDur
		if k+1 < len(beats) {
			end = beats[k+1].T
		}
		window := end - b.T
		if window < 0.05 {
			window = 0.05
		}
		p := clipPath(clipsDir, b.Idx)
		if _, statErr := os.Stat(p); statErr != nil {
			missing = append(missing, b.Idx)
			appendWindow(nil, window) // silence — clip not synthesized yet
			continue
		}
		clip, err := readWAV(p)
		if err != nil {
			return missing, fmt.Errorf("storyboard: narration beat %d: %w", b.Idx, err)
		}
		if clip.sampleRate != master.sampleRate || clip.channels != master.channels || clip.bitsPerSample != master.bitsPerSample {
			return missing, fmt.Errorf("storyboard: clip %03d.wav format differs from clip %03d.wav", b.Idx, beats[0].Idx)
		}
		appendWindow(clip.data, window)
	}
	if err := writeWAV(outPath, master); err != nil {
		return missing, fmt.Errorf("storyboard: write narration wav: %w", err)
	}
	return missing, nil
}
