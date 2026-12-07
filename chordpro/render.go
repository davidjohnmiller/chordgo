package chordpro

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

func Render(output io.Writer, doc *Document) error {
	header := make([]string, 0)
	for _, element := range doc.Elements {
		if element.Type != DirectiveLine {
			continue
		}
		switch element.Name {
		case "title", "t", "subtitle", "st":
			header = append(header, element.Value)
		case "artist":
			header = append(header, "Artist: "+element.Value)
		case "key":
			header = append(header, "Key: "+element.Value)
		case "tempo":
			header = append(header, "Tempo: "+element.Value)
		case "time":
			header = append(header, "Time: "+element.Value)
		}
	}
	for _, line := range header {
		if _, err := fmt.Fprintln(output, line); err != nil {
			return err
		}
	}
	if len(header) > 0 && hasBody(doc) {
		if _, err := fmt.Fprintln(output); err != nil {
			return err
		}
	}

	for _, element := range doc.Elements {
		switch element.Type {
		case BlankLine:
			if _, err := fmt.Fprintln(output); err != nil {
				return err
			}
		case TextLine:
			chords, lyrics, hasChords := renderTokens(element.Tokens)
			if hasChords {
				if _, err := fmt.Fprintln(output, chords); err != nil {
					return err
				}
			}
			if _, err := fmt.Fprintln(output, lyrics); err != nil {
				return err
			}
		case DirectiveLine:
			if isHeaderDirective(element.Name) {
				continue
			}
			line, visible := renderDirective(element)
			if visible {
				if _, err := fmt.Fprintln(output, line); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func hasBody(doc *Document) bool {
	for _, element := range doc.Elements {
		if element.Type == TextLine || element.Type == BlankLine {
			return true
		}
		if element.Type == DirectiveLine && !isHeaderDirective(element.Name) {
			return true
		}
	}
	return false
}

func isHeaderDirective(name string) bool {
	switch name {
	case "title", "t", "subtitle", "st", "artist", "key", "tempo", "time":
		return true
	default:
		return false
	}
}

func renderDirective(element Element) (string, bool) {
	switch element.Name {
	case "start_of_chorus", "soc":
		return "Chorus:", true
	case "start_of_verse", "sov":
		return "Verse:", true
	case "comment", "c":
		return "(" + element.Value + ")", true
	case "end_of_chorus", "eoc", "end_of_verse", "eov", "new_song", "ns":
		return "", false
	default:
		if element.Value == "" {
			return "{" + element.Name + "}", true
		}
		return "{" + element.Name + ": " + element.Value + "}", true
	}
}

func renderTokens(tokens []Token) (chords, lyrics string, hasChords bool) {
	var chordLine strings.Builder
	var lyricLine strings.Builder
	lyricColumn := 0
	chordColumn := 0
	chordEnd := 0

	for _, token := range tokens {
		if !token.IsChord {
			lyricLine.WriteString(token.Text)
			lyricColumn += utf8.RuneCountInString(token.Text)
			continue
		}
		start := max(lyricColumn, chordEnd)
		for chordColumn < start {
			chordLine.WriteByte(' ')
			chordColumn++
		}
		chordLine.WriteString(token.Chord)
		chordColumn += utf8.RuneCountInString(token.Chord)
		chordEnd = chordColumn
		hasChords = true
	}
	return chordLine.String(), lyricLine.String(), hasChords
}
