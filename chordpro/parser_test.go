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

func TestParseReportsOversizedLine(t *testing.T) {
	input := strings.NewReader(strings.Repeat("x", 70*1024))
	if _, err := Parse(input); err == nil || !strings.Contains(err.Error(), "read line 1") {
		t.Fatalf("expected scanner error for oversized line, got %v", err)
	}
}
