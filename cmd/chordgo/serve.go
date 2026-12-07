package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/davidjohnmiller/chordgo/chordpro"
)

//go:embed editor.html
var editorPage string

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
