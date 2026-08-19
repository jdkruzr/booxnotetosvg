package svgrender

import "fmt"

// decodeARGB extracts RGBA components from a packed ARGB int32.
// Boox stores color as 0xAARRGGBB.
// Note: When argb is negative (high bit set), right-shift performs arithmetic right-shift,
// replicating the sign bit. The masking operation (&0xFF) isolates the low 8 bits,
// effectively treating the result as an unsigned byte regardless of sign extension.
func decodeARGB(argb int32) (r, g, b, a float64) {
	a = float64((argb>>24)&0xFF) / 255.0
	r = float64((argb>>16)&0xFF) / 255.0
	g = float64((argb>>8)&0xFF) / 255.0
	b = float64(argb&0xFF) / 255.0
	return
}

// argbToHex converts a packed ARGB int32 to an SVG hex color and a
// normalized alpha in [0,1].
func argbToHex(argb int32) (hex string, alpha float64) {
	a := (argb >> 24) & 0xFF
	r := (argb >> 16) & 0xFF
	g := (argb >> 8) & 0xFF
	b := argb & 0xFF
	return fmt.Sprintf("#%02x%02x%02x", r, g, b), float64(a) / 255.0
}

// opacityAttr renders an SVG opacity attribute (with leading space), or ""
// when the value is effectively opaque.
func opacityAttr(name string, alpha float64) string {
	if alpha >= 0.999 {
		return ""
	}
	return fmt.Sprintf(" %s=\"%s\"", name, fmtNum(alpha, 3))
}
