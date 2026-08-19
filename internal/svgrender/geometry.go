package svgrender

import (
	"fmt"
	"math"
	"strings"

	"github.com/jdkruzr/booxnotetosvg/internal/booxnote"
)

// renderGeometric ports the raster renderer's bounding-rect shapes. Anchor
// points are transformed in Go (same approximations as raster, including the
// ellipse's transformed-edge-point radii).
func renderGeometric(b *svgBuilder, s *booxnote.Shape) {
	if s.BoundingRect == nil {
		return // no geometry data
	}

	mat := parseMatrix(s.MatrixValues)
	hex, alpha := argbToHex(s.Color)

	br := s.BoundingRect
	x := br.Left
	y := br.Top
	w := br.Right - br.Left
	h := br.Bottom - br.Top

	// Open shapes (lines, arrows) take fill="none"; closed shapes honor
	// FillColor like the raster FillPreserve+Stroke sequence (SVG paints
	// fill, then stroke, natively).
	fill := "none"
	fillOp := ""
	if s.FillColor != 0 {
		fhex, fa := argbToHex(s.FillColor)
		fill = fhex
		fillOp = opacityAttr("fill-opacity", fa)
	}
	strokeAttrs := fmt.Sprintf(" stroke=\"%s\"%s stroke-width=\"%s\" stroke-linecap=\"round\"",
		hex, opacityAttr("stroke-opacity", alpha), b.num(float64(s.Thickness)))
	closedAttrs := fmt.Sprintf(" fill=\"%s\"%s%s", fill, fillOp, strokeAttrs)
	openAttrs := " fill=\"none\"" + strokeAttrs

	num := func(f float64) string { return fmtNum(f, b.prec) }
	pt := func(px, py float64) string {
		tx, tyv := tp(mat, px, py)
		return num(tx) + "," + num(tyv)
	}

	switch s.ShapeType {
	case 0: // Circle — transform center and radii endpoints (raster approximation)
		cx, cy := tp(mat, x+w/2, y+h/2)
		rx1, _ := tp(mat, x+w, y+h/2)
		_, ry1 := tp(mat, x+w/2, y+h)
		b.raw(fmt.Sprintf("  <ellipse cx=\"%s\" cy=\"%s\" rx=\"%s\" ry=\"%s\"%s/>\n",
			num(cx), num(cy), num(math.Abs(rx1-cx)), num(math.Abs(ry1-cy)), closedAttrs))
	case 7: // Line
		b.raw(fmt.Sprintf("  <path d=\"M %s L %s\"%s/>\n", pt(br.Left, br.Top), pt(br.Right, br.Bottom), openAttrs))
	case 8: // Triangle
		b.raw(fmt.Sprintf("  <path d=\"M %s L %s L %s Z\"%s/>\n",
			pt(x+w/2, y), pt(x, y+h), pt(x+w, y+h), closedAttrs))
	case 28: // Arrow line
		ax0, ay0 := tp(mat, br.Left, br.Top)
		ax1, ay1 := tp(mat, br.Right, br.Bottom)
		angle := math.Atan2(ay1-ay0, ax1-ax0)
		headLen := math.Min(15, w/4)
		var d strings.Builder
		d.WriteString(fmt.Sprintf("M %s,%s L %s,%s", num(ax0), num(ay0), num(ax1), num(ay1)))
		for _, da := range []float64{-math.Pi / 6, math.Pi / 6} {
			d.WriteString(fmt.Sprintf(" M %s,%s L %s,%s",
				num(ax1), num(ay1),
				num(ax1-headLen*math.Cos(angle+da)), num(ay1-headLen*math.Sin(angle+da))))
		}
		b.raw(fmt.Sprintf("  <path d=\"%s\"%s/>\n", d.String(), openAttrs))
	default: // Rectangle (1) and fallback: bounding rect outline from transformed corners
		b.raw(fmt.Sprintf("  <path d=\"M %s L %s L %s L %s Z\"%s/>\n",
			pt(x, y), pt(x+w, y), pt(x+w, y+h), pt(x, y+h), closedAttrs))
	}
}
