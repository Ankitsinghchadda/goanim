package render

import (
	"testing"

	"github.com/tdewolff/canvas"
)

// The font engine rejects a few CFF glyphs in some Latin Modern cuts and
// panics when drawing them, so every glyph users can type must parse.
func TestSerifGlyphsAllParse(t *testing.T) {
	f, err := Serif()
	if err != nil {
		t.Fatal(err)
	}
	cf := f.(*canvasFontFace)
	for _, st := range []canvas.FontStyle{canvas.FontRegular, canvas.FontBold} {
		face := cf.family.Face(20, canvas.Black, st)
		for r := rune(32); r < 0x2300; r++ {
			if _, _, err := face.ToPath(cf.clean(string(r))); err != nil {
				t.Errorf("style %v glyph %q: %v", st, r, err)
			}
		}
	}
}
