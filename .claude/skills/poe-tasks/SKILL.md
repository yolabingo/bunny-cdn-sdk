---
name: poe-tasks
description: Run, add, or change poethepoet (poe) tasks in the bunny-cdn-sdk repo. Use whenever you are about to run tests, lint, type-check, build, version-bump, release, or fetch API specs here (check for a poe task before calling pytest/ruff/ty/uv build directly), and whenever editing [tool.poe.tasks] in python/pyproject.toml or the task list in docs/BUILD.md, even if the user just says "add a command for X" or "make a script runnable".
---

# Poe tasks in bunny-cdn-sdk

Poe tasks live in `[tool.poe.tasks]` in `python/pyproject.toml` and run as `uv run poe <task>` from `python/`. Paths here are relative to the repo root. To run a task, `uv run poe` lists them; you need the steps below only to add or change one.

Tasks for the whole repo or for Go are mise tasks, in the three `.mise.toml` files. A mise task in `python/.mise.toml` calls the poe task and doesn't repeat its commands.

## Step 1: Load the upstream guidance

```bash
bash .claude/skills/poe-tasks/scripts/fetch_upstream.sh
```

This fetches the poe maintainers' own skill and prints its path, its version, the installed poe version and its files. Read its `SKILL.md`, then the reference files that fit the task (`creating-tasks.md` before you create or restructure one). If upstream is newer than the installed poe, check that a feature exists before you use it.

If the fetch fails, say so and use https://poethepoet.natn.io.

## Step 2: Follow this repo's conventions

These take precedence over upstream advice.

- **Group tasks** under the `# --- section ---` headers. Explain a task in its one-line `help`, which every task needs, not in a comment.
- **List each task in docs/BUILD.md** as `uv run poe <name>`; `python/tests/test_build_docs.py` fails otherwise.
- **Commands inside a task** call tools bare (`ruff check …`), because poe runs them in the project environment.
- **Scripts** go in `python/tools/` and run as `python tools/<script>.py`.
- **Release tasks** (`release`, `release-tag`) publish to PyPI. Don't run or change them unless the user asks.
- **Dependencies**: `uv add --dev …`, then `uv run poe test-audit`. Ignore a finding only when the user agrees, and record why.

## Step 3: Verify

```bash
uv run poe --help <task>   # parses, and the help text reads well
uv run poe -d <task>       # dry run: shows the exact command
uv run poe <task>          # run it, unless it releases
```
