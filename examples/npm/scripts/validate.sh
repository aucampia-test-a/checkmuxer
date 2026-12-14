#!/bin/sh
# Runs every script, carrying on after a failure so every check reports,
# which chaining them with && wouldn't.
set -eu
status=0
for script in lint typecheck test shellcheck docs docs-fifo docs-eval; do
    npm run -s "${script}" || status=1
done
exit "${status}"
