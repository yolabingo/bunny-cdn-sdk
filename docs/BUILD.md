# Build & Development Guide

`mise` is the entry point for both SDKs. Its Python tasks call `poe` tasks, which run from `python/`. Paths here are relative to the repo root.

- **`uv`**: Python packages and environments
- **`poe`**: Python tasks
- **`prek`**: git hooks for the whole repo
- **`mise`**: routine tasks, and the tools that are not Python packages, pinned in the three `.mise.toml` files with checksums in `mise.lock`
- **GitHub Actions**: calls `poe` and `mise`

## Quick Start

```bash
mise trust --all    # Once per clone: allow the three .mise.toml files
mise run install    # Install every tool and dependency
mise run check      # Run every check that CI requires, for both SDKs
```

## mise tasks

`mise tasks --all` lists them. `mise run //golang:test` anywhere is the same as `mise run test` in `golang/`.

| Task | Whole repo | Python only | Go only |
|---|---|---|---|
| Install | `install` | `//python:install` | |
| Format and auto-fix | `fmt` | `//python:fmt` | `//golang:fmt` |
| Lint | `lint` | `//python:lint` | `//golang:lint` |
| Test | `test` | `//python:test` | `//golang:test` |
| All required checks | `check` | `//python:check` | `//golang:check` |
| Known vulnerabilities | `audit` | `//python:audit` | `//golang:audit` |
| Update dependencies | `deps:update` | `//python:deps:update` | `//golang:deps:update` |
| Regenerate the models | `generate` | `//python:generate` | `//golang:generate` |
| Check or update Bunny's specs | `specs:check`, `specs:update` | | |
| Bump the version | | `//python:version:bump <patch\|minor\|major>` | |
| Release | | `//python:release:pr`, `//python:release:tag` | |

`//python:typecheck`, `//python:docs`, `//python:build` and `//python:test:smoke` are Python-only. Tasks that push, publish or change a real account ask first.

## Dependency updates

```bash
mise run deps:update            # Everything: the three tasks below
mise run deps:update:repo       # arbitre, uv, prek hook revs and Action SHA pins
mise run //python:deps:update   # python/uv.lock and git-cliff
mise run //golang:deps:update   # Go, golangci-lint, jq, oapi-codegen and govulncheck; then regenerates golang/models/
```

A second run makes no changes. Every update obeys the 3-day cooldown (`exclude-newer`, `minimum_release_age`, `--cooldown-days`, `--min-age`). uv stays on its current minor version, because a new one also needs a new `uv_build` bound in `python/pyproject.toml`. The [`dependency-updates` skill](../.claude/skills/dependency-updates/SKILL.md) has the full procedure, with the API spec updates.

## poe tasks

```bash
uv run poe                  # List them
uv run poe install-deps     # Install all dependency groups and extras

uv run poe lint-fix         # Apply ruff's fixes and format
uv run poe test-lint        # lint-fix, cli-docs, then prek on all files
uv run poe test-lint-check  # The same checks, but fails instead of fixing
uv run poe test-type        # ty
uv run poe test-audit       # Known vulnerabilities in python/uv.lock (also a prek hook)
uv run poe test-pytest      # Tests in parallel; fails under 80% coverage
uv run poe test-cov         # Tests with an HTML coverage report in python/htmlcov/
uv run poe test-all         # test-lint, test-type, api-types-check, test-pytest
uv run poe test-ci          # What CI runs: the same, with test-lint-check

uv run poe build            # Build the wheel and sdist into python/dist/
uv run poe cli-docs         # Regenerate python/docs/CLI.md from the CLI's docstrings and help text
uv run poe cli-docs-check   # Exit 1 if it is out of date

uv run poe api-specs        # Fetch Bunny's specs into docs/apis/, show what changed, then api-types
uv run poe api-specs-check  # Exit 1 if Bunny's specs changed
uv run poe api-types        # Regenerate python/src/bunny_cdn_sdk/models/
uv run poe api-types-check  # Exit 1 if the models are out of date
```

### Live smoke tests

`python/tests/smoke/` calls the real Bunny API and is left out of every other test run. Use a test account: a run creates a pull zone named `pytest-smoke-<epoch>-<hex>`, changes it, reads its stats and logs, and deletes it. The next run deletes leftovers more than an hour old.

```bash
BUNNYCDN_API_PYTEST=... uv run poe test-smoke        # or: op run -- uv run poe test-smoke
op read ... | uv run poe test-smoke --stdin          # key from stdin, or a hidden prompt on a terminal
```

The hostname test uses `<zone name>.smoke.test`, because Bunny refuses domains that belong to other accounts. Set `BUNNYCDN_PYTEST_DOMAIN` to use your own domain. Each request times out after 30 s and each test after 120 s.

## Version and changelog

```bash
uv run poe version        # Show the version
uv run poe version-patch  # X.Y.Z+1, then changelog
uv run poe version-minor  # X.Y+1.0, then changelog
uv run poe version-major  # X+1.0.0, then changelog
uv run poe changelog      # Regenerate python/CHANGELOG.md with git-cliff
```

