# Authentication: GITHUB_TOKEN, GitHub App or personal access token

Which credentials can create check runs, and what `checkmuxer setup app` can
automate. Read from GitHub's docs on 2026-12-11.

## What can create check runs

Only a GitHub App can create check runs: "To create a check run, you must use
a GitHub App. OAuth apps and authenticated users are not able to create a
check suite"
([Checks API](https://docs.github.com/en/rest/checks/runs#create-a-check-run)).
Fine-grained personal access tokens list the Checks API as a known gap
([managing personal access tokens](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)).
So a personal access token, classic or fine-grained, can't report checks at
all.

The Actions `GITHUB_TOKEN` is an installation token of the `github-actions`
app, which is why it can. Its check runs go into the first suite that app
has on the sha, which isn't always the workflow's own (see
[the gap analysis](gap-analysis.md)).

A GitHub App of checkmuxer's own gets a suite of its own on each sha, so its
check runs group under the app's name in the PR's checks list. They still
link to the workflow run through `details_url`.

## GitHub App setup

GitHub offers two ways to pre-fill an app registration.

**URL parameters**: a `GET` to `https://github.com/settings/apps/new` or
`https://github.com/organizations/ORG/settings/apps/new` with `name`, `url`,
`public`, `webhook_active`, permissions such as `checks=write`, and more
([registering with URL parameters](https://docs.github.com/en/apps/sharing-github-apps/registering-a-github-app-using-url-parameters)).
The user still clicks through, generates the private key by hand and copies
the app id.

**Manifest flow**: a `POST` form to the same URL with a `manifest` JSON
field and a `state`. GitHub redirects to the manifest's `redirect_url` with
a `code`, and `POST /app-manifests/{code}/conversions` returns the app's
`id`, `client_id`, `slug` and private key `pem`. All three steps must finish
within an hour
([registering from a manifest](https://docs.github.com/en/apps/sharing-github-apps/registering-a-github-app-from-a-manifest)).

The manifest flow automates the most. `checkmuxer setup app` would:

1. Listen on `127.0.0.1` on a free port, and open the browser at a local
   page that auto-submits the form, with `checks: write`,
   `security_events: write` and `metadata: read`, no webhook, and
   `redirect_url` pointing back at the listener.
2. Take the `code` from the redirect, check `state`, and convert it.
3. Write the private key to a file with mode `0600` and print the client id.
4. Print the app's install URL,
   `https://github.com/apps/SLUG/installations/new`, and the `gh secret set` and
   `gh variable set` commands that give a repository the key and client id. Run
   them only with `--apply`.

Whether `redirect_url` may be `http://127.0.0.1` isn't documented. Tried by
hand on 2026-12-11: GitHub accepts it. Not confirmed: the
docs only show the `POST` form, so a plain pre-filled link is only possible
with the URL parameter way.

## Using the app in a job

An installation token is minted by signing a JWT with the app's private key
(RS256, `iss` the client id, `exp` at most 10 minutes ahead), looking up the
installation with `GET /repos/{owner}/{repo}/installation`, and calling
`POST /app/installations/{id}/access_tokens`. The token lasts an hour
([JWT](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/generating-a-json-web-token-jwt-for-a-github-app),
[installation tokens](https://docs.github.com/en/rest/apps/apps#create-an-installation-access-token-for-an-app)).

checkmuxer could do this itself from `CHECKMUXER_APP_CLIENT_ID` and
`CHECKMUXER_APP_PRIVATE_KEY`, minting one token per process. That works
inside a container with no extra workflow step. The alternative is
`actions/create-github-app-token` in the workflow, passing the token in as
`CHECKMUXER_TOKEN`. Both can be supported, with `CHECKMUXER_TOKEN` taking
precedence over the app credentials, and both over `GITHUB_TOKEN`. A
separate `CHECKMUXER_TOKEN` also keeps the app token away from tools that
read `GITHUB_TOKEN`, such as mise.

Fork PRs get no secrets, so the app's key is missing there and checkmuxer
falls back to `GITHUB_TOKEN`, which is read-only there, and so to
passthrough.

## Personal access tokens

A fine-grained token can be pre-filled with
`https://github.com/settings/personal-access-tokens/new` and `name`,
`description`, `target_name`, `expires_in` and `PERMISSION=read|write`
([managing personal access tokens](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)).
No pre-fill for classic tokens is documented.

Since no such token can create check runs, `setup` won't make one: with the
app, a token has nothing left to do (see [decisions](../../decisions.md)).

## Commit statuses

The commit status API accepts personal access tokens and shows each status
under its `context` name in the PR. It has no output text or annotations,
only a state, a description of up to 140 characters and a target URL. It's
the fallback for reporting without an app, set aside for v1.
