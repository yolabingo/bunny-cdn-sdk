# bunny-cdn-sdk

Two SDKs for the Bunny CDN APIs: `python/` (with the CLI, published to PyPI) and `golang/` (SDK only, used from this repo, never tagged or published). Methods map 1:1 to Bunny's endpoints. Paths here are relative to the repo root.

## Workflow

- **Tasks**: `mise run <task>` for the whole repo, `//python:<task>` or `//golang:<task>` for one SDK; `mise tasks --all` lists them. The Python ones call poe tasks (`uv run poe <task>` from `python/`). Details: [docs/BUILD.md](docs/BUILD.md). Read the `poe-tasks` skill before changing a poe task.
- **Before finishing a change**: `mise run fmt`, then `mise run check` (all that CI requires).
- **Live smoke tests** (`uv run poe test-smoke`) create and delete a pull zone in a real account. Run them only when the user asks.
- **PRs**: enable auto-merge after opening one (`gh pr merge --auto --squash`), unless the user wants to hold or review it. The title becomes the changelog entry, so make it conventional and readable for users (`feat(cli): …`, `fix: …`).
- **Python version bump**: a PR that changes what `python/src/bunny_cdn_sdk/` does bumps the version once, from the one on `origin/main`, in its own `chore: release vX.Y.Z` commit that includes the regenerated `python/CHANGELOG.md` (never edit it by hand). `uv run poe version-patch` for fixes, `version-minor` for features, `version-major` for breaking changes. Skip it for formatting, tests, docs, tools, CI and Go.
- **Releases**: merging a version bump publishes to PyPI. Don't run `poe release` or `poe release-tag` unless asked.
- **Dependency and API spec updates**: use the `dependency-updates` skill.

## Python (`python/`)

- **Tools**: 3.12+. `uv` for everything: run `uv run <cmd>`, never bare python, pytest, ruff or ty, and never pip. `ty` for types.
- **Dependencies**: change them only with `uv add` / `uv remove`, with a `>=` lower bound. The one exception is deleting an emptied group and its `include-group` line.
- **HTTP**: httpx2 only. Scripts in `python/tools/` use only the standard library.
- **Return types**: plain `dict`s annotated with the generated TypedDicts in `python/src/bunny_cdn_sdk/models/`. No Pydantic, dataclasses or runtime validation; mismatches are only logged.
- **Signatures** match [python/docs/DESIGN.md](python/docs/DESIGN.md) exactly. Record each new method there.
- **Credentials**: one per client, never shared between clients.
- **Logging**: only through `bunny_cdn_sdk._log.log`, with snake_case event names and keyword fields. No `print`, direct `logging` or `structlog.configure` in `python/src/` (except the CLI's `--debug` setup). Never bypass the redaction. Build costly fields only under `debug_enabled()`. When an event changes, update [python/docs/LOGGING.md](python/docs/LOGGING.md) and the `bunny-cdn-sdk-logging` skill.

## Go (`golang/`)

- **Dependencies**: standard library only, which depguard enforces.
- **Lint**: a `//nolint` names its linter and gives a reason.
- **Methods**: one per endpoint, as in Python, with Go names (`GetDNSZone`). `testEndpoints` fails when a method has no test, or its request or types differ from the spec; list a deliberate difference in its `untyped` argument.
- **Retries, redaction and redirects** guard against double writes and leaked keys: keep their tests when you change them.
- **Commits**: use the scope `golang` (`feat(golang): …`), which keeps them out of the Python changelog.

## Bunny API specs (`docs/apis/`)

- **Source of truth** for paths, parameters and schemas: prefer them over memory or web search. They are gzipped, so query them: `gzip -dc docs/apis/core.json.gz | jq '.paths | keys'`.
- **Generated, never edited by hand**: the specs, `python/src/bunny_cdn_sdk/models/` and `golang/models/`. `mise run specs:update` refreshes all three. To change the output, edit `python/tools/gen_types.py` or `golang/internal/codegen/normalize.jq`, then run `mise run generate`.
- Bunny rarely bumps `info.version`: compare the hashes in `manifest.json`, or `git diff docs/apis/`.
