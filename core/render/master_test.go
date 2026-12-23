package render

import (
	"encoding/binary"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/ankitsinghchadda/goanim/core/geometry"
)

func TestParseLoudnormStats(t *testing.T) {
	sampleLog := `
[Parsed_loudnorm_0 @ 0x1234]
{
	"input_i" : "-16.77",
	"input_tp" : "-3.99",
	"input_lra" : "3.40",
	"input_thresh" : "-27.10",
	"target_offset" : "2.77"
}
`
	st, err := parseLoudnormStats(sampleLog)
	if err != nil {
		t.Fatalf("parseLoudnormStats: %v", err)
	}
	if st.InputI != "-16.77" || st.TargetOff != "2.77" {
		t.Fatalf("unexpected parsed stats: %+v", st)
	}
	if _, err := parseLoudnormStats("no json here"); err == nil {
		t.Fatalf("expected error on missing JSON")
	}
}

func TestGradientGlowAndMasterSmoke(t *testing.T) {
	r := NewCanvasRenderer(Options{Supersample: 1})
	r.BeginFrame(200, 120, color.RGBA{0x09, 0x0D, 0x16, 0xFF})
	r.DrawPath(geometry.RectanglePath(-60, -30, 120, 60, 12), PathStyle{
		Stroke:      color.RGBA{0x22, 0xD3, 0xEE, 0xFF},
		StrokeWidth: 2,
		GlowColor:   color.RGBA{0x22, 0xD3, 0xEE, 0xFF},
		GlowRadius:  8,
		FillGradient: &Gradient{
			Start: geometry.Pt(-60, -30),
			End:   geometry.Pt(60, 30),
			Stops: []GradientStop{
				{Offset: 0, Color: color.RGBA{0x0F, 0x17, 0x2A, 0xFF}},
				{Offset: 1, Color: color.RGBA{0x1E, 0x3A, 0x5F, 0xFF}},
			},
		},
	})
	if r.Image() == nil {
		t.Fatalf("expected non-nil gradient/glow frame")
	}

	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed; skipping MasterForYouTube integration smoke")
	}
	dir := t.TempDir()
	vidPath := filepath.Join(dir, "in.mp4")
	wavPath := filepath.Join(dir, "voice.wav")
	outPath := filepath.Join(dir, "out.mp4")

	// Generate 0.4s mono 24 kHz sine wave WAV.
	const sr = 24000
	n := int(sr * 0.4)
	hdr := make([]byte, 44+n*2)
	copy(hdr[0:4], "RIFF")
	binary.LittleEndian.PutUint32(hdr[4:8], uint32(36+n*2))
	copy(hdr[8:12], "WAVE")
	copy(hdr[12:16], "fmt ")
	binary.LittleEndian.PutUint32(hdr[16:20], 16)
	binary.LittleEndian.PutUint16(hdr[20:22], 1)
	binary.LittleEndian.PutUint16(hdr[22:24], 1)
	binary.LittleEndian.PutUint32(hdr[24:28], sr)
	binary.LittleEndian.PutUint32(hdr[28:32], sr*2)
	binary.LittleEndian.PutUint16(hdr[32:34], 2)
	binary.LittleEndian.PutUint16(hdr[34:36], 16)
	copy(hdr[36:40], "data")
	binary.LittleEndian.PutUint32(hdr[40:44], uint32(n*2))
	for i := 0; i < n; i++ {
		val := int16(8000)
		if (i/60)%2 == 1 {
			val = -8000
		}
		binary.LittleEndian.PutUint16(hdr[44+i*2:44+i*2+2], uint16(val))
	}
	if err := os.WriteFile(wavPath, hdr, 0o644); err != nil {
		t.Fatal(err)
	}

	enc, err := NewVideoEncoder(vidPath, VideoOptions{Width: 160, Height: 90, FPS: 10, CRF: 28, Preset: "ultrafast"})
	if err != nil {
		t.Fatal(err)
	}
	img := r.Image()
	_ = img
	r.BeginFrame(160, 90, color.RGBA{0x10, 0x20, 0x30, 0xFF})
	fImg := r.Image()
	for i := 0; i < 4; i++ {
		if err := enc.WriteFrame(fImg); err != nil {
			t.Fatal(err)
		}
	}
	if err := enc.Close(); err != nil {
		t.Fatal(err)
	}

	opts := DefaultYouTubeMasterOptions()
	opts.BitrateMbps = 1.0
	if err := MasterForYouTube(vidPath, wavPath, outPath, opts); err != nil {
		t.Fatalf("MasterForYouTube: %v", err)
	}
	st, err := os.Stat(outPath)
	if err != nil || st.Size() == 0 {
		t.Fatalf("expected non-empty mastered MP4: err=%v", err)
	}
}
