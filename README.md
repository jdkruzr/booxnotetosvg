# boox2svg

Converts Onyx Boox `.note` files to SVG (or gzipped `.svgz`) vector images, one file per page. Handwriting keeps its pressure-driven variable stroke width — the output is real vector ink, not a raster trace.

The `.note` parser is a copy of [UltraBridge](https://github.com/jdkruzr/ultrabridge)'s `internal/booxnote` package; the rendering semantics (pen styles, pressure curve, shape types, transforms) match UltraBridge's raster renderer, so output should look like UB's JPEG previews — just infinitely scalable.

## Usage

```
boox2svg [flags] file.note [file2.note ...]

  -o, --out DIR        output directory (default ".")
  --svgz               emit gzip-compressed .svgz instead of .svg
  --stroke-style MODE  envelope (default) | segments | monoline
  --pages RANGE        pages to convert, e.g. "1,3-5" (1-based; default all)
  --precision N        coordinate decimal places (default 2)
  -v                   verbose logging
  --version            print version and exit
```

Output lands in `{out}/{note name}/page_NNN.svg`, one directory per input note.

## Stroke styles

- **envelope** (default) — each stroke becomes a single filled outline path whose width varies with pen pressure. Best-looking, compact, and clean to edit in Inkscape.
- **segments** — a literal port of UltraBridge's raster renderer: one `<line>` per point pair with per-segment width. Pixel-faithful to UB's JPEGs, but files are ~3–5× larger.
- **monoline** — one `<polyline>` per stroke at its average width. Smallest files; pressure variation is flattened.

## What gets rendered

- Scribble pens: pencil, gel, fountain, brush, marker (translucent), neo brush, charcoal, square pen, calligraphy.
- Geometric shapes: circle, rectangle, line, triangle, arrow (others fall back to a bounding-box outline).
- Text/image/audio shapes are skipped, matching UltraBridge.
- Notebooks created on-device but never drawn in are skipped with a notice.

## Known approximations

- Calligraphy pens are angle-sensitive on the device; here (as in UB's raster renderer) they're approximated by pressure only.
- Charcoal and pencil textures render as flat ink.
- Very sharp hairpin turns in envelope mode can show small outline lumps; use `--stroke-style segments` if one bothers you.

## Install

Grab a prebuilt binary for Linux, macOS, or Windows from the [releases page](https://github.com/jdkruzr/booxnotetosvg/releases), or:

```
go install github.com/jdkruzr/booxnotetosvg@latest
```

(the installed binary is named `booxnotetosvg`; rename it to `boox2svg` if you like the shorter name.)

## Build

```
go build .
go test ./...
```

Pure Go, single dependency (`google.golang.org/protobuf`).

## License

Apache License 2.0 — see [LICENSE](LICENSE).
