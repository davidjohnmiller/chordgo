package chordpro

import (
	"fmt"
	"html"
	"io"
	"strings"
)

const htmlStyles = `<style>
@page { size: A4; margin: 16mm; }
* { box-sizing: border-box; }
body {
  color: #111;
  background: #fff;
  font: 11pt/1.4 Arial, Helvetica, sans-serif;
  margin: 0;
}
.sheet { margin: 0 auto; max-width: 48rem; }
h1 { font-size: 1.7em; line-height: 1.15; margin: 0 0 .15em; }
h2 { font-size: 1.1em; line-height: 1.2; margin: 0 0 .35em; }
.artist, .credits, .metadata { margin: .15em 0; }
.metadata { color: #444; font-size: .9em; }
.title-line { align-items: baseline; display: flex; flex-wrap: wrap; gap: .5em; }
.title-line h1, .title-line h2 { margin: 0; }
.subtitle { color: #444; }
.song-body { margin-top: 1.2em; }
.copyright { font-size: .85em; margin: 1.2em 0 0; text-align: center; }
.staff { break-inside: avoid; page-break-inside: avoid; margin: 0 0 .15em; }
.chord-row {
  align-items: flex-end;
  display: flex;
  font-size: .86em;
  font-weight: 700;
  gap: .75em;
  line-height: 1.1;
  min-height: 1.3em;
  white-space: nowrap;
}
.chord { color: #111; }
.staff.laid-out .chord-row { display: block; position: relative; }
.staff.laid-out .chord { position: absolute; }
.lyric { overflow-wrap: anywhere; white-space: pre-wrap; }
.song-section { break-inside: avoid; page-break-inside: avoid; }
.section { break-after: avoid; page-break-after: avoid; margin: .85em 0 .25em; }
.comment, .directive { margin: .3em 0; }
.comment { font-style: italic; }
.spacer { height: .45em; }
@media screen {
  body { padding: 2rem; }
}
@media print {
  body { font-size: 10.5pt; }
  .sheet { max-width: none; }
  .staff { orphans: 2; widows: 2; }
  .copyright { break-inside: avoid; page-break-inside: avoid; }
  a { color: inherit; text-decoration: none; }
}
</style>`

const htmlLayoutScript = `<script>
(() => {
  const layoutChords = () => {
    for (const staff of document.querySelectorAll(".staff")) {
      const lyric = staff.querySelector(".lyric");
      const row = staff.querySelector(".chord-row");
      if (!lyric || !row) continue;

      const text = lyric.firstChild;
      const lyricRect = lyric.getBoundingClientRect();
      const rowRect = row.getBoundingClientRect();
      const rightByLine = new Map();
      staff.classList.add("laid-out");

      for (const chord of row.querySelectorAll(".chord")) {
        let x = 0;
        let top = 0;
        const offset = Number(chord.dataset.offset);
        if (text && Number.isFinite(offset)) {
          const range = document.createRange();
          range.setStart(text, Math.min(Math.max(offset, 0), text.length));
          range.collapse(true);
          const anchor = range.getBoundingClientRect();
          x = anchor.left - lyricRect.left;
          top = anchor.top - rowRect.top - chord.getBoundingClientRect().height;
        }

        const line = Math.round(top);
        x = Math.max(x, rightByLine.get(line) || 0);
        chord.style.left = x + "px";
        chord.style.top = Math.max(0, top) + "px";
        rightByLine.set(line, x + chord.getBoundingClientRect().width + 6);
      }
    }
  };

  if (!window.chordgoLayoutChords) {
    window.chordgoLayoutChords = layoutChords;
    if (document.fonts) document.fonts.ready.then(layoutChords);
    window.addEventListener("resize", layoutChords);
    window.addEventListener("beforeprint", layoutChords);
  }
  window.chordgoLayoutChords();
})();
</script>`

func RenderHTML(output io.Writer, doc *Document) error {
	var page strings.Builder
	title := documentTitle(doc)
	page.WriteString("<!doctype html>\n<html lang=\"en\">\n<head>\n")
	page.WriteString("<meta charset=\"utf-8\">\n")
	page.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	page.WriteString("<title>")
	page.WriteString(html.EscapeString(title))
	page.WriteString("</title>\n")
	page.WriteString(htmlStyles)
	page.WriteString("\n</head>\n<body>\n<main class=\"sheet\">\n")
	writeHTMLContent(&page, doc)
	page.WriteString("</main>\n")
	page.WriteString(htmlLayoutScript)
	page.WriteString("\n</body>\n</html>\n")
	_, err := io.WriteString(output, page.String())
	return err
}

