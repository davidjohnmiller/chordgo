package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunReadsStandardInput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run(nil, strings.NewReader("{title: Test}\n[D]Lyrics\n"), &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := stdout.String(), "Test\n\nD\nLyrics\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
}

func TestRunRendersHTMLWhenRequested(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-format", "html"}, strings.NewReader("[C]Lyrics\n"), &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "<!doctype html>") || !strings.Contains(stdout.String(), "@media print") {
		t.Fatalf("expected print-ready HTML, got %q", stdout.String())
	}
}

func TestRunRejectsMultipleInputs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"one.cho", "two.cho"}, strings.NewReader(""), &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "at most one input file") {
		t.Fatalf("expected multiple-input error, got %v", err)
	}
}
