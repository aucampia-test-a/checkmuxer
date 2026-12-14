package spec_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/aucampia/checkmuxer/tests/support/spec"
)

// linesInOrder says each line of block, blank lines and "..." aside,
// appears in file, in the same order.
func linesInOrder(block, file string) (missing string, ok bool) {
	fileLines := strings.Split(file, "\n")
	at := 0

	for line := range strings.SplitSeq(block, "\n") {
		if strings.TrimSpace(line) == "" || strings.TrimSpace(line) == "..." {
			continue
		}

		found := false

		for ; at < len(fileLines); at++ {
			if fileLines[at] == line {
				found = true
				at++

				break
			}
		}

		if !found {
			return line, false
		}
	}

	return "", true
}

func TestUsageBlocksMatchTheExamples(t *testing.T) {
	t.Parallel()

	blocks := spec.DocBlocks(t)
	if len(blocks) < 15 {
		t.Fatalf("found %d named blocks in docs/usage.md, want the examples' blocks", len(blocks))
	}

	for _, b := range blocks {
		if !strings.HasPrefix(b.Name, "examples/") {
			continue
		}

		if missing, ok := linesInOrder(b.Text, spec.RepoFile(t, b.Name)); !ok {
			t.Errorf("docs/usage.md's block for %s has a line that isn't in it, in order: %q", b.Name, missing)
		}
	}
}

func TestUsageShowsWhatBeginFIFOEvalPrints(t *testing.T) {
	t.Parallel()

	var want string

	for _, b := range spec.DocBlocks(t) {
		if b.Name == "begin-fifo-eval-output" {
			want = b.Text
		}
	}

	fake := spec.Fake(t)
	res := spec.Checkmuxer(t, spec.Options{Env: spec.ActionsEnv(t, fake)}, "begin", "--fifo", "--eval", "docs-eval")

	got := regexp.MustCompile(`'/[^']*/(stdout|stderr)'`).ReplaceAllString(res.Stdout, "'/path/to/$1'")
	if got != want {
		t.Errorf("begin --fifo --eval printed\n%s\nwhere docs/usage.md shows\n%s", got, want)
	}

	spec.Checkmuxer(t, spec.Options{Env: spec.ActionsEnv(t, fake)}, "end", "docs-eval", "0")
}
