package spec_test

import (
	"strings"
	"testing"
)

func TestShellExample(t *testing.T) {
	t.Parallel()

	t.Run("checks.sh", func(t *testing.T) {
		t.Parallel()

		runToolExample(t, toolExample{
			requires:   []string{"bash"},
			example:    "shell",
			all:        []string{"./checks.sh"},
			checks:     exampleChecks(),
			failTool:   "sphinx-build",
			failChecks: docsChecks(),
		})
	})

	// Each shell runs the checks that need no pipefail together, and each
	// check of several commands on its own.
	shells := [][]string{{"bash", "--posix"}, {"busybox", "sh"}, {"dash"}}

	for _, shell := range shells {
		t.Run(strings.Join(shell, " "), func(t *testing.T) {
			t.Parallel()

			run := func(checks ...string) []string {
				return append(append(append([]string{}, shell...), "./checks.sh"), checks...)
			}

			t.Run("one command each", func(t *testing.T) {
				t.Parallel()

				checks := exampleChecks()
				for _, name := range docsChecks() {
					delete(checks, name)
				}

				runToolExample(t, toolExample{
					requires:   shell[:1],
					example:    "shell",
					all:        run("lint", "typecheck", "test", "shellcheck"),
					checks:     checks,
					failTool:   "mypy",
					failChecks: []string{"typecheck"},
				})
			})

			for _, name := range docsChecks() {
				t.Run(name, func(t *testing.T) {
					t.Parallel()

					tool := toolExample{
						requires:    shell[:1],
						example:     "shell",
						all:         run(name),
						checks:      map[string]string{name: docsDone},
						failTool:    "sphinx-build",
						failChecks:  []string{name},
						session:     run(name),
						sessionName: name,
						sessionTool: "uv",
					}
					if name == "docs" {
						tool.pipefailShell = shell
					}

					runToolExample(t, tool)
				})
			}
		})
	}
}
