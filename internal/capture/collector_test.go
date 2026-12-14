package capture_test

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/aucampia/checkmuxer/internal/capture"
)

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.b.String()
}

func mkfifos(t *testing.T, names ...string) []string {
	t.Helper()

	dir := t.TempDir()
	paths := make([]string, len(names))

	for i, n := range names {
		paths[i] = filepath.Join(dir, n)
		if err := unix.Mkfifo(paths[i], 0o600); err != nil {
			t.Fatal(err)
		}
	}

	return paths
}

func write(t *testing.T, path, text string) {
	t.Helper()

	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}

	_, _ = f.WriteString(text)
	_ = f.Close()
}

func TestCollectorReadsEverythingAcrossPausesAndWriters(t *testing.T) {
	t.Parallel()

	fifos := mkfifos(t, "stdout", "stderr")
	logPath := filepath.Join(t.TempDir(), "log")

	var out, errOut syncBuffer

	stop := make(chan struct{})
	done := make(chan error)

	go func() {
		done <- capture.Collector{
			Streams: []capture.Stream{{FIFO: fifos[0], Echo: &out}, {FIFO: fifos[1], Echo: &errOut}},
			Log:     logPath,
			Stop:    stop,
		}.Run()
	}()

	write(t, fifos[0], "one\n")
	time.Sleep(600 * time.Millisecond)
	write(t, fifos[1], "warn\n")
	write(t, fifos[0], "two, no newline")
	close(stop)

	if err := <-done; err != nil {
		t.Fatal(err)
	}

	logged, _ := os.ReadFile(logPath)
	if out.String() != "one\ntwo, no newline" || errOut.String() != "warn\n" {
		t.Errorf("echoed %q and %q", out.String(), errOut.String())
	}

	for _, line := range []string{"one\n", "warn\n", "two, no newline\n"} {
		if !bytes.Contains(logged, []byte(line)) {
			t.Errorf("log = %q, want %q", logged, line)
		}
	}
}

func TestCollectorStopsWhenItsScopeIsGone(t *testing.T) {
	t.Parallel()

	fifos := mkfifos(t, "stdout")

	var gone atomic.Bool

	done := make(chan error)

	go func() {
		done <- capture.Collector{
			Streams: []capture.Stream{{FIFO: fifos[0], Echo: &syncBuffer{}}},
			Log:     filepath.Join(t.TempDir(), "log"),
			Stop:    make(chan struct{}),
			Gone:    gone.Load,
		}.Run()
	}()

	write(t, fifos[0], "x\n")
	gone.Store(true)

	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the collector didn't stop when its scope was gone")
	}
}
