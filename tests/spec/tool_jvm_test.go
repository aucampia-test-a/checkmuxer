package spec_test

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/aucampia/checkmuxer/internal/githubfake"
	"github.com/aucampia/checkmuxer/tests/support/spec"
)

// jvmTimeout allows for a build that downloads its plugins and
// dependencies, which a cold cache does.
const jvmTimeout = 5 * time.Minute

// jvmSteps are the checks the Maven and Gradle examples make, in order.
func jvmSteps() []string { return []string{"build", "test", "checkstyle", "pmd", "package"} }

func TestMavenExample(t *testing.T) {
	t.Parallel()
	runJVMExample(t, "maven", "java", "mvn")
}

func TestGradleExample(t *testing.T) {
	t.Parallel()
	runJVMExample(t, "gradle", "java")
}

func jvmEnv(t *testing.T, fake *githubfake.Server) spec.Env {
	t.Helper()

	env := spec.ActionsEnv(t, fake)
	maps.Copy(env, spec.JVMCaches(t))

	return env
}

func runJVMExample(t *testing.T, example string, tools ...string) {
	t.Helper()

	if os.Getenv("CHECKMUXER_JVM_EXAMPLES") == "" {
		t.Skip("CHECKMUXER_JVM_EXAMPLES isn't set")
	}

	spec.Require(t, tools...)

	t.Run("every step passes as a check run of its own", func(t *testing.T) {
		t.Parallel()

		fake := spec.Fake(t)
		dir := spec.Example(t, example)

		res := spec.Run(t, spec.Options{Env: jvmEnv(t, fake), Dir: dir, Timeout: jvmTimeout}, "./checks.sh")
		if res.ExitCode != 0 {
			t.Fatalf("checks.sh: %+v", res)
		}

		runs := fake.CheckRuns()

		names := make([]string, 0, len(runs))

		for _, run := range runs {
			names = append(names, run.Name)

			if run.Status != "completed" || run.Conclusion != "success" {
				t.Errorf("%s = %s %s, want completed success: %+v", run.Name, run.Status, run.Conclusion, run.Output)
			}
		}

		if !slices.Equal(names, jvmSteps()) {
			t.Errorf("check runs = %q, want %q", names, jvmSteps())
		}

		if ups := fake.SARIFUploads(); len(ups) != 2 {
			t.Errorf("SARIF uploads = %d, want one each from Checkstyle and PMD", len(ups))
		}
	})

	t.Run("failing.patch fails the checkers with annotations", func(t *testing.T) {
		t.Parallel()

		fake := spec.Fake(t)
		dir := spec.Example(t, example)
		opts := spec.Options{Env: jvmEnv(t, fake), Dir: dir, Timeout: jvmTimeout}

		if res := spec.Run(t, opts, "git", "apply", "failing.patch"); res.ExitCode != 0 {
			t.Fatalf("git apply: %+v", res)
		}

		if res := spec.Run(t, opts, "./checks.sh"); res.ExitCode == 0 {
			t.Fatalf("checks.sh exited 0, want it to say a check failed: %+v", res)
		}

		for _, name := range jvmSteps() {
			run := checkRunNamed(t, fake, name)
			failing := name == "checkstyle" || name == "pmd"

			if (run.Conclusion == "failure") != failing {
				t.Errorf("%s = %s, want failure only for checkstyle and pmd: %+v", name, run.Conclusion, run.Output)
			}

			if !failing {
				continue
			}

			if len(run.Annotations) != 1 || !strings.HasSuffix(run.Annotations[0].Path, "src/main/java/com/example/greeter/Greeter.java") ||
				!strings.Contains(strings.ToLower(run.Annotations[0].Message), "empty catch block") {
				t.Errorf("%s's annotations = %+v, want one for the empty catch block in Greeter.java", name, run.Annotations)
			}
		}

		if ups := fake.SARIFUploads(); len(ups) != 2 {
			t.Errorf("SARIF uploads = %d, want one each from Checkstyle and PMD", len(ups))
		}
	})

	t.Run("outside Actions the steps run without reporting", func(t *testing.T) {
		t.Parallel()

		fake := spec.Fake(t)
		dir := spec.Example(t, example)
		env := jvmEnv(t, fake).With("GITHUB_ACTIONS", "")

		if res := spec.Run(t, spec.Options{Env: env, Dir: dir, Timeout: jvmTimeout}, "./checks.sh"); res.ExitCode != 0 {
			t.Fatalf("checks.sh: %+v", res)
		}

		if reqs := fake.Requests(); len(reqs) != 0 {
			t.Errorf("requests = %+v, want none outside Actions", reqs)
		}
	})
}