func RenderHTMLFragment(output io.Writer, doc *Document) error {
	var fragment strings.Builder
	fragment.WriteString("<div class=\"sheet\">\n")
	writeHTMLContent(&fragment, doc)
	fragment.WriteString("</div>\n")
	fragment.WriteString(htmlLayoutScript)
	_, err := io.WriteString(output, fragment.String())
	return err
}

func writeHTMLContent(page *strings.Builder, doc *Document) {
	headerValues := make(map[string][]string)
	for _, element := range doc.Elements {
		if element.Type != DirectiveLine {
			continue
		}
		switch element.Name {
		case "title", "t":
			headerValues["title"] = append(headerValues["title"], element.Value)
		case "subtitle", "st":
			headerValues["subtitle"] = append(headerValues["subtitle"], element.Value)
		case "artist", "composer", "lyricist", "key", "tempo", "capo", "time", "copyright":
			headerValues[element.Name] = append(headerValues[element.Name], element.Value)
		}
	}

	page.WriteString("<header>\n")
	if titles := headerValues["title"]; len(titles) > 0 || len(headerValues["subtitle"]) > 0 {
		page.WriteString("<div class=\"title-line\">\n")
		if len(titles) > 0 {
			fmt.Fprintf(page, "<h1>%s</h1>\n", html.EscapeString(titles[0]))
		}
		if subtitles := headerValues["subtitle"]; len(subtitles) > 0 {
			fmt.Fprintf(page, "<h2 class=\"subtitle\">%s</h2>\n", html.EscapeString(strings.Join(subtitles, " | ")))
		}
		page.WriteString("</div>\n")
	}
	writeHTMLMetadataLine(page, headerValues, []string{"artist", "composer", "lyricist"}, "credits artist")
	writeHTMLMetadataLine(page, headerValues, []string{"key", "tempo", "capo", "time"}, "metadata")
	page.WriteString("</header>\n<section class=\"song-body\">\n")
	sectionOpen := false
	for _, element := range doc.Elements {
		switch element.Type {
		case BlankLine:
			page.WriteString("<div class=\"spacer\" aria-hidden=\"true\"></div>\n")
		case TextLine:
			writeHTMLLine(page, element.Tokens)
		case DirectiveLine:
			if isHTMLHeaderDirective(element.Name) {
				continue
			}
			if isSectionEndDirective(element.Name) {
				if sectionOpen {
					page.WriteString("</div>\n")
					sectionOpen = false
				}
				writeHTMLDirective(page, element)
				continue
			}
			if isSectionStartDirective(element.Name) {
				if sectionOpen {
					page.WriteString("</div>\n")
				}
				page.WriteString("<div class=\"song-section\">\n")
				sectionOpen = true
			}
			writeHTMLDirective(page, element)
		}
	}
	if sectionOpen {
		page.WriteString("</div>\n")
	}
	page.WriteString("</section>\n")
	copyrights := make([]string, 0, len(headerValues["copyright"]))
	for _, value := range headerValues["copyright"] {
		if strings.TrimSpace(value) != "" {
			copyrights = append(copyrights, strings.TrimSpace(value))
		}
	}
	if len(copyrights) > 0 {
		copyright := strings.Join(copyrights, " | ")
		if !strings.HasPrefix(strings.TrimSpace(copyright), "©") {
			copyright = "© " + copyright
		}
		fmt.Fprintf(page, "<footer class=\"copyright\">%s</footer>\n", html.EscapeString(copyright))
	}
}

func isHTMLHeaderDirective(name string) bool {
	if isHeaderDirective(name) {
		return true
	}
	switch name {
	case "composer", "lyricist", "capo", "copyright":
		return true
	default:
		return false
	}
}

func writeHTMLMetadataLine(page *strings.Builder, values map[string][]string, names []string, class string) {
	items := make([]string, 0)
	for _, name := range names {
		for _, value := range values[name] {
			items = append(items, metadataLabel(name)+": "+value)
		}
	}
	if len(items) > 0 {
		fmt.Fprintf(page, "<p class=\"%s\">%s</p>\n", class, html.EscapeString(strings.Join(items, " | ")))
	}
}

func isSectionStartDirective(name string) bool {
	return name == "soc" || name == "sov" || strings.HasPrefix(name, "start_of_")
}

