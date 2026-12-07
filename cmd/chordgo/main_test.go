package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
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

func TestRunFixesSectionHeadings(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"-fix"}, strings.NewReader("Verse 1\n[C]Lyrics\nChorus\n[G]Sing"), &stdout, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	const want = "{start_of_verse: Verse 1}\n[C]Lyrics\n{end_of_verse}\n{start_of_chorus}\n[G]Sing\n{end_of_chorus}"
	if got := stdout.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRunRejectsMultipleInputs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"one.cho", "two.cho"}, strings.NewReader(""), &stdout, &stderr)
	if err == nil || !strings.Contains(err.Error(), "at most one input file") {
		t.Fatalf("expected multiple-input error, got %v", err)
	}
}

func TestEditorHandlerServesLivePreview(t *testing.T) {
	handler := newEditorHandler()

	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	if page.Code != http.StatusOK ||
		!strings.Contains(page.Body.String(), `<textarea id="source"`) ||
		!strings.Contains(page.Body.String(), `hx-post="/render"`) ||
		!strings.Contains(page.Body.String(), `hx-trigger="input changed delay:120ms, load"`) ||
		!strings.Contains(page.Body.String(), `<button id="fix"`) ||
		!strings.Contains(page.Body.String(), `data-metadata="title">Add Title</button>`) ||
		!strings.Contains(page.Body.String(), `data-metadata="composer">Add Composer</button>`) ||
		!strings.Contains(page.Body.String(), `data-metadata="copyright">Add Copyright</button>`) ||
		!strings.Contains(page.Body.String(), `data-metadata="key">Add Key</button>`) ||
		!strings.Contains(page.Body.String(), `data-metadata="tempo">Add Tempo</button>`) ||
		!strings.Contains(page.Body.String(), `data-metadata="capo">Add Capo</button>`) ||
		!strings.Contains(page.Body.String(), `button.hidden = directive.test(source.value)`) ||
		!strings.Contains(page.Body.String(), `source.setSelectionRange(cursor, cursor)`) ||
		!strings.Contains(page.Body.String(), `<button id="print"`) ||
		!strings.Contains(page.Body.String(), `printButton.addEventListener("click", () => window.print())`) ||
		!strings.Contains(page.Body.String(), `https://unpkg.com/htmx.org@2.0.4`) ||
		strings.Contains(page.Body.String(), "<iframe") ||
		!strings.Contains(page.Body.String(), `fetch("/fix"`) ||
		!strings.Contains(page.Body.String(), "@page { size: A4; margin: 0; }") ||
		!strings.Contains(page.Body.String(), "body > header, main > section:first-child, main > section:last-child > label, #error { display: none; }") {
		t.Fatalf("unexpected editor page response: %d %q", page.Code, page.Body.String())
	}

	rendered := httptest.NewRecorder()
	handler.ServeHTTP(rendered, httptest.NewRequest(http.MethodPost, "/render", strings.NewReader("{start_of_chorus}\n[C]<song>\n{end_of_chorus}\n")))
	if rendered.Code != http.StatusOK ||
		strings.Contains(rendered.Body.String(), "<!doctype html>") ||
		!strings.Contains(rendered.Body.String(), "<div class=\"sheet\">") ||
		!strings.Contains(rendered.Body.String(), "&lt;song&gt;") ||
		!strings.Contains(rendered.Body.String(), "<div class=\"song-section\">\n<h2 class=\"section\">Chorus</h2>") {
		t.Fatalf("unexpected render response: %d %q", rendered.Code, rendered.Body.String())
	}

	form := url.Values{"source": {"[G]HTMX preview"}}
	htmxRendered := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/render", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	handler.ServeHTTP(htmxRendered, request)
	if htmxRendered.Code != http.StatusOK ||
		!strings.Contains(htmxRendered.Body.String(), "<div class=\"lyric\">HTMX preview</div>") {
		t.Fatalf("unexpected HTMX render response: %d %q", htmxRendered.Code, htmxRendered.Body.String())
	}

	fixed := httptest.NewRecorder()
	handler.ServeHTTP(fixed, httptest.NewRequest(http.MethodPost, "/fix", strings.NewReader("Verse 1\n[C]Lyrics\n")))
	if fixed.Code != http.StatusOK ||
		fixed.Body.String() != "{start_of_verse: Verse 1}\n[C]Lyrics\n{end_of_verse}\n" {
		t.Fatalf("unexpected fix response: %d %q", fixed.Code, fixed.Body.String())
	}
}

func TestEditorHandlerRejectsInvalidInputAndMethods(t *testing.T) {
	handler := newEditorHandler()

	rendered := httptest.NewRecorder()
	handler.ServeHTTP(rendered, httptest.NewRequest(http.MethodPost, "/render", strings.NewReader(strings.Repeat("x", 70*1024))))
	if rendered.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want %d", rendered.Code, http.StatusBadRequest)
	}

	method := httptest.NewRecorder()
	handler.ServeHTTP(method, httptest.NewRequest(http.MethodGet, "/render", nil))
	if method.Code != http.StatusMethodNotAllowed || method.Header().Get("Allow") != http.MethodPost {
		t.Fatalf("unexpected method response: %d, Allow=%q", method.Code, method.Header().Get("Allow"))
	}
}
