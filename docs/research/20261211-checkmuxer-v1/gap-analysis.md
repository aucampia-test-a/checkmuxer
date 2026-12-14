# Gaps in gha-check-run.py

What signalsmith's `devtools/gha-check-run.py` does and doesn't do, read against
the plan in
[`20261211-checkmuxer-v1.md`](https://github.com/aucampia/checkmuxer/blob/ff9eb17e8f8db3d53041d7786686680e3657f0ea/docs/plans/complete/20261211-checkmuxer-v1.md),
so checkmuxer keeps what works and closes the gaps on purpose. Each gap names
what checkmuxer does about it.

## Interface changes for adopters

These change what signalsmith's Taskfile and workflow pass, so the switch is
one change in each adopter rather than a drop-in.

**Check name**: the script takes the name from `--data '{"task": NAME}'` and
otherwise uses `command[0]`, the full path. checkmuxer uses `--name`, then
`MISE_TASK_NAME` or `npm_lifecycle_event`, then the command's base name.
`--data` is dropped, since `task` is the only key ever read.

**SARIF flag**: `--output-is-sarif` becomes `--format sarif`, plus
`--code-scanning` to upload it.

**Environment**: `GHA_CHECK_HEAD_SHA`, `GHA_CHECK_STATE` and
`GHA_CHECK_DRY_RUN` become `CHECKMUXER_HEAD_SHA`, `CHECKMUXER_STATE_DIR` and
`CHECKMUXER_DRY_RUN`. The old names aren't read.

**State file**: `run_key` becomes `key`, and the file becomes a journal
in a state directory, `${RUNNER_TEMP}/checkmuxer` under Actions (see
[`state.md`](../../state.md)). The file only lives for one
job, so nothing has to migrate.

## Gaps

**No retries**: every API call is made once, with a 30 second timeout. A 5xx,
a secondary rate limit or a dropped connection loses that check run's
reporting. checkmuxer retries transient failures with backoff and honours
`Retry-After` and `X-RateLimit-Reset`.

**Partial error handling**: `URLError` and `OSError` are caught, but a
response that isn't JSON, or one without an `id`, raises and fails the job.
`finalize` also makes its API calls without checking that reporting is
enabled, so it fails differently from `run` when the head sha is missing.
checkmuxer treats every reporting failure the same way: log it, carry on,
never change the exit code.

**No signal handling**: a cancelled job sends SIGINT and then SIGTERM. The
script lets Python's default handlers kill it, so the child may outlive it
and the check run is left `in_progress` for `finalize` to cancel. checkmuxer
forwards signals to the child, waits for it, and completes the check run as
`cancelled` itself where there's time.

**Exit by signal**: a child killed by a signal gives Python a negative return
code, which `SystemExit` turns into an odd exit status. checkmuxer exits
`128 + N`, as a shell does.

**Line-buffered output**: the child's output is read a line at a time in text
mode, so a progress bar or a prompt without a newline shows late, and output
that isn't valid UTF-8 raises. checkmuxer copies bytes as they come and
decodes only the tail it sends to GitHub.

**stderr merged into stdout**: outside SARIF mode, stderr is folded into
stdout so the tail holds both. checkmuxer keeps them apart instead, as
[the decisions](../../decisions.md) say, so a redirect of either still
works.

**Conclusions**: only `success` and `failure`, plus `cancelled` from
`finalize`. checkmuxer adds `cancelled` from `run` on a signal, and leaves
`neutral`, `skipped` and `timed_out` until a caller needs them.

**Tail size**: 200 lines, cut to 60,000 characters, which stays under the
65,535 character limit on `output.text`. checkmuxer keeps the limits and
cuts at a line boundary.

**SARIF summary**: the first 50 results as a list, with no annotations. So
results show in the diff only through code scanning, which private
repositories without GitHub Advanced Security don't have. checkmuxer adds
annotations, in batches of 50 per request.

**SARIF that isn't SARIF**: stdout that doesn't parse falls back to the raw
tail, and the check run's conclusion is the exit code alone. It's still
uploaded, and code scanning rejects it. checkmuxer skips the upload and
fails the check run, since a tool asked for SARIF that didn't produce it is
broken.

**Check suite grouping**: check runs made with `GITHUB_TOKEN` attach to the
first check suite the `github-actions` app has on the sha. When another
workflow, such as a `pull_request_target` one, makes its suite first, the
check runs show under that workflow in the PR's checks list.
cookiecutter-python hit this and accepted it. A GitHub App's check runs go
in the app's own suite, which avoids it, as the
[auth research](auth.md) covers.

**Redundant fields**: the completing `PATCH` resends `name` and `head_sha`.
Harmless, and dropped.

**Dry run without ids**: in dry-run mode there is no check run id, so the
completing call is logged with a placeholder. checkmuxer's dry run hands out
fake ids, so the same code path runs.

**Summary format**: `finalize` writes a `- name: conclusion` list under
`## Tool results`. checkmuxer writes name, conclusion and duration, each name
linking to its check run.

**Install**: the script is copied into each repository and needs a Python 3
on the runner or in the container. checkmuxer is one static binary installed
through mise.

**Steps that aren't one command**: the prefix wraps one command, so
pipelines, scripts and multi-command tasks can't be reported. A private port of
the script left four tasks out for this, and the
[usage doc](../../usage.md#tool-specific-usage) shows the patterns
that cover them: a script on stdin, `sh -c`, and `begin`, `tee` and
`end`. `run` has to pass its stdin through to the child for the first.

## Learned in a private port

A private port of the script grew it further, and checkmuxer keeps what it
learned. Annotations replace the code
scanning upload there, since code scanning on private repositories needs GitHub
Code Security. They go 50 per request, since the API appends each batch.
Absolute `file://` paths, which ruff emits, are made relative to the checkout.
Columns are only sent on annotations that span one line, which is all the API
accepts. And `--output-format gitlab` reads GitLab Code Quality JSON, which ty
emits, as well as SARIF. So checkmuxer takes `--format sarif|gitlab` rather than
`--sarif`, and uploading to code scanning is a separate choice from annotating.

## Kept as is

The head sha from the workflow rather than `GITHUB_SHA`, the
`refs/pull/N/merge` to `refs/pull/N/head` rewrite for SARIF, no `category` in
the SARIF upload, `checkout_uri` set to the working directory, stdout not
echoed in SARIF mode, a SARIF result failing the check run even on exit 0,
passthrough outside Actions, and one `write()` per state record on an
`O_APPEND` file.
