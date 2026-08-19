package svgrender

import (
	"strings"
	"testing"
)

// uniform builds inkPoints at fixed width w.
func uniform(w float64, xy ...float64) []inkPoint {
	pts := make([]inkPoint, len(xy)/2)
	for i := range pts {
		pts[i] = inkPoint{x: xy[2*i], y: xy[2*i+1], w: w}
	}
	return pts
}

func TestEnvelopeHorizontalStroke(t *testing.T) {
	// Horizontal stroke, width 2.2 → rails offset exactly ±1.1 in y,
	// semicircular caps of radius 1.1 at both ends.
	d, dot := envelopePathD(uniform(2.2, 0, 0, 10, 0), 2)
	if dot != nil {
		t.Fatal("expected path, got dot")
	}
	want := "M 0,1.1 L 10,1.1 A 1.1,1.1 0 0 0 10,-1.1 L 0,-1.1 A 1.1,1.1 0 0 0 0,1.1 Z"
	if d != want {
		t.Errorf("d = %q\nwant %q", d, want)
	}
}

func TestEnvelopeDot(t *testing.T) {
	// Two coincident points collapse to a dot with the max width.
	pts := []inkPoint{{x: 5, y: 5, w: 1}, {x: 5, y: 5, w: 3}}
	d, dot := envelopePathD(pts, 2)
	if d != "" || dot == nil {
		t.Fatalf("expected dot, got d=%q dot=%v", d, dot)
	}
	if dot.x != 5 || dot.y != 5 || dot.w != 3 {
		t.Errorf("dot = %+v, want x=5 y=5 w=3", *dot)
	}
}

func TestEnvelopeDedupCoincidentInterior(t *testing.T) {
	// Repeated interior point must not produce NaN tangents.
	d, dot := envelopePathD(uniform(2, 0, 0, 5, 0, 5, 0, 10, 0), 2)
	if dot != nil {
		t.Fatal("expected path, got dot")
	}
	if strings.Contains(d, "NaN") {
		t.Errorf("path contains NaN: %q", d)
	}
	if !strings.HasSuffix(d, "Z") {
		t.Errorf("path not closed: %q", d)
	}
}

func TestEnvelopeExactDoubleBack(t *testing.T) {
	// P[i+1] == P[i-1] makes the central difference vanish; the forward
	// difference fallback must keep tangents finite.
	d, dot := envelopePathD(uniform(2, 0, 0, 10, 0, 0, 0), 2)
	if dot != nil {
		t.Fatal("expected path, got dot")
	}
	if strings.Contains(d, "NaN") {
		t.Errorf("path contains NaN: %q", d)
	}
}

func TestEnvelopeVariableWidth(t *testing.T) {
	// Width varies along the stroke: rail offsets must track per-point widths.
	pts := []inkPoint{{x: 0, y: 0, w: 1}, {x: 10, y: 0, w: 4}}
	d, _ := envelopePathD(pts, 2)
	want := "M 0,0.5 L 10,2 A 2,2 0 0 0 10,-2 L 0,-0.5 A 0.5,0.5 0 0 0 0,0.5 Z"
	if d != want {
		t.Errorf("d = %q\nwant %q", d, want)
	}
}
