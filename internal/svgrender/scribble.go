package svgrender

import (
	"fmt"

	"github.com/jdkruzr/booxnotetosvg/internal/booxnote"
)

func renderScribble(b *svgBuilder, s *booxnote.Shape, style StrokeStyle) {
	if len(s.Points) < 2 {
		return // skip shapes with empty/insufficient point data
	}

	pts := prepPoints(s)
	ps := getPenStyle(s.ShapeType)
	hex, alpha := argbToHex(s.Color)
	alpha *= ps.AlphaMultiplier

	switch style {
	case StrokeSegments:
		renderSegments(b, s, pts, ps, hex, alpha)
	case StrokeMonoline:
		renderMonoline(b, pts, hex, alpha)
	default:
		renderEnvelope(b, pts, hex, alpha)
	}
}

// renderSegments is the literal port of the raster renderer: one line per
// point pair, width from the pair's averaged pressure. Translucent inks
// double-darken where round caps overlap — the raster output has the same
// artifact.
func renderSegments(b *svgBuilder, s *booxnote.Shape, pts []inkPoint, ps penStyle, hex string, alpha float64) {
	thickness := float64(s.Thickness)

	b.raw(fmt.Sprintf("  <g fill=\"none\" stroke=\"%s\"%s stroke-linecap=\"round\">\n", hex, opacityAttr("stroke-opacity", alpha)))
	for i := 0; i < len(pts)-1; i++ {
		p0, p1 := pts[i], pts[i+1]
		width := pressureToWidth((p0.pressure+p1.pressure)/2.0, thickness, ps)
		b.raw(fmt.Sprintf("    <line x1=\"%s\" y1=\"%s\" x2=\"%s\" y2=\"%s\" stroke-width=\"%s\"/>\n",
			b.num(p0.x), b.num(p0.y), b.num(p1.x), b.num(p1.y), b.num(width)))
	}
	b.raw("  </g>\n")
}

// renderMonoline emits one polyline per stroke at the mean per-point width.
// Pressure variation is intentionally flattened.
func renderMonoline(b *svgBuilder, pts []inkPoint, hex string, alpha float64) {
	var sum float64
	for _, p := range pts {
		sum += p.w
	}
	mean := sum / float64(len(pts))

	b.raw("  <polyline points=\"")
	for i, p := range pts {
		if i > 0 {
			b.raw(" ")
		}
		b.raw(b.num(p.x) + "," + b.num(p.y))
	}
	b.raw(fmt.Sprintf("\" fill=\"none\" stroke=\"%s\"%s stroke-width=\"%s\" stroke-linecap=\"round\" stroke-linejoin=\"round\"/>\n",
		hex, opacityAttr("stroke-opacity", alpha), b.num(mean)))
}
