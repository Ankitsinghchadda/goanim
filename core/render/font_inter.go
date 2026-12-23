package render

import (
	_ "embed"
	"fmt"
	"sync"
)

var (
	//go:embed embed/Inter-Regular.ttf
	interTTF []byte
	//go:embed embed/Inter-Bold.ttf
	interBoldTTF []byte

	defaultInterOnce sync.Once
	defaultInterFace FontFace
)

// Inter returns a FontFace backed by Inter Regular + Inter Bold (OFL 1.1) —
// the bundled crisp sans-serif used for clean diagrams and body text.
func Inter() (FontFace, error) {
	if len(interTTF) == 0 {
		return nil, fmt.Errorf("render: Inter-Regular not embedded")
	}
	return LoadFontWithBold("Inter", interTTF, interBoldTTF)
}

// DefaultInter returns a shared thread-safe Inter FontFace.
func DefaultInter() FontFace {
	defaultInterOnce.Do(func() {
		if f, err := Inter(); err == nil {
			defaultInterFace = f
		}
	})
	return defaultInterFace
}
