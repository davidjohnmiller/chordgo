package chordpro

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

type ElementType uint8

const (
	TextLine ElementType = iota
	DirectiveLine
	BlankLine
)

type Element struct {
	Type   ElementType
	Name   string
	Value  string
	Tokens []Token
}

type Token struct {
	Text    string
	Chord   string
	IsChord bool
}

type Document struct {
	Elements []Element
}

func Parse(input io.Reader) (*Document, error) {
	doc := &Document{}
	scanner := bufio.NewScanner(input)
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			doc.Elements = append(doc.Elements, Element{Type: BlankLine})
			continue
		}
		if name, value, ok := parseDirective(line); ok {
			doc.Elements = append(doc.Elements, Element{
				Type:  DirectiveLine,
				Name:  name,
				Value: value,
			})
			continue
		}
		doc.Elements = append(doc.Elements, Element{
			Type:   TextLine,
			Tokens: parseTokens(line),
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read line %d: %w", lineNumber+1, err)
	}
	return doc, nil
}

func parseDirective(line string) (name, value string, ok bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "{") {
		return "", "", false
	}
	end := strings.IndexByte(trimmed, '}')
	if end < 0 || strings.TrimSpace(trimmed[end+1:]) != "" {
		return "", "", false
	}
	body := strings.TrimSpace(trimmed[1:end])
	if body == "" {
		return "", "", false
	}
	name, value, hasValue := strings.Cut(body, ":")
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return "", "", false
	}
	if hasValue {
		value = strings.TrimSpace(value)
	}
	return name, value, true
}

func parseTokens(line string) []Token {
	tokens := make([]Token, 0, 1)
	textStart := 0
	for i := 0; i < len(line); {
		if line[i] != '[' {
			i++
			continue
		}
		end := strings.IndexByte(line[i+1:], ']')
		if end < 0 {
			i++
			continue
		}
		end += i + 1
		chord := line[i+1 : end]
		if strings.TrimSpace(chord) == "" {
			i = end + 1
			continue
		}
		if textStart < i {
			tokens = append(tokens, Token{Text: line[textStart:i]})
		}
		tokens = append(tokens, Token{Chord: chord, IsChord: true})
		i = end + 1
		textStart = i
	}
	if textStart < len(line) {
		tokens = append(tokens, Token{Text: line[textStart:]})
	}
	if len(tokens) == 0 {
		return []Token{{Text: line}}
	}
	return tokens
}
