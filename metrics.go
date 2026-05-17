package main

import (
	"bufio"
	"io"
	"sort"
	"strings"
	"unicode"
)

// maxLine bounds a single prompt line; webhook-derived prompts get long.
const maxLine = 1 << 20

// Prompt is one line of a collection plus the metrics derived from it.
type Prompt struct {
	File   string
	Line   int
	Text   string
	Chars  int
	Words  int
	Unique int
	Repeat float64
}

// ScanPrompts streams newline delimited prompts from r without loading the file.
// Blank lines and lines starting with # are skipped.
func ScanPrompts(r io.Reader, fn func(line int, text string) error) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), maxLine)
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		if err := fn(line, text); err != nil {
			return err
		}
	}
	return sc.Err()
}

// Words splits text on anything that is not a letter or a digit.
func Words(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// Analyze computes length and repetition metrics for a single prompt.
func Analyze(file string, line int, text string) Prompt {
	words := Words(text)
	uniq := make(map[string]struct{}, len(words))
	for _, w := range words {
		uniq[w] = struct{}{}
	}
	p := Prompt{
		File:   file,
		Line:   line,
		Text:   text,
		Chars:  len([]rune(text)),
		Words:  len(words),
		Unique: len(uniq),
	}
	if len(words) > 0 {
		p.Repeat = 1 - float64(len(uniq))/float64(len(words))
	}
	return p
}

// Repeat is a phrase that shows up more than once across the collection.
type Repeat struct {
	Phrase string
	Count  int
}

// Bigrams counts repeated two word phrases across the supplied prompts.
func Bigrams(prompts []Prompt, minCount int) []Repeat {
	counts := make(map[string]int)
	for _, p := range prompts {
		words := Words(p.Text)
		for i := 0; i+1 < len(words); i++ {
			counts[words[i]+" "+words[i+1]]++
		}
	}
	out := make([]Repeat, 0, len(counts))
	for phrase, n := range counts {
		if n >= minCount {
			out = append(out, Repeat{Phrase: phrase, Count: n})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Phrase < out[j].Phrase
	})
	return out
}
