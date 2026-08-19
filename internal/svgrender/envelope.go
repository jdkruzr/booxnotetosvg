package svgrender

import (
	"fmt"
	"math"
	"strings"
)

// renderEnvelope emits a stroke as a single filled variable-width outline
// path (the default, pressure-preserving mode). A stroke that collapses to a
// single distinct point becomes a filled dot.
func renderEnvelope(b *svgBuilder, pts []inkPoint, hex string, alpha float64) {
	d, dot := envelopePathD(pts, b.prec)
	if dot != nil {
		b.raw(fmt.Sprintf("  <circle cx=\"%s\" cy=\"%s\" r=\"%s\" fill=\"%s\"%s/>\n",
			b.num(dot.x), b.num(dot.y), b.num(dot.w/2), hex, opacityAttr("fill-opacity", alpha)))
		return
	}
	b.raw(fmt.Sprintf("  <path d=\"%s\" fill=\"%s\"%s fill-rule=\"nonzero\"/>\n",
		d, hex, opacityAttr("fill-opacity", alpha)))
}

// envelopePathD builds the outline path data for a variable-width stroke:
// down the left offset rail, a semicircular arc end cap, back up the right
// rail, an arc start cap, close. Returns dot != nil (and an empty d) when the
// stroke has fewer than two distinct points.
func envelopePathD(pts []inkPoint, prec int) (string, *inkPoint) {
	const eps = 1e-6

	// Dedup coincident consecutive points, keeping the widest sample.
	ded := make([]inkPoint, 0, len(pts))
	for _, p := range pts {
		if n := len(ded); n > 0 && math.Abs(p.x-ded[n-1].x) < eps && math.Abs(p.y-ded[n-1].y) < eps {
			if p.w > ded[n-1].w {
				ded[n-1].w = p.w
			}
			continue
		}
		ded = append(ded, p)
	}
	if len(ded) < 2 {
		dot := ded[0]
		return "", &dot
	}

	n := len(ded)

	// Unit tangents: central difference at interior points, one-sided at the
	// ends. A central difference can only vanish on an exact double-back
	// (P[i+1] == P[i-1]); fall back to the forward difference there, which is
	// nonzero after dedup.
	tx := make([]float64, n)
	ty := make([]float64, n)
	for i := 0; i < n; i++ {
		var dx, dy float64
		switch {
		case i == 0:
			dx, dy = ded[1].x-ded[0].x, ded[1].y-ded[0].y
		case i == n-1:
			dx, dy = ded[n-1].x-ded[n-2].x, ded[n-1].y-ded[n-2].y
		default:
			dx, dy = ded[i+1].x-ded[i-1].x, ded[i+1].y-ded[i-1].y
			if math.Hypot(dx, dy) < eps {
				dx, dy = ded[i+1].x-ded[i].x, ded[i+1].y-ded[i].y
			}
		}
		l := math.Hypot(dx, dy)
		tx[i], ty[i] = dx/l, dy/l
	}

	num := func(f float64) string { return fmtNum(f, prec) }
	var sb strings.Builder

	// Left rail: P[i] + normal[i] * w[i]/2, where normal = tangent rotated 90°.
	for i := 0; i < n; i++ {
		nx, ny := -ty[i], tx[i]
		lx := ded[i].x + nx*ded[i].w/2
		ly := ded[i].y + ny*ded[i].w/2
		if i == 0 {
			sb.WriteString("M " + num(lx) + "," + num(ly))
		} else {
			sb.WriteString(" L " + num(lx) + "," + num(ly))
		}
	}

	// End cap: semicircle from the left rail end to the right rail end,
	// bulging forward along the tangent (sweep=0 with this normal convention).
	endR := ded[n-1].w / 2
	erx := ded[n-1].x - (-ty[n-1])*endR
	ery := ded[n-1].y - tx[n-1]*endR
	sb.WriteString(fmt.Sprintf(" A %s,%s 0 0 0 %s,%s", num(endR), num(endR), num(erx), num(ery)))

	// Right rail, reversed: P[i] - normal[i] * w[i]/2.
	for i := n - 2; i >= 0; i-- {
		nx, ny := -ty[i], tx[i]
		rx := ded[i].x - nx*ded[i].w/2
		ry := ded[i].y - ny*ded[i].w/2
		sb.WriteString(" L " + num(rx) + "," + num(ry))
	}

	// Start cap: semicircle back to the path start (the left rail origin),
	// bulging backward, then close.
	startR := ded[0].w / 2
	slx := ded[0].x + (-ty[0])*startR
	sly := ded[0].y + tx[0]*startR
	sb.WriteString(fmt.Sprintf(" A %s,%s 0 0 0 %s,%s Z", num(startR), num(startR), num(slx), num(sly)))

	return sb.String(), nil
}
