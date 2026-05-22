package main

import (
	"fmt"
	"io"
	"sort"
	"text/tabwriter"
)

// SortByChars orders prompts longest first, ties broken by file then line.
func SortByChars(prompts []Prompt) {
	sort.SliceStable(prompts, func(i, j int) bool {
		if prompts[i].Chars != prompts[j].Chars {
			return prompts[i].Chars > prompts[j].Chars
		}
		if prompts[i].File != prompts[j].File {
			return prompts[i].File < prompts[j].File
		}
		return prompts[i].Line < prompts[j].Line
	})
}

// WriteTable prints the top prompts as an aligned table.
func WriteTable(w io.Writer, prompts []Prompt, top int) error {
	if top > len(prompts) {
		top = len(prompts)
	}
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "rank\tfile:line\tchars\twords\tuniq\trepeat")
	for i := 0; i < top; i++ {
		p := prompts[i]
		fmt.Fprintf(tw, "%d\t%s:%d\t%d\t%d\t%d\t%.2f\n",
			i+1, p.File, p.Line, p.Chars, p.Words, p.Unique, p.Repeat)
	}
	return tw.Flush()
}

// WriteRepeats prints repeated bigrams one per line.
func WriteRepeats(w io.Writer, repeats []Repeat, top int) error {
	if top > len(repeats) {
		top = len(repeats)
	}
	for i := 0; i < top; i++ {
		if _, err := fmt.Fprintf(w, "%4d  %s\n", repeats[i].Count, repeats[i].Phrase); err != nil {
			return err
		}
	}
	return nil
}
