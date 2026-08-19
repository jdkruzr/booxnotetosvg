package svgrender

import (
	"strconv"
	"strings"
)

// svgBuilder accumulates the SVG document text and carries the coordinate
// precision so every emitter formats numbers consistently.
type svgBuilder struct {
	strings.Builder
	prec int
}

func newSVGBuilder(prec int) *svgBuilder {
	return &svgBuilder{prec: prec}
}

func (b *svgBuilder) raw(s string) {
	b.WriteString(s)
}

func (b *svgBuilder) num(f float64) string {
	return fmtNum(f, b.prec)
}

// fmtNum formats a coordinate with at most prec decimals, trimming trailing
// zeros (and a bare trailing dot) to keep output compact.
func fmtNum(f float64, prec int) string {
	s := strconv.FormatFloat(f, 'f', prec, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	if s == "-0" {
		s = "0"
	}
	return s
}
