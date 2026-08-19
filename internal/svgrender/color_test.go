package svgrender

import (
	"math"
	"testing"
)

func TestDecodeARGB(t *testing.T) {
	cases := []struct {
		name       string
		argb       int32
		r, g, b, a float64
	}{
		{"opaque black (negative int32)", -16777216, 0, 0, 0, 1},           // 0xFF000000
		{"opaque red", -65536, 1, 0, 0, 1},                                 // 0xFFFF0000
		{"semi-transparent white", -2130706433, 1, 1, 1, 128.0 / 255.0},    // 0x80FFFFFF
		{"transparent", 0, 0, 0, 0, 0},
	}
	for _, c := range cases {
		r, g, b, a := decodeARGB(c.argb)
		for _, pair := range [][2]float64{{r, c.r}, {g, c.g}, {b, c.b}, {a, c.a}} {
			if math.Abs(pair[0]-pair[1]) > 1e-9 {
				t.Errorf("%s: decodeARGB(%d) = (%v,%v,%v,%v), want (%v,%v,%v,%v)",
					c.name, c.argb, r, g, b, a, c.r, c.g, c.b, c.a)
				break
			}
		}
	}
}

func TestARGBToHex(t *testing.T) {
	hex, alpha := argbToHex(-16777216) // 0xFF000000
	if hex != "#000000" || alpha != 1 {
		t.Errorf("black: got (%q, %v)", hex, alpha)
	}
	hex, alpha = argbToHex(-65536) // 0xFFFF0000
	if hex != "#ff0000" || alpha != 1 {
		t.Errorf("red: got (%q, %v)", hex, alpha)
	}
	hex, alpha = argbToHex(-2147418368) // 0x8000FF00
	if hex != "#00ff00" || math.Abs(alpha-128.0/255.0) > 1e-9 {
		t.Errorf("semi green: got (%q, %v)", hex, alpha)
	}
}

func TestOpacityAttr(t *testing.T) {
	if got := opacityAttr("fill-opacity", 1.0); got != "" {
		t.Errorf("opaque: got %q, want empty", got)
	}
	if got := opacityAttr("fill-opacity", 0.4); got != " fill-opacity=\"0.4\"" {
		t.Errorf("0.4: got %q", got)
	}
}
