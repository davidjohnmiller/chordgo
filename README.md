# chordgo

`chordgo` is an early Go implementation of a subset of the ChordPro lead-sheet
format. It reads a ChordPro text file and writes either a plain-text or
print-ready HTML rendering.

## Usage

```text
go run ./cmd/chordgo [-format text|html] [-o output] [input.cho|-]
go run ./cmd/chordgo -fix [-o output] [input.cho|-]
go run ./cmd/chordgo -serve [-addr 127.0.0.1:8080]
```

With no input file, or with `-` as the input path, `chordgo` reads standard
input. Supported syntax currently includes inline chords such as `[Am]`,
metadata directives such as `{title: Song}` and `{artist: Name}`, chorus and
verse section markers, and comments. Plain text is the default output format.
Use `-format html` for a self-contained HTML document with print styles; the
header groups the title, credits, and key/tempo/capo metadata into fixed rows,
and copyright metadata appears after the song. The browser measures lyric
positions using the selected proportional font and places chord labels above
them. Unknown directives are preserved in both outputs. PDF, configuration,
transposition, and the broader ChordPro feature set are not implemented yet.

Use `-fix` to convert standalone `Intro`, `Verse [number]`, `Pre-Chorus
[number]`, `Half-Chorus`, `Chorus`, and `Tag` headings into section start/end
directives. The live editor has a matching button.

Use `-serve` to start a local editor with an HTMX live formatted preview,
without an iframe. It listens on `127.0.0.1:8080` by default; open the printed
URL in a browser. The editor loads HTMX from unpkg, so a browser internet
connection is required. Use `-addr` to select another listen address.
