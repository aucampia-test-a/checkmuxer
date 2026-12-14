package spec_test

import "testing"

func TestPythonExample(t *testing.T) {
	t.Parallel()

	runToolExample(t, toolExample{
		requires:    []string{"python3"},
		example:     "python",
		all:         []string{"python3", "checks.py"},
		checks:      exampleChecks(),
		failTool:    "sphinx-build",
		failChecks:  docsChecks(),
		session:     []string{"python3", "-c", "import checks; checks.docs_check()"},
		sessionName: "docs",
		sessionTool: "uv",
	})
}
