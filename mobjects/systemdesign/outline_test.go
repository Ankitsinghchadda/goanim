package systemdesign

import (
	"testing"
	"time"

	"github.com/ankitsinghchadda/goanim/core/animation"
	"github.com/ankitsinghchadda/goanim/core/geometry"
)

// Database's silhouette must be a single closed path roughly matching
// its bounds.
func TestDatabaseOutlinePath(t *testing.T) {
	d := NewDatabase(1, "db").MoveTo(100, -50)
	p := d.OutlinePath()
	closed := false
	for _, c := range p.Cmds {
		if c.Kind == geometry.CmdClose {
			closed = true
		}
	}
	if !closed {
		t.Fatal("database silhouette is not closed")
	}
	b := p.Bounds()
	db := d.Bounds()
	if b.Min.X < db.Min.X-1 || b.Max.X > db.Max.X+1 {
		t.Fatalf("silhouette x-extent %v..%v exceeds bounds %v..%v", b.Min.X, b.Max.X, db.Min.X, db.Max.X)
	}
}

// Morphing a Server into a Database must produce a valid intermediate
// and hand reveal over correctly — the domain-mobject morph use case.
func TestServerToDatabaseMorph(t *testing.T) {
	srv := NewServer(1, "api")
	srv.MoveTo(-200, 0)
	d := NewDatabase(2, "db").MoveTo(200, 0)
	d.SetReveal(0)

	m := animation.Morph(srv, d, time.Second)
	m.Apply(0.5)
	mid := geometry.MorphPaths(srv.OutlinePath(), d.OutlinePath(), 0.5)
	if len(mid.Cmds) == 0 {
		t.Fatal("mid-morph path is empty")
	}
	m.Apply(1)
	if d.reveal != 1 {
		t.Fatalf("database reveal after morph = %v, want 1", d.reveal)
	}
}
