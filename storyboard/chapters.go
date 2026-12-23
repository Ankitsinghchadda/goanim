package storyboard

import (
	"fmt"
	"math"
	"os"
	"strings"
)

// Chapter marks a timestamped YouTube chapter boundary recorded on the Stage clock.
type Chapter struct {
	Title string  `json:"title"`
	T     float64 `json:"t_seconds"`
}

// Chapter records a chapter marker at the current elapsed stage time.
func (st *Stage) Chapter(title string) {
	if title == "" {
		return
	}
	st.chapters = append(st.chapters, Chapter{
		Title: title,
		T:     st.elapsed.Seconds(),
	})
}

// Chapters returns all recorded chapters in timeline order.
func (st *Stage) Chapters() []Chapter {
	return append([]Chapter(nil), st.chapters...)
}

// WriteYouTubeChapters formats recorded chapters as `M:SS  Title` (or
// `H:MM:SS  Title` for videos >= 1h) and writes them to path.
func (st *Stage) WriteYouTubeChapters(path string) error {
	var sb strings.Builder
	for _, ch := range st.chapters {
		sb.WriteString(formatYouTubeTime(ch.T))
		sb.WriteString("  ")
		sb.WriteString(ch.Title)
		sb.WriteByte('\n')
	}
	if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
		return fmt.Errorf("storyboard: write chapters: %w", err)
	}
	return nil
}

// WriteSRT exports recorded Beats as a standard SubRip (.srt) caption file.
func (st *Stage) WriteSRT(path string) error {
	var sb strings.Builder
	totalDur := st.elapsed.Seconds()
	for i, b := range st.beats {
		start := b.T
		var end float64
		if i+1 < len(st.beats) {
			end = st.beats[i+1].T - 0.05
		} else if i < len(st.cfg.Manifest) && st.cfg.Manifest[i] > 0 {
			end = start + st.cfg.Manifest[i]
		} else if totalDur > start {
			end = totalDur
		} else {
			end = start + ReadHold(b.Text).Seconds()
		}
		if end <= start {
			end = start + 1.0
		}
		fmt.Fprintf(&sb, "%d\n%s --> %s\n%s\n\n", i+1, formatSRTTime(start), formatSRTTime(end), b.Text)
	}
	if err := os.WriteFile(path, []byte(sb.String()), 0o644); err != nil {
		return fmt.Errorf("storyboard: write srt: %w", err)
	}
	return nil
}

func formatYouTubeTime(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	total := int(math.Floor(sec + 0.5))
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

func formatSRTTime(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	totalMS := int(math.Round(sec * 1000))
	h := totalMS / 3600000
	m := (totalMS % 3600000) / 60000
	s := (totalMS % 60000) / 1000
	ms := totalMS % 1000
	return fmt.Sprintf("%02d:%02d:%02d,%03d", h, m, s, ms)
}
