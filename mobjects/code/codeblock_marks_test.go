package code

import (
	"testing"
	"time"
)

func TestHighlightAndStrikeRanges(t *testing.T) {
	cb := NewCodeBlock(1, LangPseudo, "a\nb\nc\nd")
	cb.SetHighlights(Line(1), Line(4))
	for i, want := range []float64{1, 0, 0, 1} {
		if got := cb.mark(i).highlight; got != want {
			t.Fatalf("line %d highlight = %v, want %v", i+1, got, want)
		}
	}
	a := cb.HighlightAnim(time.Second, Line(2))
	a.Apply(0)
	if cb.mark(0).highlight != 1 {
		t.Fatal("highlight animation must start from the current state")
	}
	a.Apply(1)
	if cb.mark(0).highlight != 0 || cb.mark(1).highlight != 1 {
		t.Fatalf("highlight animation end state wrong: %+v", cb.marks)
	}
}

func TestStrikesFollowKeptLinesThroughDiff(t *testing.T) {
	cb := NewCodeBlock(1, LangPseudo, "a\nb\nc")
	cb.SetStrikes(Line(2))
	d := cb.DiffTo("new\na\nb\nc", time.Second)
	d.Apply(0.5)
	d.Apply(1)
	for i, want := range []float64{0, 0, 1, 0} {
		if got := cb.mark(i).strike; got != want {
			t.Fatalf("after diff line %d strike = %v, want %v", i+1, got, want)
		}
	}
}

func TestPseudoTokens(t *testing.T) {
	kinds := map[string]TokenKind{}
	for _, l := range []string{"on POST /votes (ticket):", "  save the vote in database", "on GET /results:  # hit"} {
		for _, tk := range TokenizeLine(LangPseudo, l) {
			kinds[tk.Text] = tk.Kind
		}
	}
	for w, k := range map[string]TokenKind{"on": TokKeyword, "POST": TokFunc, "GET": TokOperator, "save": TokKeyword, "database": TokType, "# hit": TokComment} {
		if got, ok := kinds[w]; !ok || got != k {
			t.Errorf("%q: kind %v (found %v), want %v", w, got, ok, k)
		}
	}
}
