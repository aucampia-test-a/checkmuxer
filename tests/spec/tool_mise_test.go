package spec_test

import "testing"

// mise runs validate's tasks in parallel with their output prefixed, which
// is the case where begin --fifo's collector must hold no pipe.
func TestMiseExample(t *testing.T) {
	t.Parallel()

	runToolExample(t, toolExample{
		requires: []string{"mise", "bash"},
		example:  "mise",
		env: func(dir string) []string {
			return []string{"MISE_TRUSTED_CONFIG_PATHS", dir, "MISE_YES", "1"}
		},
		all:         []string{"mise", "run", "--continue-on-error", "validate"},
		checks:      exampleChecks(),
		failTool:    "sphinx-build",
		failChecks:  docsChecks(),
		session:     []string{"mise", "run", "docs-fifo"},
		sessionName: "docs-fifo",
		sessionTool: "uv",
	})
}
