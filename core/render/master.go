package render

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// YouTubeMasterOptions configures YouTube-grade audio loudness normalization
// (-14 LUFS / -1 dBTP), optional sidechain-ducked background music bed,
// 48 kHz stereo AAC encoding, and high-bitrate H.264 High Profile video output.
type YouTubeMasterOptions struct {
	BitrateMbps    float64
	AudioBitrateK  int
	TargetLUFS     float64
	TruePeakDB     float64
	AmbientBedPath string  // optional music bed audio file
	BedGainDB      float64 // attenuation applied to AmbientBedPath (default -28 dB)
	FFmpegPath     string
}

// DefaultYouTubeMasterOptions returns the recommended YouTube mastering preset:
// 9.0 Mbps CBR H.264 High, 256 kbps 48 kHz stereo AAC, -14.0 LUFS, -1.0 dBTP.
func DefaultYouTubeMasterOptions() YouTubeMasterOptions {
	return YouTubeMasterOptions{
		BitrateMbps:   9.0,
		AudioBitrateK: 256,
		TargetLUFS:    -14.0,
		TruePeakDB:    -1.0,
		BedGainDB:     -28.0,
		FFmpegPath:    "ffmpeg",
	}
}

type loudnormStats struct {
	InputI      string `json:"input_i"`
	InputTP     string `json:"input_tp"`
	InputLRA    string `json:"input_lra"`
	InputThresh string `json:"input_thresh"`
	TargetOff   string `json:"target_offset"`
}

// MasterForYouTube produces a YouTube-ready MP4 from a silent/raw videoPath and
// voice narration audioPath, running optional sidechain bed ducking, 2-pass
// EBU R128 loudnorm, and high-bitrate H.264 + 48 kHz stereo AAC encoding.
func MasterForYouTube(videoPath, audioPath, outPath string, opts YouTubeMasterOptions) error {
	if opts.BitrateMbps <= 0 {
		opts.BitrateMbps = 9.0
	}
	if opts.AudioBitrateK <= 0 {
		opts.AudioBitrateK = 256
	}
	if opts.TargetLUFS == 0 {
		opts.TargetLUFS = -14.0
	}
	if opts.TruePeakDB == 0 {
		opts.TruePeakDB = -1.0
	}
	if opts.BedGainDB == 0 {
		opts.BedGainDB = -28.0
	}
	bin := opts.FFmpegPath
	if bin == "" {
		bin = "ffmpeg"
	}
	if _, err := exec.LookPath(bin); err != nil {
		return fmt.Errorf("render: ffmpeg not found on PATH: %w", err)
	}

	buildPreAudioFilter := func() (inputs []string, filterComplex string, audioLabel string) {
		inputs = []string{"-i", audioPath}
		if opts.AmbientBedPath == "" {
			filterComplex = "[0:a]aformat=sample_rates=48000:channel_layouts=stereo[voice]"
			return inputs, filterComplex, "[voice]"
		}
		inputs = append(inputs, "-stream_loop", "-1", "-i", opts.AmbientBedPath)
		filterComplex = fmt.Sprintf(
			"[0:a]aformat=sample_rates=48000:channel_layouts=stereo,asplit=2[voice][sc];"+
				"[1:a]aformat=sample_rates=48000:channel_layouts=stereo,lowpass=f=380,volume=%.1fdB[bed];"+
				"[bed][sc]sidechaincompress=threshold=0.02:ratio=6:attack=30:release=350[ducked];"+
				"[voice][ducked]amix=inputs=2:duration=first:normalize=0[mixed]",
			opts.BedGainDB,
		)
		return inputs, filterComplex, "[mixed]"
	}

	// Pass 1: measure loudnorm stats.
	in1, fc1, lbl1 := buildPreAudioFilter()
	pass1Filter := fmt.Sprintf("%s;%sloudnorm=I=%.1f:TP=%.1f:LRA=11:print_format=json",
		fc1, lbl1, opts.TargetLUFS, opts.TruePeakDB)
	args1 := append([]string{"-hide_banner", "-y"}, in1...)
	args1 = append(args1, "-vn", "-filter_complex", pass1Filter, "-f", "null", "-")
	out1, err := exec.Command(bin, args1...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("render: loudnorm pass 1 failed: %w\n%s", err, out1)
	}
	stats, err := parseLoudnormStats(string(out1))
	if err != nil {
		return err
	}

	// Pass 2: linear loudnorm + high-bitrate CBR H.264 + 48 kHz stereo AAC encode.
	in2, fc2, lbl2 := buildPreAudioFilter()
	pass2Filter := fmt.Sprintf(
		"%s;%sloudnorm=I=%.1f:TP=%.1f:LRA=11:measured_I=%s:measured_TP=%s:measured_LRA=%s:measured_thresh=%s:offset=%s:linear=true[norm]",
		fc2, lbl2, opts.TargetLUFS, opts.TruePeakDB,
		stats.InputI, stats.InputTP, stats.InputLRA, stats.InputThresh, stats.TargetOff,
	)
	kbps := int(opts.BitrateMbps * 1000)
	args2 := []string{"-hide_banner", "-y", "-i", videoPath}
	// Shift audio input indices by +1 because videoPath is input 0.
	if opts.AmbientBedPath == "" {
		pass2Filter = strings.ReplaceAll(pass2Filter, "[0:a]", "[1:a]")
	} else {
		pass2Filter = strings.ReplaceAll(pass2Filter, "[1:a]", "[2:a]")
		pass2Filter = strings.ReplaceAll(pass2Filter, "[0:a]", "[1:a]")
	}
	args2 = append(args2, in2...)
	tmpOut := outPath + ".tmp.mp4"
	_ = os.Remove(tmpOut)
	args2 = append(args2,
		"-filter_complex", pass2Filter,
		"-map", "0:v:0", "-map", "[norm]",
		"-c:v", "libx264", "-profile:v", "high", "-pix_fmt", "yuv420p",
		"-b:v", fmt.Sprintf("%dk", kbps),
		"-minrate", fmt.Sprintf("%dk", kbps),
		"-maxrate", fmt.Sprintf("%dk", kbps),
		"-bufsize", fmt.Sprintf("%dk", kbps*2),
		"-x264-params", "nal-hrd=cbr",
		"-c:a", "aac", "-ar", "48000", "-ac", "2", "-b:a", fmt.Sprintf("%dk", opts.AudioBitrateK),
		"-movflags", "+faststart", "-shortest", tmpOut,
	)
	out2, err := exec.Command(bin, args2...).CombinedOutput()
	if err != nil {
		_ = os.Remove(tmpOut)
		return fmt.Errorf("render: youtube master encode failed: %w\n%s", err, out2)
	}
	if err := os.Rename(tmpOut, outPath); err != nil {
		_ = os.Remove(tmpOut)
		return fmt.Errorf("render: finalize output %q: %w", outPath, err)
	}
	return nil
}

func parseLoudnormStats(log string) (loudnormStats, error) {
	var stats loudnormStats
	start := strings.LastIndex(log, "{")
	end := strings.LastIndex(log, "}")
	if start < 0 || end <= start {
		return stats, fmt.Errorf("render: loudnorm JSON stats missing from ffmpeg output")
	}
	if err := json.Unmarshal([]byte(log[start:end+1]), &stats); err != nil {
		return stats, fmt.Errorf("render: parse loudnorm JSON: %w", err)
	}
	return stats, nil
}
