package main

import (
	"bytes"
	"compress/gzip"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/jdkruzr/booxnotetosvg/internal/booxnote"
	pb "github.com/jdkruzr/booxnotetosvg/internal/booxnote/proto"
	"github.com/jdkruzr/booxnotetosvg/internal/booxnote/testutil"
	"github.com/jdkruzr/booxnotetosvg/internal/svgrender"
)

func buildNote(t *testing.T, dir string) string {
	t.Helper()
	return testutil.BuildTestNoteFile(t, dir, testutil.TestNoteOpts{
		NoteID: "e2e-note",
		Title:  "E2E",
		Pages: []*testutil.TestPage{
			{
				PageID: "page-1",
				Width:  1404,
				Height: 1872,
				Shapes: []*pb.ShapeInfoProto{
					{UniqueId: "s1", ShapeType: 3, Color: -16777216, Thickness: 2},
				},
				Points: map[string][]booxnote.TinyPoint{
					"s1": {
						{X: 100, Y: 100, Pressure: 1500, Time: 0},
						{X: 150, Y: 120, Pressure: 2500, Time: 1},
						{X: 200, Y: 110, Pressure: 3500, Time: 2},
					},
				},
			},
			{
				PageID: "page-2",
				Width:  1404,
				Height: 1872,
				Shapes: []*pb.ShapeInfoProto{
					{UniqueId: "s2", ShapeType: 3, Color: -65536, Thickness: 1},
				},
				Points: map[string][]booxnote.TinyPoint{
					"s2": {
						{X: 10, Y: 10, Pressure: 2000, Time: 0},
						{X: 20, Y: 20, Pressure: 2000, Time: 1},
					},
				},
			},
		},
	})
}

func TestConvertFileEndToEnd(t *testing.T) {
	tmp := t.TempDir()
	notePath := buildNote(t, tmp)

	outDir := filepath.Join(tmp, "out")
	cfg := config{outDir: outDir, strokeStyle: svgrender.StrokeEnvelope, precision: 2}
	if err := convertFile(notePath, cfg, io.Discard); err != nil {
		t.Fatalf("convertFile: %v", err)
	}

	base := strings.TrimSuffix(filepath.Base(notePath), filepath.Ext(notePath))
	for _, name := range []string{"page_001.svg", "page_002.svg"} {
		p := filepath.Join(outDir, base, name)
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("expected output %s: %v", p, err)
		}
		var v struct{}
		if err := xml.Unmarshal(data, &v); err != nil {
			t.Errorf("%s: not well-formed XML: %v", name, err)
		}
		if !strings.Contains(string(data), "<path") {
			t.Errorf("%s: no stroke path in output", name)
		}
	}
}

func TestConvertFileSVGZ(t *testing.T) {
	tmp := t.TempDir()
	notePath := buildNote(t, tmp)
	base := strings.TrimSuffix(filepath.Base(notePath), filepath.Ext(notePath))

	plainDir := filepath.Join(tmp, "plain")
	gzDir := filepath.Join(tmp, "gz")
	for _, cfg := range []config{
		{outDir: plainDir, strokeStyle: svgrender.StrokeEnvelope, precision: 2},
		{outDir: gzDir, strokeStyle: svgrender.StrokeEnvelope, precision: 2, svgz: true},
	} {
		if err := convertFile(notePath, cfg, io.Discard); err != nil {
			t.Fatalf("convertFile: %v", err)
		}
	}

	plain, err := os.ReadFile(filepath.Join(plainDir, base, "page_001.svg"))
	if err != nil {
		t.Fatal(err)
	}
	gzData, err := os.ReadFile(filepath.Join(gzDir, base, "page_001.svgz"))
	if err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(gzData))
	if err != nil {
		t.Fatalf("svgz is not valid gzip: %v", err)
	}
	unzipped, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(plain, unzipped) {
		t.Error("svgz does not gunzip to the identical .svg bytes")
	}
}

func TestConvertFilePageSelection(t *testing.T) {
	tmp := t.TempDir()
	notePath := buildNote(t, tmp)
	base := strings.TrimSuffix(filepath.Base(notePath), filepath.Ext(notePath))

	outDir := filepath.Join(tmp, "out")
	cfg := config{outDir: outDir, strokeStyle: svgrender.StrokeEnvelope, precision: 2, pages: map[int]bool{2: true}}
	if err := convertFile(notePath, cfg, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(outDir, base, "page_001.svg")); !os.IsNotExist(err) {
		t.Error("page 1 should not have been written")
	}
	if _, err := os.Stat(filepath.Join(outDir, base, "page_002.svg")); err != nil {
		t.Errorf("page 2 missing: %v", err)
	}
}

func TestParsePages(t *testing.T) {
	got, err := parsePages("1,3-5")
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]bool{1: true, 3: true, 4: true, 5: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parsePages(1,3-5) = %v, want %v", got, want)
	}

	if got, err := parsePages(""); got != nil || err != nil {
		t.Errorf("empty spec: got (%v, %v), want (nil, nil)", got, err)
	}

	for _, bad := range []string{"0", "-1", "abc", "5-3", "1,,2", "2-"} {
		if _, err := parsePages(bad); err == nil {
			t.Errorf("parsePages(%q): expected error", bad)
		}
	}
}

func TestRunUsageAndFlags(t *testing.T) {
	var errBuf bytes.Buffer
	if code := run(nil, &errBuf); code != 2 {
		t.Errorf("no args: exit %d, want 2", code)
	}
	errBuf.Reset()
	if code := run([]string{"--stroke-style", "wiggly", "x.note"}, &errBuf); code != 2 {
		t.Errorf("bad style: exit %d, want 2", code)
	}
	errBuf.Reset()
	if code := run([]string{"/nonexistent/file.note"}, &errBuf); code != 1 {
		t.Errorf("missing file: exit %d, want 1", code)
	}
}
