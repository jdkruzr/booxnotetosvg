package svgrender

import (
	"fmt"
	"io"
	"math"

	"github.com/jdkruzr/booxnotetosvg/internal/booxnote"
)

// StrokeStyle selects how pressure-sensitive scribbles are emitted.
type StrokeStyle string

const (
	// StrokeEnvelope emits one filled variable-width outline path per stroke.
	StrokeEnvelope StrokeStyle = "envelope"
	// StrokeSegments emits one <line> per point pair with per-segment width
	// (a literal port of the raster renderer).
	StrokeSegments StrokeStyle = "segments"
	// StrokeMonoline emits one <polyline> per stroke at its mean width.
	StrokeMonoline StrokeStyle = "monoline"
)

// ValidStrokeStyle reports whether s names a supported stroke style.
func ValidStrokeStyle(s StrokeStyle) bool {
	switch s {
	case StrokeEnvelope, StrokeSegments, StrokeMonoline:
		return true
	}
	return false
}

// Options controls SVG output.
type Options struct {
	StrokeStyle StrokeStyle                      // default StrokeEnvelope
	Precision   int                              // coordinate decimals, default 2
	Logf        func(format string, args ...any) // optional verbose logger
}

// Scribble shape types that contain stroke data (same set as the raster renderer).
var scribbleTypes = map[int32]bool{
	2: true, 3: true, 4: true, 5: true, 15: true,
	21: true, 22: true, 47: true, 60: true, 61: true,
}

// Geometric shape types rendered from bounding rect.
var geometricTypes = map[int32]bool{
	0: true, 1: true, 7: true, 8: true, 17: true,
	28: true, 31: true, 39: true,
}

// RenderPage renders a parsed Boox page as a standalone SVG document written to w.
func RenderPage(w io.Writer, page *booxnote.Page, opts Options) error {
	if opts.StrokeStyle == "" {
		opts.StrokeStyle = StrokeEnvelope
	}
	if !ValidStrokeStyle(opts.StrokeStyle) {
		return fmt.Errorf("unknown stroke style %q", opts.StrokeStyle)
	}
	if opts.Precision <= 0 {
		opts.Precision = 2
	}

	pw := int(page.Width)
	ph := int(page.Height)
	if pw <= 0 || ph <= 0 {
		pw, ph = 1860, 2480 // fallback default, matching the raster renderer
	}

	b := newSVGBuilder(opts.Precision)
	b.raw("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.raw(fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", pw, ph, pw, ph))
	b.raw("  <rect width=\"100%\" height=\"100%\" fill=\"#ffffff\"/>\n")

	for _, s := range page.Shapes { // parser pre-sorts by ZOrder
		switch {
		case scribbleTypes[s.ShapeType]:
			renderScribble(b, s, opts.StrokeStyle)
		case geometricTypes[s.ShapeType]:
			renderGeometric(b, s)
		default:
			if opts.Logf != nil {
				opts.Logf("skipping shape %s: unsupported type %d", s.UniqueID, s.ShapeType)
			}
		}
	}

	b.raw("</svg>\n")
	_, err := io.WriteString(w, b.String())
	return err
}

// inkPoint is a transformed stroke sample with its pressure-derived width.
type inkPoint struct {
	x, y     float64
	pressure float64
	w        float64
}

// prepPoints transforms a scribble's points through its matrix and computes
// per-point widths from pressure.
func prepPoints(s *booxnote.Shape) []inkPoint {
	mat := parseMatrix(s.MatrixValues)
	ps := getPenStyle(s.ShapeType)
	thickness := float64(s.Thickness)

	pts := make([]inkPoint, len(s.Points))
	for i, p := range s.Points {
		x, y := tp(mat, float64(p.X), float64(p.Y))
		pts[i] = inkPoint{
			x:        x,
			y:        y,
			pressure: float64(p.Pressure),
			w:        pressureToWidth(float64(p.Pressure), thickness, ps),
		}
	}
	return pts
}

// pressureToWidth maps pressure (0-4095 typical EMR range) to width, modulated
// by pen type. Byte-for-byte port of the raster renderer's formula.
func pressureToWidth(pressure, thickness float64, ps penStyle) float64 {
	normalized := math.Min(pressure/4095.0, 1.0)
	curved := math.Pow(normalized, ps.PressureExponent)
	width := ps.MinWidthFactor*thickness + curved*(ps.MaxWidthFactor-ps.MinWidthFactor)*thickness
	return math.Max(width, 0.5) // minimum visible width
}
