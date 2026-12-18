package main

import (
	"bytes"
	"testing"
)

func TestParseFlagsRejectsBadValues(t *testing.T) {
	cases := [][]string{
		{"--top", "0", "prompts"},
		{"--top", "-3", "prompts"},
		{"--min", "0", "prompts"},
	}
	for _, args := range cases {
		var errOut bytes.Buffer
		if _, _, err := parseFlags(args, &errOut); err == nil {
			t.Fatalf("expected an error for %v", args)
		}
	}
}

func TestParseFlagsDefaults(t *testing.T) {
	var errOut bytes.Buffer
	opts, rest, err := parseFlags([]string{"prompts"}, &errOut)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if opts.top != 10 || opts.minCount != 2 || opts.repeats {
		t.Fatalf("unexpected defaults: %+v", opts)
	}
	if len(rest) != 1 || rest[0] != "prompts" {
		t.Fatalf("unexpected args: %v", rest)
	}
}
