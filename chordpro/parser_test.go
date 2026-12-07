package chordpro

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseDirectivesAndChords(t *testing.T) {
	doc, err := Parse(strings.NewReader("{title: Song}\n{start_of_chorus}\n[C]Hello [G]world\n\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Elements) != 4 {
		t.Fatalf("got %d elements, want 4", len(doc.Elements))
	}
	if got := doc.Elements[0]; got.Type != DirectiveLine || got.Name != "title" || got.Value != "Song" {
		t.Fatalf("unexpected title directive: %#v", got)
	}
	if got := doc.Elements[1]; got.Name != "start_of_chorus" {
		t.Fatalf("unexpected section directive: %#v", got)
	}
	line := doc.Elements[2]
	if line.Type != TextLine || len(line.Tokens) != 4 ||
		!line.Tokens[0].IsChord || line.Tokens[0].Chord != "C" ||
		line.Tokens[1].Text != "Hello " ||
		!line.Tokens[2].IsChord || line.Tokens[2].Chord != "G" ||
		line.Tokens[3].Text != "world" {
		t.Fatalf("unexpected chord tokens: %#v", line.Tokens)
	}
	if doc.Elements[3].Type != BlankLine {
		t.Fatalf("expected trailing blank line, got %#v", doc.Elements[3])
	}
}

func TestRenderChordPositionsAndDirectives(t *testing.T) {
	doc, err := Parse(strings.NewReader("{title: Song}\n{artist: Someone}\n[C]Hello [G]world\n{start_of_chorus}\n[Am]Sing\n"))
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := Render(&output, doc); err != nil {
		t.Fatal(err)
	}
	const want = "Song\nArtist: Someone\n\nC     G\nHello world\nChorus:\nAm\nSing\n"
	if output.String() != want {
		t.Fatalf("got:\n%q\nwant:\n%q", output.String(), want)
	}
}

func TestRenderHTMLIncludesPrintLayoutAndEscapesInput(t *testing.T) {
	doc, err := Parse(strings.NewReader("{title: <Song>}\n{artist: Someone}\n🎵[Am]<sing>\n"))
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := RenderHTML(&output, doc); err != nil {
		t.Fatal(err)
	}
	got := output.String()
	for _, want := range []string{
		"@page { size: A4; margin: 16mm; }",
		"@media print",
		"window.addEventListener(\"beforeprint\"",
		"<title>&lt;Song&gt;</title>",
		"<h1>&lt;Song&gt;</h1>",
		"data-offset=\"2\"",
		"&lt;sing&gt;",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("HTML output does not contain %q", want)
		}
	}
	if strings.Contains(got, "<sing>") {
		t.Fatal("lyrics were not escaped")
	}
}

func TestRenderHTMLFormatsChordSymbols(t *testing.T) {
	doc, err := Parse(strings.NewReader("[F#][Bb][G#m7][B2/D#][C7b9][C<bad>]\n"))
	if err != nil {
		t.Fatal(err)
	}

	var page bytes.Buffer
	if err := RenderHTML(&page, doc); err != nil {
		t.Fatal(err)
	}
	got := page.String()
	for _, want := range []string{
		">F♯</span>",
		">B♭</span>",
		">G♯m<sup>7</sup></span>",
		">B<sup>2</sup>/D♯</span>",
		">C<sup>7</sup>♭<sup>9</sup></span>",
		">C&lt;bad&gt;</span>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("HTML output does not contain formatted chord %q", want)
		}
	}
}

func TestRenderHTMLOrdersMetadataAndPlacesCopyrightLast(t *testing.T) {
	doc, err := Parse(strings.NewReader(
		"{copyright: 2026 Example}\n" +
			"{capo: 4}\n" +
			"{lyricist: Lyric Writer}\n" +
			"{tempo: 100}\n" +
			"{artist: Performer}\n" +
			"{title: Song}\n" +
			"{composer: Song Writer}\n" +
			"{time: 4/4}\n" +
			"{key: B}\n" +
			"[B]Lyrics\n",
	))
	if err != nil {
		t.Fatal(err)
	}

	var page bytes.Buffer
	if err := RenderHTML(&page, doc); err != nil {
		t.Fatal(err)
	}
	got := page.String()
	lines := []string{
		"<h1>Song</h1>",
		`<p class="credits artist">Artist: Performer | Composer: Song Writer | Lyricist: Lyric Writer</p>`,
		`<p class="metadata">Key: B | Tempo: 100 | Capo: 4 | Time: 4/4</p>`,
		"<section class=\"song-body\">",
		"</section>",
		"<footer class=\"copyright\">© 2026 Example</footer>",
	}
	lastIndex := -1
	for _, line := range lines {
		index := strings.Index(got, line)
		if index <= lastIndex {
			t.Fatalf("HTML does not place %q in the required order:\n%s", line, got)
		}
		lastIndex = index
	}
	for _, directive := range []string{
		"{copyright: 2026 Example}",
		"{capo: 4}",
		"{lyricist: Lyric Writer}",
		"{composer: Song Writer}",
	} {
		if strings.Contains(got, directive) {
			t.Errorf("metadata directive %q was rendered in the song body", directive)
		}
	}
}

