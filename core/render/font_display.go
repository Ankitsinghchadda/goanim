package render

import (
	_ "embed"
	"fmt"
	"sync"
)

var (
	//go:embed embed/SpaceGrotesk-Bold.ttf
	spaceGroteskBoldTTF []byte

	defaultDisplayOnce sync.Once
	defaultDisplayFace FontFace
)

// Display returns a FontFace backed by Space Grotesk Bold (OFL 1.1), used for
// punchy editorial titles and hero telemetry numbers.
func Display() (FontFace, error) {
	if len(spaceGroteskBoldTTF) == 0 {
		return nil, fmt.Errorf("render: SpaceGrotesk-Bold not embedded")
	}
	return LoadFontWithBold("SpaceGrotesk", spaceGroteskBoldTTF, spaceGroteskBoldTTF)
}

// DefaultDisplay returns a shared, thread-safe cached FontFace for Space Grotesk Bold.
func DefaultDisplay() FontFace {
	defaultDisplayOnce.Do(func() {
		if f, err := Display(); err == nil {
			defaultDisplayFace = f
		}
	})
	return defaultDisplayFace
}
