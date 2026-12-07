# chordgo

`chordgo` is an early Go implementation of a subset of the ChordPro lead-sheet
format. It reads a ChordPro text file and writes either a plain-text or
print-ready HTML rendering.

## Usage

```text
go run ./cmd/chordgo [-format text|html] [-o output] [input.cho|-]
```

With no input file, or with `-` as the input path, `chordgo` reads standard
input. Supported syntax currently includes inline chords such as `[Am]`,
metadata directives such as `{title: Song}` and `{artist: Name}`, chorus and
verse section markers, and comments. Plain text is the default output format.
Use `-format html` for a self-contained HTML document with print styles; the
browser measures lyric positions using the selected proportional font and
places chord labels above them. Unknown directives are preserved in both
outputs. PDF, configuration, transposition, and the broader ChordPro feature
set are not implemented yet.

This project is an independent Go implementation and does not include code
from the Perl reference implementation at
https://github.com/ChordPro/chordpro.