func isSectionEndDirective(name string) bool {
	return name == "eoc" || name == "eov" || name == "ns" ||
		strings.HasPrefix(name, "end_of_") || name == "new_song"
}

func documentTitle(doc *Document) string {
	for _, element := range doc.Elements {
		if element.Type == DirectiveLine && (element.Name == "title" || element.Name == "t") {
			return element.Value
		}
	}
	return "ChordPro"
}

func metadataLabel(name string) string {
	switch name {
	case "key":
		return "Key"
	case "tempo":
		return "Tempo"
	case "time":
		return "Time"
	case "capo":
		return "Capo"
	case "artist":
		return "Artist"
	case "composer":
		return "Composer"
	case "lyricist":
		return "Lyricist"
	default:
		return name
	}
}

func writeHTMLLine(page *strings.Builder, tokens []Token) {
	var lyrics strings.Builder
	offset := 0
	var chords strings.Builder
	hasChords := false
	for _, token := range tokens {
		if token.IsChord {
			fmt.Fprintf(&chords, "<span class=\"chord\" data-offset=\"%d\">%s</span>", offset, formatHTMLChord(token.Chord))
			hasChords = true
			continue
		}
		lyrics.WriteString(html.EscapeString(token.Text))
		for _, r := range token.Text {
			offset++
			if r > 0xFFFF {
				offset++
			}
		}
	}

	page.WriteString("<div class=\"staff\">\n")
	if hasChords {
		page.WriteString("<div class=\"chord-row\" aria-hidden=\"true\">")
		page.WriteString(chords.String())
		page.WriteString("</div>\n")
	}
	page.WriteString("<div class=\"lyric\">")
	page.WriteString(lyrics.String())
	page.WriteString("</div>\n</div>\n")
}

func formatHTMLChord(chord string) string {
	var formatted strings.Builder
	for i := 0; i < len(chord); {
		switch {
		case chord[i] == '#':
			formatted.WriteString("♯")
			i++
		case chord[i] == 'b' && isHTMLChordFlat(chord, i):
			formatted.WriteString("♭")
			i++
		case chord[i] == 'b':
			formatted.WriteString("b")
			i++
		case chord[i] >= '0' && chord[i] <= '9':
			start := i
			for i < len(chord) && chord[i] >= '0' && chord[i] <= '9' {
				i++
			}
			formatted.WriteString("<sup>")
			formatted.WriteString(html.EscapeString(chord[start:i]))
			formatted.WriteString("</sup>")
		default:
			start := i
			for i < len(chord) && chord[i] != '#' && chord[i] != 'b' &&
				(chord[i] < '0' || chord[i] > '9') {
				i++
			}
			formatted.WriteString(html.EscapeString(chord[start:i]))
		}
	}
	return formatted.String()
}

func isHTMLChordFlat(chord string, index int) bool {
	if index+1 < len(chord) && chord[index+1] >= '0' && chord[index+1] <= '9' {
		return true
	}
	if index == 1 || (index > 1 && chord[index-2] == '/') {
		note := chord[index-1]
		return note >= 'A' && note <= 'G' || note >= 'a' && note <= 'g'
	}
	return false
}

func writeHTMLDirective(page *strings.Builder, element Element) {
	switch element.Name {
	case "start_of_chorus", "soc":
		fmt.Fprintf(page, "<h2 class=\"section\">%s</h2>\n", html.EscapeString(sectionDirectiveTitle(element)))
	case "start_of_verse", "sov":
		fmt.Fprintf(page, "<h2 class=\"section\">%s</h2>\n", html.EscapeString(sectionDirectiveTitle(element)))
	case "comment", "c":
		fmt.Fprintf(page, "<p class=\"comment\">%s</p>\n", html.EscapeString(element.Value))
	case "end_of_chorus", "eoc", "end_of_verse", "eov", "new_song", "ns":
		return
	default:
		if strings.HasPrefix(element.Name, "start_of_") {
			fmt.Fprintf(page, "<h2 class=\"section\">%s</h2>\n", html.EscapeString(sectionDirectiveTitle(element)))
			return
		}
		if strings.HasPrefix(element.Name, "end_of_") {
			return
		}
		value := "{" + element.Name + "}"
		if element.Value != "" {
			value = "{" + element.Name + ": " + element.Value + "}"
		}
		fmt.Fprintf(page, "<p class=\"directive\">%s</p>\n", html.EscapeString(value))
	}
}
