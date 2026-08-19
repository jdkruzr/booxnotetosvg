// boox2svg converts Onyx Boox .note files to SVG (or gzipped .svgz) vector
// files, one file per page.
package main

import (
	"compress/gzip"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/jdkruzr/booxnotetosvg/internal/booxnote"
	"github.com/jdkruzr/booxnotetosvg/internal/svgrender"
)

// version is stamped at build time with -ldflags "-X main.version=vX.Y.Z";
// otherwise it falls back to the VCS info Go embeds in the binary.
var version = ""

func versionString() string {
	if version != "" {
		return version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	if info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" {
			if len(s.Value) > 12 {
				return "dev-" + s.Value[:12]
			}
			return "dev-" + s.Value
		}
	}
	return "dev"
}

type config struct {
	outDir      string
	svgz        bool
	strokeStyle svgrender.StrokeStyle
	pages       map[int]bool // nil = all pages (1-based)
	precision   int
	verbose     bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, errw io.Writer) int {
	fs := flag.NewFlagSet("boox2svg", flag.ContinueOnError)
	fs.SetOutput(errw)

	var (
		outDir      string
		svgz        bool
		strokeStyle string
		pagesSpec   string
		precision   int
		verbose     bool
		showVersion bool
	)
	fs.StringVar(&outDir, "o", ".", "output directory")
	fs.StringVar(&outDir, "out", ".", "output directory")
	fs.BoolVar(&svgz, "svgz", false, "emit gzip-compressed .svgz instead of .svg")
	fs.StringVar(&strokeStyle, "stroke-style", string(svgrender.StrokeEnvelope), "stroke rendering: envelope | segments | monoline")
	fs.StringVar(&pagesSpec, "pages", "", "pages to convert, e.g. \"1,3-5\" (1-based; default all)")
	fs.IntVar(&precision, "precision", 2, "coordinate decimal places")
	fs.BoolVar(&verbose, "v", false, "verbose logging")
	fs.BoolVar(&showVersion, "version", false, "print version and exit")
	fs.Usage = func() {
		fmt.Fprintf(errw, "usage: boox2svg [flags] file.note [file2.note ...]\n\n")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if showVersion {
		fmt.Fprintf(errw, "boox2svg %s\n", versionString())
		return 0
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return 2
	}
	if !svgrender.ValidStrokeStyle(svgrender.StrokeStyle(strokeStyle)) {
		fmt.Fprintf(errw, "error: unknown stroke style %q (want envelope, segments, or monoline)\n", strokeStyle)
		return 2
	}
	pages, err := parsePages(pagesSpec)
	if err != nil {
		fmt.Fprintf(errw, "error: invalid --pages %q: %v\n", pagesSpec, err)
		return 2
	}

	cfg := config{
		outDir:      outDir,
		svgz:        svgz,
		strokeStyle: svgrender.StrokeStyle(strokeStyle),
		pages:       pages,
		precision:   precision,
		verbose:     verbose,
	}

	failed := false
	for _, path := range fs.Args() {
		if err := convertFile(path, cfg, errw); err != nil {
			if errors.Is(err, booxnote.ErrEmptyNotebook) {
				fmt.Fprintf(errw, "skipping %s: empty notebook (no page data)\n", path)
				continue
			}
			fmt.Fprintf(errw, "error: %s: %v\n", path, err)
			failed = true
		}
	}
	if failed {
		return 1
	}
	return 0
}

// convertFile parses one .note file and writes one SVG (or SVGZ) per selected page.
func convertFile(path string, cfg config, errw io.Writer) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	st, err := f.Stat()
	if err != nil {
		return err
	}

	note, err := booxnote.Open(f, st.Size())
	if err != nil {
		return err
	}

	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	dir := filepath.Join(cfg.outDir, base)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	pad := len(strconv.Itoa(len(note.Pages)))
	if pad < 3 {
		pad = 3
	}
	ext := ".svg"
	if cfg.svgz {
		ext = ".svgz"
	}

	opts := svgrender.Options{
		StrokeStyle: cfg.strokeStyle,
		Precision:   cfg.precision,
	}
	if cfg.verbose {
		opts.Logf = func(format string, args ...any) {
			fmt.Fprintf(errw, "%s: "+format+"\n", append([]any{path}, args...)...)
		}
	}

	for i, page := range note.Pages {
		pageNum := i + 1
		if cfg.pages != nil && !cfg.pages[pageNum] {
			continue
		}
		outPath := filepath.Join(dir, fmt.Sprintf("page_%0*d%s", pad, pageNum, ext))
		if err := writePage(outPath, page, opts, cfg.svgz); err != nil {
			return fmt.Errorf("page %d: %w", pageNum, err)
		}
		if cfg.verbose {
			fmt.Fprintf(errw, "%s: wrote %s\n", path, outPath)
		}
	}
	return nil
}

func writePage(outPath string, page *booxnote.Page, opts svgrender.Options, compress bool) error {
	out, err := os.Create(outPath)
	if err != nil {
		return err
	}

	var w io.Writer = out
	var gz *gzip.Writer
	if compress {
		gz = gzip.NewWriter(out)
		w = gz
	}

	renderErr := svgrender.RenderPage(w, page, opts)
	if gz != nil {
		if err := gz.Close(); err != nil && renderErr == nil {
			renderErr = err
		}
	}
	if err := out.Close(); err != nil && renderErr == nil {
		renderErr = err
	}
	return renderErr
}

// parsePages parses a 1-based page selection like "1,3-5" into a set.
// Empty spec returns nil (all pages).
func parsePages(spec string) (map[int]bool, error) {
	if spec == "" {
		return nil, nil
	}
	set := make(map[int]bool)
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if lo, hi, isRange := strings.Cut(part, "-"); isRange {
			a, err := strconv.Atoi(strings.TrimSpace(lo))
			if err != nil {
				return nil, fmt.Errorf("bad range start %q", lo)
			}
			b, err := strconv.Atoi(strings.TrimSpace(hi))
			if err != nil {
				return nil, fmt.Errorf("bad range end %q", hi)
			}
			if a < 1 || b < a {
				return nil, fmt.Errorf("bad range %q", part)
			}
			for i := a; i <= b; i++ {
				set[i] = true
			}
		} else {
			n, err := strconv.Atoi(part)
			if err != nil || n < 1 {
				return nil, fmt.Errorf("bad page number %q", part)
			}
			set[n] = true
		}
	}
	return set, nil
}
