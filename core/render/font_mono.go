package render

import (
	_ "embed"
	"fmt"
	"sync"
)

var (
	//go:embed embed/JetBrainsMono-Regular.ttf
	jbMonoRegTTF []byte
	//go:embed embed/JetBrainsMono-Bold.ttf
	jbMonoBoldTTF []byte

	defaultMonoOnce sync.Once
	defaultMonoFace FontFace
)

// Mono returns a FontFace backed by JetBrains Mono Regular + Bold (OFL 1.1),
// tuned for crisp syntax-highlighted code snippets and terminal output.
func Mono() (FontFace, error) {
	if len(jbMonoRegTTF) == 0 {
		return nil, fmt.Errorf("render: JetBrainsMono not embedded")
	}
	return LoadFontWithBold("JetBrainsMono", jbMonoRegTTF, jbMonoBoldTTF)
}

// DefaultMono returns a shared, thread-safe cached FontFace for JetBrains Mono.
func DefaultMono() FontFace {
	defaultMonoOnce.Do(func() {
		if f, err := Mono(); err == nil {
			defaultMonoFace = f
		}
	})
	return defaultMonoFace
}
