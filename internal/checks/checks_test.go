package checks_test

import (
	"testing"

	"github.com/aucampia/checkmuxer/internal/checks"
)

func TestCodeBlock(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"plain\n":            "```\nplain\n```",
		"has ``` inside":     "````\nhas ``` inside\n````",
		"has ````` inside":   "``````\nhas ````` inside\n``````",
		"one ` backtick\n\n": "```\none ` backtick\n```",
	}
	for in, want := range tests {
		if got := checks.CodeBlock(in); got != want {
			t.Errorf("CodeBlock(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestConclusionOfParts(t *testing.T) {
	t.Parallel()

	n := func(v int) *int { return &v }

	tests := []struct {
		codes []*int
		want  string
	}{
		{[]*int{n(0)}, checks.Success},
		{[]*int{n(0), n(0)}, checks.Success},
		{[]*int{n(0), n(130)}, checks.Cancelled},
		{[]*int{n(143), n(2)}, checks.Failure},
		{[]*int{n(0), nil}, checks.Failure},
		{[]*int{n(137)}, checks.Failure},
	}
	for _, tt := range tests {
		if got := checks.ConclusionOfParts(tt.codes); got != tt.want {
			t.Errorf("checks.ConclusionOfParts(%v) = %s, want %s", tt.codes, got, tt.want)
		}
	}
}
