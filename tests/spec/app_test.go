package spec_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/aucampia/checkmuxer/internal/githubfake"
	"github.com/aucampia/checkmuxer/internal/githubfake/githubfaketest"
	"github.com/aucampia/checkmuxer/tests/support/spec"
)

// appRequests are the requests fake got on its GitHub App endpoints.
func appRequests(fake *githubfake.Server) []githubfake.Request {
	var reqs []githubfake.Request

	for _, r := range fake.Requests() {
		if strings.HasSuffix(r.Path, "/installation") || strings.HasPrefix(r.Path, "/app/") {
			reqs = append(reqs, r)
		}
	}

	return reqs
}

func runLint(t *testing.T, env spec.Env) spec.Result {
	t.Helper()

	return spec.Checkmuxer(t, spec.Options{Env: env}, "run", "--name", "lint", "--", "sh", "-c", "echo all good")
}

func TestRunReportsAsTheGitHubApp(t *testing.T) {
	t.Parallel()

	app, _ := spec.Apps(t)
	fake := spec.AppFake(t, app)

	res := runLint(t, spec.AppActionsEnv(t, fake, app))

	if res.ExitCode != 0 || spec.WithoutResultLines(res.Stderr) != "" {
		t.Fatalf("exit code = %d, stderr = %s", res.ExitCode, res.Stderr)
	}

	if run := onlyCheckRun(t, fake); run.Status != "completed" || run.Conclusion != "success" {
		t.Errorf("check run = %+v", run)
	}

	reqs := appRequests(fake)
	if len(reqs) != 2 || reqs[0].Path != "/repos/octo/repo/installation" || reqs[1].Path != "/app/installations/1/access_tokens" {
		t.Fatalf("GitHub App requests = %+v", reqs)
	}

	var body struct {
		Repositories []string `json:"repositories"`
	}
	if err := json.Unmarshal(reqs[1].Body, &body); err != nil || len(body.Repositories) != 1 || body.Repositories[0] != "repo" {
		t.Errorf("the token isn't limited to the repository: %s", reqs[1].Body)
	}
}

func TestRunTakesTheAppKeyWithEscapedNewlines(t *testing.T) {
	t.Parallel()

	app, _ := spec.Apps(t)
	fake := spec.AppFake(t, app)
	env := spec.AppActionsEnv(t, fake, app).With("CHECKMUXER_APP_PRIVATE_KEY", strings.ReplaceAll(app.KeyPEM, "\n", `\n`))

	if res := runLint(t, env); res.ExitCode != 0 || spec.WithoutResultLines(res.Stderr) != "" {
		t.Fatalf("exit code = %d, stderr = %s", res.ExitCode, res.Stderr)
	}

	onlyCheckRun(t, fake)
}

func TestRunPrefersTheAppToGitHubToken(t *testing.T) {
	t.Parallel()

	app, _ := spec.Apps(t)
	fake := spec.AppFake(t, app)
	// The fake turns GITHUB_TOKEN away, so only the app's token reports.
	env := spec.AppActionsEnv(t, fake, app).With("GITHUB_TOKEN", spec.Token)

	if res := runLint(t, env); res.ExitCode != 0 || spec.WithoutResultLines(res.Stderr) != "" {
		t.Fatalf("exit code = %d, stderr = %s", res.ExitCode, res.Stderr)
	}

	onlyCheckRun(t, fake)
}

func TestRunPrefersCheckmuxerTokenToTheApp(t *testing.T) {
	t.Parallel()

	app, _ := spec.Apps(t)
	fake := spec.AppFake(t, app)
	env := spec.AppActionsEnv(t, fake, app).With("CHECKMUXER_TOKEN", spec.InstallationToken)

	if res := runLint(t, env); res.ExitCode != 0 || spec.WithoutResultLines(res.Stderr) != "" {
		t.Fatalf("exit code = %d, stderr = %s", res.ExitCode, res.Stderr)
	}

	onlyCheckRun(t, fake)

	if reqs := appRequests(fake); len(reqs) != 0 {
		t.Errorf("minted a token though CHECKMUXER_TOKEN is set: %+v", reqs)
	}
}

func TestRunFallsBackToGitHubTokenWhenTheAppCantMint(t *testing.T) {
	t.Parallel()

	app, other := spec.Apps(t)
	// The fake knows app, but the job has the other key.
	fake := githubfaketest.New(t, githubfake.Config{Token: spec.Token, AppClientID: spec.AppClientID, AppKey: &app.Key.PublicKey})
	env := spec.AppActionsEnv(t, fake, other).With("GITHUB_TOKEN", spec.Token)

	res := runLint(t, env)

	if res.ExitCode != 0 {
		t.Fatalf("exit code = %d, stderr = %s", res.ExitCode, res.Stderr)
	}

	if !strings.Contains(res.Stderr, "the GitHub App's token") || !strings.Contains(res.Stderr, "using GITHUB_TOKEN") {
		t.Errorf("stderr doesn't say it fell back: %s", res.Stderr)
	}

	onlyCheckRun(t, fake)
}

func TestRunWithAnAppThatCantMintAndNoGitHubTokenOnlyRuns(t *testing.T) {
	t.Parallel()

	app, other := spec.Apps(t)
	fake := spec.AppFake(t, app)

	res := spec.Checkmuxer(t, spec.Options{Env: spec.AppActionsEnv(t, fake, other)},
		"run", "--name", "lint", "--", "sh", "-c", "echo broken; exit 3")

	if res.ExitCode != 3 || res.Stdout != "broken\n" {
		t.Fatalf("exit code = %d, stdout = %q", res.ExitCode, res.Stdout)
	}

	if !strings.Contains(res.Stderr, "reporting is off") || !strings.Contains(res.Stderr, "the GitHub App's token") {
		t.Errorf("stderr doesn't say why reporting is off: %s", res.Stderr)
	}

	if runs := fake.CheckRuns(); len(runs) != 0 {
		t.Errorf("check runs = %+v, want none", runs)
	}
}

func TestBeginEndAndFinalizeReportAsTheGitHubApp(t *testing.T) {
	t.Parallel()

	app, _ := spec.Apps(t)
	fake := spec.AppFake(t, app)
	env := spec.AppActionsEnv(t, fake, app)

	res := spec.Shell(t, spec.Options{Env: env}, `
checkmuxer begin docs
echo built | checkmuxer tee docs
checkmuxer end docs 0
checkmuxer begin left-open
checkmuxer finalize
`)
	if res.ExitCode != 0 || spec.WithoutResultLines(res.Stderr) != "" {
		t.Fatalf("exit code = %d, stderr = %s", res.ExitCode, res.Stderr)
	}

	runs := fake.CheckRuns()
	if len(runs) != 2 || runs[0].Conclusion != "success" || runs[1].Conclusion != "cancelled" {
		t.Errorf("check runs = %+v, want docs succeeded and left-open cancelled", runs)
	}
}
