package spec_test

import "testing"

func TestNpmExample(t *testing.T) {
	t.Parallel()

	runToolExample(t, toolExample{
		requires: []string{"npm", "node", "bash"},
		example:  "npm",
		env: func(string) []string {
			return []string{"npm_config_update_notifier", "false", "npm_config_fund", "false"}
		},
		all:         []string{"npm", "run", "-s", "validate"},
		checks:      exampleChecks(),
		failTool:    "sphinx-build",
		failChecks:  docsChecks(),
		session:     []string{"npm", "run", "-s", "docs-eval"},
		sessionName: "docs-eval",
		sessionTool: "uv",
	})
}
