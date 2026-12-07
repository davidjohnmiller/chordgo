package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/davidjohnmiller/chordgo/chordpro"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("chordgo", flag.ContinueOnError)
	flags.SetOutput(stderr)
	outputPath := flags.String("o", "", "write output to a file instead of stdout")
	outputFormat := flags.String("format", "text", "output format: text or html")
	fixSections := flags.Bool("fix", false, "convert standalone section headings to ChordPro directives")
	serveEditor := flags.Bool("serve", false, "start a local live-preview web server")
	address := flags.String("addr", "127.0.0.1:8080", "address for the live-preview server")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() > 1 {
		return fmt.Errorf("expected at most one input file")
	}
	if *serveEditor {
		if *fixSections {
			return fmt.Errorf("-fix cannot be used with the live-preview server")
		}
		if flags.NArg() != 0 {
			return fmt.Errorf("the live-preview server does not accept an input file")
		}
		if *outputPath != "" {
			return fmt.Errorf("-o cannot be used with the live-preview server")
		}
		return serve(*address, stdout)
	}
	format := strings.ToLower(*outputFormat)
	if format != "text" && format != "html" {
		return fmt.Errorf("unsupported output format %q (want text or html)", *outputFormat)
	}
	if *fixSections && format != "text" {
		return fmt.Errorf("-fix cannot be used with -format html")
	}

	var input io.Reader = stdin
	if flags.NArg() == 1 && flags.Arg(0) != "-" {
		file, err := os.Open(flags.Arg(0))
		if err != nil {
			return fmt.Errorf("open input: %w", err)
		}
		defer file.Close()
		input = file
	}
	if *fixSections {
		source, err := io.ReadAll(input)
		if err != nil {
			return fmt.Errorf("read input: %w", err)
		}
		fixed := chordpro.Fix(string(source))
		if *outputPath == "" {
			_, err := io.WriteString(stdout, fixed)
			return err
		}
		file, err := os.Create(*outputPath)
		if err != nil {
			return fmt.Errorf("create output: %w", err)
		}
		if _, err := io.WriteString(file, fixed); err != nil {
			_ = file.Close()
			return fmt.Errorf("write output: %w", err)
		}
		if err := file.Close(); err != nil {
			return fmt.Errorf("close output: %w", err)
		}
		return nil
	}
	doc, err := chordpro.Parse(input)
	if err != nil {
		return fmt.Errorf("parse input: %w", err)
	}

	render := chordpro.Render
	if format == "html" {
		render = chordpro.RenderHTML
	}
	if *outputPath == "" {
		return render(stdout, doc)
	}
	file, err := os.Create(*outputPath)
	if err != nil {
		return fmt.Errorf("create output: %w", err)
	}
	if err := render(file, doc); err != nil {
		_ = file.Close()
		return fmt.Errorf("write output: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close output: %w", err)
	}
	return nil
}

