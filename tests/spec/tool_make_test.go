package spec_test

import "testing"

func TestMakeExample(t *testing.T) {
	t.Parallel()

	runToolExample(t, toolExample{
		requires:    []string{"make", "bash"},
		example:     "make",
		all:         []string{"make", "-s", "validate"},
		checks:      exampleChecks(),
		failTool:    "sphinx-build",
		failChecks:  docsChecks(),
		session:     []string{"make", "-s", "docs"},
		sessionName: "docs",
		sessionTool: "uv",
	})
}