git-cliff writes `python/CHANGELOG.md` from the commit titles on `main`, which are the PR titles, so don't edit it by hand. It lists only `feat`, `fix`, `perf`, `refactor` and breaking (`!`) changes, and skips the scope `golang`. Commit your change before you bump, so that it is in the new section.

## Release

Merging a PR that changes the Python version publishes it to PyPI:

```bash
git switch -c release-X.Y.Z origin/main
uv run poe version-patch       # or version-minor / version-major
uv run poe release             # test-all, commit the bump, push, open the PR
gh pr merge --auto --squash    # merges once the required checks pass
```

1. On `main`, CI's `release-tag` job creates `v<version>` if it doesn't exist.
2. The tag starts `publish.yml`, which checks that the tag is on `main` and matches the version, then publishes through OIDC trusted publishing.

Check it with `gh run list --workflow publish.yml -L 1`. To hold a release, turn auto-merge off (`gh pr merge --disable-auto`).

If `release-tag` didn't run, tag by hand from a clean, current `main`; this publishes too:

```bash
uv run poe release-tag
```

## API specs

`python/tools/fetch_api_specs.py` finds the specs in Bunny's [docs index](https://bunny.net/docs/_llms/api-reference.txt), so new APIs are picked up by themselves. `EXTRA_URLS` lists the ones the index leaves out (the Partner Portal).

`docs/apis/manifest.json` records each spec's URL, version, path count and hash. Bunny often leaves the version unchanged, so compare hashes. For readable `git diff` output, run once per clone: `git config diff.gzip.textconv "gzip -dc"`.

## Git hooks (prek)

`.pre-commit-config.yaml` has the hooks: ruff, file checks, private keys, no commits to `main`, `uv audit`, and lint for workflows and Dependabot (arbitre, zizmor). ruff comes from `python/uv.lock` and arbitre from mise.

```bash
uv run prek install            # Install the git hook
uv run prek run                # Staged files only
uv run prek run --all-files    # All files
```

## GitHub Actions Workflows

| Workflow | Trigger | Purpose |
|----------|---------|---------|
| `ci.yml` | Push/PR to `main` | The jobs below |
| `publish.yml` | Push of a `v*` tag (CI's `release-tag` job, or `poe release-tag`) | Check the tag is on `main` and matches the version, build, publish to PyPI via OIDC trusted publishing |
| `api-specs.yml` | Weekly (Monday) and manual | `uv run poe api-specs-check`: fails when Bunny's published specs differ from `docs/apis/`; then run `api-specs` locally |

`ci.yml` jobs:

| Job | Runs |
|---|---|
| `autofix` | `lint-fix` on PRs from this repo, and commits the result to the branch |
| `lint` | `test-lint-check`, `test-type`, `api-types-check`; `test-audit` without blocking |
| `test (3.12)`–`test (3.15)` | `test-pytest` |
| `golang` | `mise run check` in `golang/`; `audit` without blocking |
| `release-tag` | On `main`, after `lint` and `test`: tags a new version |

Actions are pinned to commit SHAs; `mise run deps:update:repo` updates them.

## Repository security settings

These live in GitHub's settings, not in the repo; this list is the record. Check them with `gh api repos/yolabingo/bunny-cdn-sdk` and the endpoints below.

| Setting | Value |
|---|---|
| Ruleset `main` | No deletion or force push; signed commits; changes through a PR (no approval needed); required checks `lint`, `test (3.12)`–`test (3.15)` and `golang` |
| Ruleset `release tags` | Only an admin or the autofix app can create, move or delete `v*` tags |
| Environment `pypi` | Deploys only from `v*` tags |
| Actions | Only GitHub-owned actions plus `astral-sh/setup-uv`, `jdx/mise-action`, `pypa/gh-action-pypi-publish`; every action must be pinned to a full commit SHA; workflow token read-only by default and may not approve PRs; outside contributors' runs need approval |
| Code security | Secret scanning with push protection, Dependabot alerts and security updates, CodeQL default setup (`actions`, `python`), private vulnerability reporting ([SECURITY.md](../SECURITY.md)) |

Renaming a CI job means updating the required checks. A new third-party action must be pinned and added to the allowed list (`actions/permissions/selected-actions`).

### Autofix GitHub App

`autofix` and `release-tag` push with a GitHub App's token, because a push with `GITHUB_TOKEN` starts no workflow. Without the app, both are skipped. To set it up:

1. Create a GitHub App: webhook off, repository permission **Contents: Read and write**, "Only on this account".
2. Generate a private key and install the app on this repository only.
3. `gh variable set AUTOFIX_APP_CLIENT_ID --body <client id>` and `gh secret set AUTOFIX_APP_PRIVATE_KEY < key.pem`; then delete the key file.
4. Add the app to the bypass list of the `release tags` ruleset, never of `main`.

Anyone who holds the private key can publish a release.

## Troubleshooting

- **`ty` can't resolve `cyclopts`**: run `uv run poe install-deps`.
- **prek can't find `arbitre`**: run `mise install`.
- **Conflict in `python/uv.lock`**: take either side, then run `uv lock` in `python/`.