const editorPage = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ChordPro live preview</title>
<style>
* { box-sizing: border-box; }
body { color: #172033; font: 16px/1.5 system-ui, sans-serif; margin: 0; }
header { border-bottom: 1px solid #d5dbe5; padding: .8rem 1rem; }
h1 { font-size: 1.2rem; margin: 0; }
main { display: grid; gap: 1rem; grid-template-columns: 1fr 1fr; height: calc(100vh - 3.8rem); padding: 1rem; }
main > section { display: flex; flex-direction: column; min-height: 0; }
label { font-weight: 600; margin-bottom: .4rem; }
button { align-self: flex-start; margin-bottom: .5rem; }
textarea, #preview { border: 1px solid #aeb8c8; border-radius: .35rem; flex: 1; min-height: 0; width: 100%; }
textarea { font: 14px/1.5 ui-monospace, monospace; padding: .75rem; resize: none; }
#preview { background: white; overflow: auto; padding: 1.5rem; }
#preview .sheet { color: #111; font: 11pt/1.4 Arial, Helvetica, sans-serif; margin: 0 auto; max-width: 48rem; }
#preview header { border: 0; padding: 0; }
#preview h1 { font-size: 1.7em; line-height: 1.15; margin: 0 0 .15em; }
#preview h2 { font-size: 1.1em; line-height: 1.2; margin: 0 0 .35em; }
#preview .artist, #preview .metadata { margin: .15em 0; }
#preview .metadata { color: #444; font-size: .9em; }
#preview .song-body { margin-top: 1.2em; }
#preview .staff { break-inside: avoid; margin: 0 0 .15em; }
#preview .chord-row { align-items: flex-end; display: flex; font-size: .86em; font-weight: 700; gap: .75em; line-height: 1.1; min-height: 1.3em; white-space: nowrap; }
#preview .staff.laid-out .chord-row { display: block; position: relative; }
#preview .staff.laid-out .chord { position: absolute; }
#preview .chord { color: #111; }
#preview .lyric { overflow-wrap: anywhere; white-space: pre-wrap; }
#preview .song-section { break-inside: avoid; }
#preview .section { break-after: avoid; margin: .85em 0 .25em; }
#preview .comment, #preview .directive { margin: .3em 0; }
#preview .comment { font-style: italic; }
#preview .spacer { height: .45em; }
#error { color: #a32121; margin: .4rem 0 0; white-space: pre-wrap; }
@media (max-width: 700px) {
  main { grid-template-columns: 1fr; grid-template-rows: 1fr 1fr; height: calc(100vh - 3.8rem); }
}
@page { size: A4; margin: 0; }
@media print {
  body > header, main > section:first-child, main > section:last-child > label, #error { display: none; }
  main { display: block; height: auto; padding: 0; }
  main > section:last-child { display: block; }
  #preview { border: 0; border-radius: 0; display: block; height: auto; overflow: visible; padding: 0; width: 100%; }
  #preview .sheet { font-size: 10.5pt; max-width: none; }
  #preview .staff { orphans: 2; widows: 2; }
  #preview a { color: inherit; text-decoration: none; }
}
</style>
<script src="https://unpkg.com/htmx.org@2.0.4"></script>
</head>
<body>
<header><h1>ChordPro live preview</h1></header>
<main>
<section>
<label for="source">ChordPro text</label>
<button id="fix" type="button">Fix section headings</button>
<textarea id="source" name="source" spellcheck="false" hx-post="/render" hx-trigger="input changed delay:120ms, load" hx-target="#preview" hx-swap="innerHTML">{title: Untitled}

[C]Type your [G]song here.
</textarea>
</section>
<section>
<label>Formatted preview</label>
<div id="preview" aria-live="polite"></div>
<pre id="error" role="alert"></pre>
</section>
</main>
<script>
const source = document.querySelector("#source");
const fixButton = document.querySelector("#fix");
const error = document.querySelector("#error");
document.body.addEventListener("htmx:afterRequest", event => {
  if (event.detail.elt === source && event.detail.successful) error.textContent = "";
});
document.body.addEventListener("htmx:responseError", event => {
  if (event.detail.elt === source) error.textContent = event.detail.xhr.responseText;
});
fixButton.addEventListener("click", async () => {
  try {
    const response = await fetch("/fix", {
      method: "POST",
      headers: { "Content-Type": "text/plain; charset=utf-8" },
      body: source.value
    });
    const result = await response.text();
    if (!response.ok) {
      error.textContent = result;
      return;
    }
    source.value = result;
    error.textContent = "";
    htmx.trigger(source, "input");
  } catch (failure) {
    error.textContent = failure.message;
  }
});
</script>
</body>
</html>`

func serve(address string, output io.Writer) error {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("listen for live-preview server: %w", err)
	}
	if _, err := fmt.Fprintf(output, "ChordPro live preview at http://%s\n", listener.Addr()); err != nil {
		_ = listener.Close()
		return fmt.Errorf("write server address: %w", err)
	}
	if err := (&http.Server{Handler: newEditorHandler()}).Serve(listener); err != nil {
		return fmt.Errorf("live-preview server: %w", err)
	}
	return nil
}

func newEditorHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, editorPage)
	})
	mux.HandleFunc("/render", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		defer r.Body.Close()
		input := http.MaxBytesReader(w, r.Body, 1<<20)
		body, err := io.ReadAll(input)
		if err != nil {
			http.Error(w, fmt.Sprintf("read input: %v", err), http.StatusBadRequest)
			return
		}
		source := string(body)
		if strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
			values, err := url.ParseQuery(source)
			if err != nil {
				http.Error(w, fmt.Sprintf("read input: %v", err), http.StatusBadRequest)
				return
			}
			source = values.Get("source")
		}
		doc, err := chordpro.Parse(strings.NewReader(source))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var rendered bytes.Buffer
		if err := chordpro.RenderHTMLFragment(&rendered, doc); err != nil {
			http.Error(w, fmt.Sprintf("render input: %v", err), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(rendered.Bytes())
	})
	mux.HandleFunc("/fix", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		defer r.Body.Close()
		input := http.MaxBytesReader(w, r.Body, 1<<20)
		source, err := io.ReadAll(input)
		if err != nil {
			http.Error(w, fmt.Sprintf("read input: %v", err), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, chordpro.Fix(string(source)))
	})
	return mux
}
