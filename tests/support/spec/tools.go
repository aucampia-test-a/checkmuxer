package spec

import (
	"os"
	"os/exec"
	"testing"
)

// Require fails the test when a tool it runs is missing under CI, where
// every tool is installed, and skips it elsewhere, saying which tool.
func Require(t *testing.T, tools ...string) {
	t.Helper()

	for _, tool := range tools {
		if _, err := exec.LookPath(tool); err == nil {
			continue
		}

		if os.Getenv("CI") != "" {
			t.Fatalf("%s isn't installed, and CI should have every tool", tool)
		}

		t.Skipf("%s isn't installed", tool)
	}
}
