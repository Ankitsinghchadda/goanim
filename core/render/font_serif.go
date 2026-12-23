package render

import (
	"strings"
	"sync"

	"github.com/go-fonts/latin-modern/lmroman10bold"
	"github.com/go-fonts/latin-modern/lmroman12regular"
)

var (
	defaultSerifOnce sync.Once
	defaultSerifFace FontFace
)

// Serif returns a FontFace backed by Latin Modern Roman (GUST Font
// License) — the textbook serif used for headings and diagram labels.
func Serif() (FontFace, error) {
	f, err := LoadFontWithBold("LatinModernRoman", lmroman12regular.TTF, lmroman10bold.TTF)
	if err != nil {
		return nil, err
	}
	// The font engine cannot parse these glyphs and would panic on them.
	f.(*canvasFontFace).subst = strings.NewReplacer("¾", "3/4", "Ự", "Ư", "‱", "/10000")
	return f, nil
}

// DefaultSerif returns a shared thread-safe Latin Modern Roman FontFace.
func DefaultSerif() FontFace {
	defaultSerifOnce.Do(func() {
		if f, err := Serif(); err == nil {
			defaultSerifFace = f
		}
	})
	return defaultSerifFace
}
