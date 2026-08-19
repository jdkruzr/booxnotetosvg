package svgrender

import (
	"math"
	"testing"
)

// Values pinned to the raster renderer's formula:
// max(MinWidthFactor*t + (p/4095)^exp * (Max-Min)*t, 0.5)
func TestPressureToWidth(t *testing.T) {
	cases := []struct {
		name      string
		pressure  float64
		thickness float64
		penType   int32
		want      float64
	}{
		{"gel full pressure", 4095, 2, 3, 2.0},               // 0.4*2 + 1*(0.6)*2
		{"square pen full", 4095, 2, 47, 2.2},                // 0.9*2 + 1*(0.2)*2
		{"zero pressure clamps to min factor", 0, 2, 3, 0.8}, // 0.4*2
		{"tiny stroke clamps to 0.5", 0, 0.1, 2, 0.5},
		{"overpressure clamps to 1.0 normalized", 9000, 2, 47, 2.2},
	}
	for _, c := range cases {
		got := pressureToWidth(c.pressure, c.thickness, getPenStyle(c.penType))
		if math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}

	// Mid-pressure value pinned against an independent evaluation of the curve.
	ps := getPenStyle(3)
	want := 0.4*2 + math.Pow(2048.0/4095.0, 0.6)*0.6*2
	if got := pressureToWidth(2048, 2, ps); math.Abs(got-want) > 1e-12 {
		t.Errorf("mid pressure: got %v, want %v", got, want)
	}
}

func TestGetPenStyleUnknownFallsBack(t *testing.T) {
	if getPenStyle(999) != defaultPenStyle {
		t.Error("unknown pen type should return defaultPenStyle")
	}
}
