package fluent

import (
	"math"
	"testing"
)

func TestIcons(t *testing.T) {
	if len(icons) < 30 {
		t.Fatalf("%d icons", len(icons))
	}
	for name, segs := range icons {
		if len(segs) < 3 || segs[0].op != 'M' {
			t.Errorf("%s: %d steps", name, len(segs))
		}
		for _, s := range segs {
			for _, p := range s.pts[:map[byte]int{'M': 1, 'L': 1, 'C': 3}[s.op]] {
				if p.X < 0.5 || p.X > 19.5 || p.Y < 0.5 || p.Y > 19.5 || math.IsNaN(float64(p.X)) { // Fluent icons keep a margin
					t.Fatalf("%s: point %v outside the icon box", name, p)
				}
			}
		}
	}
}

// An arc from (0,10) to (20,10) with radius 10 passes through the top (10,0).
func TestArc(t *testing.T) {
	segs := ParsePath("M0 10a10 10 0 0 1 20 0z")
	mid := segs[1].pts[2] // end of the first quarter
	if math.Abs(float64(mid.X-10)) > 0.01 || math.Abs(float64(mid.Y)) > 0.01 {
		t.Fatalf("first quarter ends at %v", mid)
	}
}
