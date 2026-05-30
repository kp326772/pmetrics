package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "pmetrics:", err)
		os.Exit(1)
	}
}

type options struct {
	top      int
	minCount int
	repeats  bool
}

func parseFlags(args []string, stderr io.Writer) (options, []string, error) {
	var o options
	fs := flag.NewFlagSet("pmetrics", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.IntVar(&o.top, "top", 10, "rows to print")
	fs.IntVar(&o.minCount, "min", 2, "minimum occurrences for a repeated phrase")
	fs.BoolVar(&o.repeats, "repeats", false, "print repeated phrases instead of the size table")
	if err := fs.Parse(args); err != nil {
		return o, nil, err
	}
	if o.top <= 0 {
		return o, nil, fmt.Errorf("top must be positive")
	}
	if o.minCount < 1 {
		return o, nil, fmt.Errorf("min must be at least 1")
	}
	return o, fs.Args(), nil
}

// collect streams every *.txt file in dir and keeps the derived metrics.
func collect(dir string) ([]Prompt, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var prompts []Prompt
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".txt") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		err = ScanPrompts(f, func(line int, text string) error {
			prompts = append(prompts, Analyze(e.Name(), line, text))
			return nil
		})
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	if len(prompts) == 0 {
		return nil, fmt.Errorf("no prompts found in %s", dir)
	}
	return prompts, nil
}

func run(args []string, stdout, stderr io.Writer) error {
	opts, rest, err := parseFlags(args, stderr)
	if err != nil {
		return err
	}
	if len(rest) != 1 {
		return fmt.Errorf("usage: pmetrics [flags] <prompts-dir>")
	}
	prompts, err := collect(rest[0])
	if err != nil {
		return err
	}
	if opts.repeats {
		return WriteRepeats(stdout, Bigrams(prompts, opts.minCount), opts.top)
	}
	SortByChars(prompts)
	return WriteTable(stdout, prompts, opts.top)
}
