# checkmuxer

Splits one monolithic CI job into fine-grained GitHub checks: it runs each step
of a Taskfile, script or other runner as its own check run, uploads SARIF to
code scanning, and closes out the checks a cancelled job leaves behind.

## Install

checkmuxer has no release yet. Build it from a checkout with Go:

```console
go build -o checkmuxer .
```

## Quick start

Try it against a fake GitHub API, with no GitHub involved:

```console
./checkmuxer github fake exec -- task validate
```

[`docs/usage.md`](docs/usage.md) shows how to wire it into a workflow and
into each kind of task runner.

## Troubleshooting

When checkmuxer runs the command but reports nothing, look in the job log,
where it says why it stopped reporting, such as an API request GitHub
refused. Otherwise it is missing one of the things it needs to report, which
[`docs/reporting.md`](docs/reporting.md) lists.

See [CONTRIBUTING.md](./CONTRIBUTING.md) to work on checkmuxer and
[SPEC.md](./SPEC.md) for its design.
