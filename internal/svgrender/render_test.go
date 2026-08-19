package svgrender

import (
	"bytes"
	"encoding/xml"
	"strings"
	"testing"

	"github.com/jdkruzr/booxnotetosvg/internal/booxnote"
)

func testPage() *booxnote.Page {
	stroke := func(shapeType int32, xs ...float32) *booxnote.Shape {
		s := &booxnote.Shape{
			UniqueID:  "s",
			ShapeType: shapeType,
			Color:     -16777216, // opaque black
			Thickness: 2,
		}
		for i := 0; i < len(xs); i += 2 {
			s.Points = append(s.Points, booxnote.TinyPoint{X: xs[i], Y: xs[i+1], Pressure: 2000})
		}
		return s
	}
	return &booxnote.Page{
		PageID: "p1",
		Width:  100,
		Height: 200,
		Shapes: []*booxnote.Shape{
			stroke(3, 10, 10, 20, 10, 30, 15),  // gel pen, 3 points
			stroke(15, 40, 40, 50, 40, 60, 45), // marker (translucent)
			{ // rectangle
				UniqueID:     "rect",
				ShapeType:    1,
				Color:        -65536, // opaque red
				Thickness:    3,
				BoundingRect: &booxnote.Rect{Left: 5, Top: 5, Right: 25, Bottom: 15},
			},
			{UniqueID: "text", ShapeType: 12, Text: "hello"}, // unsupported → skipped
		},
	}
}

func render(t *testing.T, style StrokeStyle) string {
	t.Helper()
	var buf bytes.Buffer
	if err := RenderPage(&buf, testPage(), Options{StrokeStyle: style}); err != nil {
		t.Fatalf("RenderPage(%s): %v", style, err)
	}
	return buf.String()
}

func TestRenderPageStructure(t *testing.T) {
	for _, style := range []StrokeStyle{StrokeEnvelope, StrokeSegments, StrokeMonoline} {
		out := render(t, style)

		if !strings.Contains(out, `viewBox="0 0 100 200"`) {
			t.Errorf("%s: missing viewBox: %s", style, out)
		}
		if !strings.Contains(out, `<rect width="100%" height="100%" fill="#ffffff"/>`) {
			t.Errorf("%s: missing background rect", style)
		}
		if strings.Contains(out, "transform=") {
			t.Errorf("%s: transform attribute must never be emitted", style)
		}
		if strings.Contains(out, "NaN") {
			t.Errorf("%s: output contains NaN", style)
		}
		// Marker (type 15) opacity: 1.0 color alpha × 0.4 AlphaMultiplier.
		if !strings.Contains(out, `opacity="0.4"`) {
			t.Errorf("%s: marker translucency lost", style)
		}
		// Rectangle present with its stroke color and thickness.
		if !strings.Contains(out, `stroke="#ff0000"`) || !strings.Contains(out, `stroke-width="3"`) {
			t.Errorf("%s: geometric rect missing", style)
		}
		// Unsupported text shape skipped.
		if strings.Contains(out, "hello") {
			t.Errorf("%s: text shape should be skipped", style)
		}
		// Well-formed XML.
		var v struct{}
		if err := xml.Unmarshal([]byte(out), &v); err != nil {
			t.Errorf("%s: output is not well-formed XML: %v", style, err)
		}
	}
}

func TestRenderPageElementCounts(t *testing.T) {
	// 2 scribbles of 3 points each + 1 rect + background.
	out := render(t, StrokeEnvelope)
	if got := strings.Count(out, "<path"); got != 3 { // 2 envelopes + 1 rect path
		t.Errorf("envelope: %d <path> elements, want 3\n%s", got, out)
	}

	out = render(t, StrokeSegments)
	if got := strings.Count(out, "<line"); got != 4 { // 2 segments per 3-point stroke
		t.Errorf("segments: %d <line> elements, want 4", got)
	}

	out = render(t, StrokeMonoline)
	if got := strings.Count(out, "<polyline"); got != 2 {
		t.Errorf("monoline: %d <polyline> elements, want 2", got)
	}
}

func TestRenderPageFallbackDimensions(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderPage(&buf, &booxnote.Page{PageID: "p"}, Options{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `viewBox="0 0 1860 2480"`) {
		t.Errorf("zero-dim page should fall back to 1860x2480: %s", buf.String())
	}
}

func TestRenderPageRejectsUnknownStyle(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderPage(&buf, testPage(), Options{StrokeStyle: "wiggly"}); err == nil {
		t.Error("expected error for unknown stroke style")
	}
}

func TestRenderScribbleAppliesMatrix(t *testing.T) {
	// Translation by (100, 50): output coordinates must reflect it with no
	// transform attribute.
	page := &booxnote.Page{
		Width: 500, Height: 500,
		Shapes: []*booxnote.Shape{{
			UniqueID:     "m",
			ShapeType:    3,
			Color:        -16777216,
			Thickness:    2,
			MatrixValues: []float64{1, 0, 100, 0, 1, 50, 0, 0, 1},
			Points: []booxnote.TinyPoint{
				{X: 0, Y: 0, Pressure: 4095},
				{X: 10, Y: 0, Pressure: 4095},
			},
		}},
	}
	var buf bytes.Buffer
	if err := RenderPage(&buf, page, Options{StrokeStyle: StrokeMonoline}); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, `points="100,50 110,50"`) {
		t.Errorf("matrix not applied to points: %s", out)
	}
	if strings.Contains(out, "transform=") {
		t.Error("transform attribute must not be emitted")
	}
}
