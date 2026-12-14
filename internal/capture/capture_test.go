package capture_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/aucampia/checkmuxer/internal/capture"
	"github.com/aucampia/checkmuxer/internal/runner"
)

func TestTeeCopiesAndLogs(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "s", "log")

	var out bytes.Buffer
	if err := capture.Tee(strings.NewReader("a\nb\nno newline"), &out, path); err != nil {
		t.Fatal(err)
	}

	logged, _ := os.ReadFile(path)
	if out.String() != "a\nb\nno newline" || string(logged) != "a\nb\nno newline\n" {
		t.Errorf("out = %q, log = %q", out.String(), logged)
	}
}

func TestTeesInParallelKeepLinesWhole(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "log")
	line := strings.Repeat("x", 3000) + "\n"

	var wg sync.WaitGroup

	for range 16 {
		wg.Go(func() {
			var out bytes.Buffer
			_ = capture.Tee(strings.NewReader(strings.Repeat(line, 50)), &out, path)
		})
	}

	wg.Wait()

	logged, _ := os.ReadFile(path)
	for i, l := range strings.Split(strings.TrimSuffix(string(logged), "\n"), "\n") {
		if l+"\n" != line {
			t.Fatalf("line %d is %d bytes, want whole lines", i, len(l))
		}
	}
}

func TestTeeWithAnUnwritableLogStillCopies(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	err := capture.Tee(strings.NewReader("kept\n"), &out, "/dev/null/log")
	if err == nil || out.String() != "kept\n" {
		t.Errorf("err = %v, out = %q", err, out.String())
	}
}

func TestReadTailStartsAtALine(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "log")
	_ = os.WriteFile(path, []byte("first line\nsecond\nthird\n"), 0o600)

	tail := runner.NewTail(100, 1000)
	if err := capture.ReadTail(path, 12, tail); err != nil {
		t.Fatal(err)
	}

	if got, want := tail.String(), "... (earlier output left out) ...\nthird\n"; got != want {
		t.Errorf("tail = %q, want %q", got, want)
	}

	empty := runner.NewTail(10, 100)
	if err := capture.ReadTail(path+".missing", 10, empty); err != nil || empty.String() != "" {
		t.Errorf("missing log: %v, %q", err, empty.String())
	}
}
