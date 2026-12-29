# bunny-cdn-sdk

Typed SDKs for the [Bunny CDN](https://bunny.net) (bunny.net) REST APIs: pull zones, storage, DNS, Shield, load balancers, request logs, video libraries and the Partner Portal.

| | What you get | How to use it |
|---|---|---|
| **[Python](python/README.md)** | SDK and the `bunnycdn` CLI | `uv add bunny-cdn-sdk` ([PyPI](https://pypi.org/project/bunny-cdn-sdk/)) |
| **[Go](golang/README.md)** | SDK | From this repository; it has no releases |

Run the Python CLI with [uv](https://docs.astral.sh/uv/guides/tools/), either without installing it or as an installed tool:

```bash
export BUNNY_API_KEY=your-account-api-key

# Run it without installing
uvx --from 'bunny-cdn-sdk[cli]' bunnycdn pull-zone list

# Or install it on your PATH
uv tool install 'bunny-cdn-sdk[cli]'
bunnycdn pull-zone list
```

`bunnycdn --help` lists the commands, and the [CLI section](python/README.md#cli) of the Python README describes them.

Both are generated and checked against the same copies of Bunny's OpenAPI specs, in [docs/apis/](docs/apis/).

To work on them, install [mise](https://mise.jdx.dev), then:

```bash
mise trust --all
mise run install
mise run check
```

[docs/BUILD.md](docs/BUILD.md) describes every task, CI and releases. [llms.txt](llms.txt) is an index for AI agents.
