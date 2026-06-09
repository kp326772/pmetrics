package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWords(t *testing.T) {
	got := Words("Summarize the webhook, payload!")
	want := []string{"summarize", "the", "webhook", "payload"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("word %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestAnalyzeRepeatRatio(t *testing.T) {
	p := Analyze("a.txt", 3, "ship it ship it ship it")
	if p.Chars != 23 {
		t.Fatalf("chars = %d, want 23", p.Chars)
	}
	if p.Words != 6 || p.Unique != 2 {
		t.Fatalf("words = %d, unique = %d, want 6 and 2", p.Words, p.Unique)
	}
	if p.Repeat < 0.66 || p.Repeat > 0.67 {
		t.Fatalf("repeat = %f, want about 0.666", p.Repeat)
	}
}

func TestScanPromptsSkipsBlanksAndComments(t *testing.T) {
	input := "# header\n\nfirst prompt\nsecond prompt\n"
	var lines []int
	var texts []string
	err := ScanPrompts(strings.NewReader(input), func(n int, text string) error {
		lines = append(lines, n)
		texts = append(texts, text)
		return nil
	})
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(texts) != 2 {
		t.Fatalf("got %d prompts, want 2", len(texts))
	}
	if texts[0] != "first prompt" || lines[0] != 3 {
		t.Fatalf("first prompt = %q at line %d", texts[0], lines[0])
	}
}

func TestBigramsRespectsMinCount(t *testing.T) {
	prompts := []Prompt{
		Analyze("a.txt", 1, "send the payload to the hook"),
		Analyze("b.txt", 1, "send the payload again"),
	}
	repeats := Bigrams(prompts, 2)
	if len(repeats) == 0 || repeats[0].Phrase != "send the" || repeats[0].Count != 2 {
		t.Fatalf("unexpected repeats: %v", repeats)
	}
}

func TestRunTable(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("short prompt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("ship it ", 20)
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte(long+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if err := run([]string{"--top", "1", dir}, &out, &errOut); err != nil {
		t.Fatalf("run: %v", err)
	}
	text := out.String()
	if !strings.Contains(text, "rank") {
		t.Fatalf("missing header in %q", text)
	}
	if strings.Count(text, "\n") != 2 {
		t.Fatalf("expected header plus one row, got %q", text)
	}
}

func TestRunEmptyDir(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run([]string{t.TempDir()}, &out, &errOut); err == nil {
		t.Fatal("expected an error for an empty directory")
	}
}
