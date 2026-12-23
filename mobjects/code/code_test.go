package code_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/render"
	"github.com/ankitsinghchadda/goanim/core/style"
	"github.com/ankitsinghchadda/goanim/mobjects/code"
)

func TestTokenizeLanguages(t *testing.T) {
	cases := []struct {
		lang code.Language
		line string
		want code.TokenKind
	}{
		{code.LangGo, `func allow(k string) bool {`, code.TokKeyword},
		{code.LangLua, `local c = redis.call("INCR", KEYS[1])`, code.TokKeyword},
		{code.LangPython, `# rate check`, code.TokComment},
		{code.LangSQL, `SELECT count FROM limits;`, code.TokKeyword},
		{code.LangJSON, `{"remaining": 42}`, code.TokNumber},
		{code.LangHTTP, `HTTP/1.1 429 Too Many Requests`, code.TokNumber},
	}
	for _, tc := range cases {
		toks := code.TokenizeLine(tc.lang, tc.line)
		found := false
		for _, tk := range toks {
			if tk.Kind == tc.want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("lang %d line %q missing token kind %d in %+v", tc.lang, tc.line, tc.want, toks)
		}
	}
}

func TestCodeBlockFocusTokenBoundsAndDiff(t *testing.T) {
	srcOld := "val := redis.Get(key)\nval = val + 1\nredis.Set(key, val)"
	srcNew := "val, err := redis.Eval(luaScript, key)\nif err != nil { return err }\nreturn val"

	cb := code.NewCodeBlock(1, code.LangGo, srcOld).
		WithTitle("limiter.go").
		WithTheme(code.ThemeDark)
	cb.SetFocusLines(2, 2)

	tb := cb.TokenBounds(1, "Get")
	lb := cb.LineBounds(1)
	if tb.Empty() || lb.Empty() || tb.Width() >= lb.Width() {
		t.Fatalf("unexpected token/line bounds: tb=%+v lb=%+v", tb, lb)
	}

	mono, err := render.Mono()
	if err != nil {
		t.Fatal(err)
	}
	ctx := style.NewContext()
	ctx.Fonts[style.FontMono] = mono

	diff := cb.DiffTo(srcNew, 600*time.Millisecond)
	r := render.NewCanvasRenderer(render.Options{Supersample: 1})
	for _, frac := range []float64{0, 0.5, 1.0} {
		diff.Apply(frac)
		r.BeginFrame(700, 320, color.RGBA{0x0F, 0x17, 0x2A, 0xFF})
		cb.Render(r, ctx)
		if img := r.Image().(*image.RGBA); img.Bounds().Empty() {
			t.Fatalf("empty image at frac=%v", frac)
		}
	}
}

func TestTerminalRevealLinesAnim(t *testing.T) {
	tb := code.NewTerminalBlock(2, "redis-cli",
		code.TerminalLine{Kind: code.LineCommand, Text: "curl -i https://api.dropkicks.io/buy"},
		code.TerminalLine{Kind: code.LineError, Text: "HTTP/1.1 429 Too Many Requests"},
		code.TerminalLine{Kind: code.LineSuccess, Text: "Retry-After: 12"},
	)
	anim := tb.RevealLinesAnim(900 * time.Millisecond)
	r := render.NewCanvasRenderer(render.Options{Supersample: 1})
	ctx := style.NewContext()

	for _, frac := range []float64{0.2, 0.6, 1.0} {
		anim.Apply(frac)
		r.BeginFrame(720, 260, color.RGBA{0x05, 0x08, 0x10, 0xFF})
		tb.Render(r, ctx)
		if r.Image() == nil {
			t.Fatalf("nil image at frac=%v", frac)
		}
	}
}