func TestParseReportsOversizedLine(t *testing.T) {
	input := strings.NewReader(strings.Repeat("x", 70*1024))
	if _, err := Parse(input); err == nil || !strings.Contains(err.Error(), "read line 1") {
		t.Fatalf("expected scanner error for oversized line, got %v", err)
	}
}

func TestFixConvertsSectionHeadingsToDirectives(t *testing.T) {
	input := "Intro\n[C]Intro\n\nVerse 1\n[G]Verse\nPre-Chorus 2\n[Am]Build\nHalf-Chorus\n[C]Half\nChorus\n[F]Sing\nTag\n[G]Outro"
	want := "{start_of_intro: Intro}\n[C]Intro\n\n{end_of_intro}\n{start_of_verse: Verse 1}\n[G]Verse\n{end_of_verse}\n{start_of_pre_chorus: Pre-Chorus 2}\n[Am]Build\n{end_of_pre_chorus}\n{start_of_half_chorus: Half-Chorus}\n[C]Half\n{end_of_half_chorus}\n{start_of_chorus}\n[F]Sing\n{end_of_chorus}\n{start_of_tag: Tag}\n[G]Outro\n{end_of_tag}"
	if got := Fix(input); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestFixLeavesExistingDirectivesAndSimilarLyricsAlone(t *testing.T) {
	input := "{start_of_chorus}\nREPEAT CHORUS\n[C]The chorus returns\n{end_of_chorus}\n"
	if got := Fix(input); got != input {
		t.Fatalf("got %q, want unchanged %q", got, input)
	}
}

func TestFixIsIdempotent(t *testing.T) {
	input := Fix("Intro\n[C]Lyrics\nChorus\n")
	if got := Fix(input); got != input {
		t.Fatalf("second fix changed output:\n%s\nwant:\n%s", got, input)
	}
}

func TestFixPreservesWindowsLineEndings(t *testing.T) {
	input := "Verse 1\r\n[C]Lyrics\r\n"
	want := "{start_of_verse: Verse 1}\r\n[C]Lyrics\r\n{end_of_verse}\r\n"
	if got := Fix(input); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFixedCustomSectionsRenderAsHeadings(t *testing.T) {
	doc, err := Parse(strings.NewReader(Fix("Intro\n[C]Lyrics\n")))
	if err != nil {
		t.Fatal(err)
	}

	var text bytes.Buffer
	if err := Render(&text, doc); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text.String(), "Intro:\n") {
		t.Fatalf("text output does not contain the section heading: %q", text.String())
	}

	var page bytes.Buffer
	if err := RenderHTML(&page, doc); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(page.String(), `<h2 class="section">Intro</h2>`) {
		t.Fatalf("HTML output does not contain the section heading: %q", page.String())
	}
}

func TestRenderHTMLKeepsSectionsTogetherForPrinting(t *testing.T) {
	doc, err := Parse(strings.NewReader("{start_of_verse: Verse 1}\n[C]Line one\n[G]Line two\n{end_of_verse}\n"))
	if err != nil {
		t.Fatal(err)
	}

	var page bytes.Buffer
	if err := RenderHTML(&page, doc); err != nil {
		t.Fatal(err)
	}
	got := page.String()
	if !strings.Contains(got, `.song-section { break-inside: avoid; page-break-inside: avoid; }`) {
		t.Fatal("print styles do not keep sections together")
	}
	want := "<div class=\"song-section\">\n<h2 class=\"section\">Verse 1</h2>"
	if !strings.Contains(got, want) ||
		!strings.Contains(got, "</div>\n</section>") {
		t.Fatalf("section was not grouped with its heading and lines: %q", got)
	}
}
