package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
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
