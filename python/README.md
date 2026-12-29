# bunny-cdn-sdk

[![PyPI](https://img.shields.io/pypi/v/bunny-cdn-sdk)](https://pypi.org/project/bunny-cdn-sdk/)

A typed Python SDK for the [Bunny CDN](https://bunny.net) REST API.

```bash
uv add bunny-cdn-sdk                              # add the SDK to your project
uvx --from 'bunny-cdn-sdk[cli]' bunnycdn --help   # run the bunnycdn CLI without installing
uv tool install 'bunny-cdn-sdk[cli]'              # or install it on your PATH
```

<details>
<summary>Table of contents</summary>

- [Scope](#scope)
- [Quick start](#quick-start)
- [CoreClient](#coreclient)
- [StorageClient](#storageclient)
- [ShieldClient](#shieldclient)
- [PartnerClient](#partnerclient)
- [LoggingClient](#loggingclient)
- [Retry](#retry)
- [Exceptions](#exceptions)
- [CLI](#cli)
- [Requirements](#requirements)

</details>

## Scope

Covered: pull zones, edge rules, load balancers, storage zones and files, DNS, Shield, request logs, the Partner Portal, scoped API keys, purge, statistics, billing, and managing video libraries. The CLI covers the most common of these.

Not covered: users, account audit logs, search, affiliates, Origin Errors, Edge Scripting, Magic Containers, and Stream beyond video libraries.

## Quick start

```python
from bunny_cdn_sdk import CoreClient, StorageClient

# Core API — pull zones, storage zones, DNS, video libraries
core = CoreClient(api_key="account-api-key")
zones = core.list_pull_zones()  # returns a list directly

# Storage API — file operations
storage = StorageClient(
    zone_name="my-zone",
    password="zone-password",
    region="ny",  # default: falkenstein
)
storage.upload("path/to/file.txt", b"hello")
storage.download("path/to/file.txt")
storage.list("path/")
storage.delete("path/to/file.txt")
```

Results are plain dicts, typed for your editor and type checker with `TypedDict`s generated from Bunny's OpenAPI specs (`bunny_cdn_sdk.models.core`, `.shield`, `.partner`, `.logging`, `.storage`). The types aren't enforced: Bunny's specs don't always match its API, so every key is optional. To see where a response differs from its spec type, enable debug logging:

```python
import logging

logging.basicConfig()
logging.getLogger("bunny_cdn_sdk").setLevel(logging.DEBUG)
```

The CLI does the same with `--debug`, on stderr. Failed requests, network errors and retries are logged too, with secrets replaced by `***`. [LOGGING.md](https://github.com/yolabingo/bunny-cdn-sdk/blob/main/python/docs/LOGGING.md) lists every event and shows JSON and structlog setups.

## CoreClient

```python
core = CoreClient(api_key="...")
```

**Pull Zones**
```python
core.list_pull_zones()
core.get_pull_zone(id)
core.create_pull_zone(**kwargs)
core.update_pull_zone(id, **kwargs)
core.delete_pull_zone(id)
core.purge_pull_zone_cache(id)
core.add_custom_hostname(id, hostname)
core.remove_custom_hostname(id, hostname)
core.add_blocked_ip(id, ip)
core.remove_blocked_ip(id, ip)
core.get_pull_zone_tags(id)
core.add_pull_zone_tags(id, [{"Key": "env", "Value": "prod"}])
core.remove_pull_zone_tags(id, ["env"])
core.list_tagged_pull_zones(key="env")
core.iter_tagged_pull_zones(key="env")  # all pages
```

**Edge Rules**
```python
core.add_or_update_edge_rule(pull_zone_id, **kwargs)
core.delete_edge_rule(pull_zone_id, edge_rule_id)
core.set_edge_rule_enabled(pull_zone_id, edge_rule_id, enabled)
# No list endpoint: read rules from core.get_pull_zone(id)["EdgeRules"]
```

**Load Balancers**
```python
core.list_load_balancers(page=1, count=50)
core.get_load_balancer(id)
core.create_load_balancer(**kwargs)
core.update_load_balancer(id, **kwargs)
core.delete_load_balancer(id)
core.add_origin_group(lb_id, **kwargs)
core.update_origin_group(lb_id, group_id, **kwargs)
core.delete_origin_group(lb_id, group_id)
core.add_origin(lb_id, group_id, **kwargs)
core.update_origin(lb_id, group_id, origin_id, **kwargs)
core.delete_origin(lb_id, group_id, origin_id)
core.get_load_balancer_statistics(id, **kwargs)
core.get_load_balancer_pull_zones(id, **kwargs)
core.get_load_balancer_account_statistics(**kwargs)
core.get_load_balancer_usage(id, **kwargs)
```

**Scoped API Keys**
```python
core.list_scoped_api_keys()
core.iter_scoped_api_keys()  # all pages
core.get_scoped_api_key_permissions()
core.get_scoped_api_key(id)
core.create_scoped_api_key(Name="ci", Permissions=[...])  # Name sent as ci-<8 random a-z0-9>; returns Id and Key (shown once)
core.copy_scoped_api_key(id, Name="ci-2", append_name_hash=False)  # names: a-z, 0-9, -; start alphanumeric
core.delete_scoped_api_key(id)
```

**Storage Zones**
```python
core.list_storage_zones()
core.iter_storage_zones()  # all pages
core.get_storage_zone(id)
core.create_storage_zone(**kwargs)
core.update_storage_zone(id, **kwargs)
core.delete_storage_zone(id)
```

**DNS Zones**
```python
core.list_dns_zones()
core.iter_dns_zones()  # all pages
core.get_dns_zone(id)
core.create_dns_zone(**kwargs)
core.update_dns_zone(id, **kwargs)
core.delete_dns_zone(id)
core.add_dns_record(zone_id, **kwargs)
core.update_dns_record(zone_id, record_id, **kwargs)
core.delete_dns_record(zone_id, record_id)
core.resolve_dns_zone(domain)
```

**Video Libraries**
```python
core.list_video_libraries()
core.iter_video_libraries()  # all pages
core.get_video_library(id)
core.create_video_library(**kwargs)
core.update_video_library(id, **kwargs)
core.delete_video_library(id)
```

**Utilities**
```python
core.purge_url(url)
core.get_statistics(**kwargs)
core.get_billing()
core.list_countries()
core.list_regions()
```

**Concurrent batch fetch**
```python
# Fetch specific pull zones concurrently by ID
zones = core.get_pull_zones([123, 456, 789])

# Or iterate through all pull zones across pages
for zone in core.iter_pull_zones():
    print(zone["Name"])
```

## StorageClient

```python
from bunny_cdn_sdk import StorageClient

storage = StorageClient(
    zone_name="my-zone",
    password="zone-password",
    region="falkenstein",  # or: de, ny, la, sg, syd, uk, se, br, jh
)

storage.upload(path: str, data: bytes | BinaryIO, content_type: str | None = None)
storage.download(path: str) -> bytes
storage.delete(path: str)
storage.list(path: str) -> list[StorageObject]
```

## ShieldClient

```python
from bunny_cdn_sdk import ShieldClient

shield = ShieldClient(api_key="account-api-key")
shield.list_shield_zones()  # returns {"data": [...], "page": {...}, "error": ...}
for rule in shield.iter_rate_limits(zone_id):  # iter_* unwraps "data"
    print(rule)
```

Shield methods return the response envelope as-is. Use `iter_*` to get the items directly.

**Shield Zones**
```python
shield.list_shield_zones(page=1, per_page=10)
shield.iter_shield_zones(per_page=100)
shield.get_shield_zone(id)
shield.get_shield_zone_by_pull_zone(pull_zone_id)
shield.create_shield_zone(pull_zone_id, **kwargs)
shield.update_shield_zone(shield_zone_id, **kwargs)
```

**WAF**
```python
shield.list_waf_rules(zone_id)
shield.list_waf_profiles()
shield.get_waf_enums()
shield.get_waf_engine_config()
shield.list_triggered_waf_rules(zone_id)
shield.review_triggered_waf_rule(zone_id, rule_id, action)
shield.list_custom_waf_rules(zone_id, page=1, per_page=10)
shield.iter_custom_waf_rules(zone_id, per_page=100)
shield.get_custom_waf_rule(id)
shield.create_custom_waf_rule(shield_zone_id, **kwargs)
shield.update_custom_waf_rule(id, **kwargs)
shield.delete_custom_waf_rule(id)
```

**Rate Limits**
```python
shield.list_rate_limits(zone_id, page=1, per_page=10)
shield.iter_rate_limits(zone_id, per_page=100)
shield.get_rate_limit(id)
shield.create_rate_limit(shield_zone_id, **kwargs)
shield.update_rate_limit(id, **kwargs)
shield.delete_rate_limit(id)
```

**Access Lists**
```python
shield.list_access_lists(zone_id)
shield.get_access_list(zone_id, id)
shield.create_access_list(zone_id, **kwargs)
shield.update_access_list(zone_id, id, **kwargs)
shield.update_access_list_configuration(zone_id, id, **kwargs)
shield.delete_access_list(zone_id, id)
```

**Bot Detection, Event Logs, Metrics**
```python
shield.get_bot_detection(zone_id)
shield.update_bot_detection(zone_id, **kwargs)
shield.get_event_logs(zone_id, date, continuation_token)  # date is MM-dd-yyyy
shield.search_event_logs(zone_id, **kwargs)
shield.get_metrics_overview(zone_id)
```

## PartnerClient

Bunny has two kinds of API key. Every client except `PartnerClient` takes your **account API key**. `PartnerClient` takes the **partner API key**: the API key of your partner account, found under **API Keys** in that account's settings.

```python
from bunny_cdn_sdk import PartnerClient

partner = PartnerClient(api_key="partner-api-key")
partner.list_customers()
partner.create_customer(
    "jane@example.com", FirstName="Jane"
)  # extra kwargs use the spec's PascalCase names
partner.invite_customer("jane@example.com")
partner.get_customer_overview(customer_user_id)
partner.get_partner_overview()
partner.get_audit_log(customer_user_id, "2026-01-31", resource_type=["PullZone"], limit=100)
for entry in partner.iter_audit_log(customer_user_id, "2026-01-31"):  # all pages
    ...
partner.get_contract()
partner.get_customer_billing(customer_user_id)
partner.download_invoice_pdf(customer_user_id, billing_record_id)  # bytes
partner.get_customer_pricing(customer_user_id)
partner.get_partner_pricing()
partner.list_customer_products(customer_user_id)
partner.set_customer_product(customer_user_id, product_id, enabled=True)
```

## LoggingClient

```python
from bunny_cdn_sdk import LoggingClient

client = LoggingClient(api_key="account-api-key")
for entry in client.iter_logs(pz_id, **{"from": "2026-11-05T00:00:00Z"}, status="5xx"):
    print(entry)
```

**Request Logs**
```python
client.get_logs(pull_zone_id, **params)  # one page: {"data", "pagination", "query"}
client.iter_logs(pull_zone_id, limit=1000, **params)  # yields every entry
```

`from` is a Python keyword, so pass it through `**{"from": ...}`. Logs are kept for 3 days and a `from`/`to` window can span at most 3 days.

## Retry

```python
from bunny_cdn_sdk import CoreClient, RetryTransport
import httpx2

transport = RetryTransport(httpx2.HTTPTransport(), max_retries=5, backoff_base=0.5)
core = CoreClient(api_key="...", client=httpx2.Client(transport=transport))
```

Or via constructor shorthand:

```python
core = CoreClient(api_key="...", max_retries=5, backoff_base=0.5)
```

Retries are off by default. When on, the SDK retries `429 Too Many Requests` (honouring `Retry-After`, up to 60 seconds) and connection failures for any request, and `5xx` errors and timeouts only for GET, HEAD, OPTIONS and DELETE, which are safe to repeat. An upload from an open file is retried only if the connection failed, because its body can't be sent twice; pass `bytes` to retry it on 429 too. Uses exponential backoff with jitter.

## Exceptions

```
BunnySDKError
├── BunnyAPIError
│   ├── BunnyAuthenticationError  # 401
│   ├── BunnyNotFoundError        # 404
│   ├── BunnyRateLimitError       # 429
│   └── BunnyServerError          # 5xx
└── BunnyConnectionError
    └── BunnyTimeoutError
```

```python
from bunny_cdn_sdk import BunnyAPIError, BunnyAuthenticationError

try:
    core.get_pull_zone(id=99999)
except BunnyAuthenticationError:
    print("Invalid API key")
except BunnyAPIError as e:
    print(f"API error {e.status_code}: {e}")
```

## CLI

The CLI needs the `[cli]` extra. Run it without installing, with [`uvx`](https://docs.astral.sh/uv/guides/tools/) (it caches the environment, so later runs are fast):

```bash
export BUNNY_API_KEY=...
uvx --from 'bunny-cdn-sdk[cli]' bunnycdn pull-zone list
uvx --from 'bunny-cdn-sdk[cli]@latest' bunnycdn --version   # refresh to the newest release
uvx --from 'bunny-cdn-sdk[cli]==2.11.2' bunnycdn --help     # pin a version (e.g. in CI)
```

Or install it as a tool, so `bunnycdn` is on your PATH:

```bash
uv tool install 'bunny-cdn-sdk[cli]'
bunnycdn pull-zone list
uv tool upgrade bunny-cdn-sdk      # update later
uv tool uninstall bunny-cdn-sdk
```

```
bunnycdn --api-key ACCOUNT_KEY COMMAND
bunnycdn --partner-api-key PARTNER_KEY partner COMMAND

CDN:
  pull-zone      Manage pull zones (edge rules under `pull-zone edge-rule`)
  purge          Purge a URL from CDN cache
  stats          CDN statistics per pull zone
  logs           Show CDN request logs for a pull zone
Storage:
  storage-zone   Manage storage zones
  storage        Upload, download, list, delete files
DNS & Load Balancing:
  dns-zone       Manage DNS zones
  load-balancer  Manage load balancers, origin groups and origins
Stream:
  video-library  Manage video libraries
Security:
  shield         Shield zones, WAF, rate limits, access lists, bot detection, event logs, metrics
Account:
  billing        Account billing summary
  api-key        Scoped API keys: list, permissions, create, copy, delete
Partner (uses --partner-api-key):
  partner        Partner Portal: customers, billing, invoices, pricing, audit logs, products
CLI LLM Tools:
  schema         Every command, option and env var as JSON (for scripts and AI agents)
  docs           The full command reference as Markdown
```

[CLI.md](https://github.com/yolabingo/bunny-cdn-sdk/blob/main/python/docs/CLI.md) describes every command and option.

Set the credentials with env vars. `partner` commands need the **partner API key**; the fallback to `BUNNY_API_KEY` works only when that key belongs to the partner account.

```bash
export BUNNY_API_KEY=your-account-api-key          # every command except `partner`
export BUNNY_PARTNER_API_KEY=your-partner-api-key  # `partner` commands only; falls back to BUNNY_API_KEY
export BUNNY_STORAGE_KEY=your-storage-password
export BUNNY_STORAGE_ZONE=your-zone-name
export BUNNY_STORAGE_REGION=falkenstein

bunnycdn pull-zone list
bunnycdn storage list path/
bunnycdn --output-format json pull-zone list       # JSON on stdout
bunnycdn --output-format jsonl pull-zone list      # JSON Lines on stdout: one zone per line
bunnycdn --output-format json-file pull-zone list  # JSON in a new temp file; prints its path
bunnycdn --output-format json-file --output-file zones.json pull-zone list  # JSON in zones.json; prints its path
```

### AI agents

`bunnycdn schema` lists every command and parameter as JSON, `--output-format json` returns JSON, and errors come back as JSON with a `retryable` flag. [`llms.txt`](https://github.com/yolabingo/bunny-cdn-sdk/blob/main/llms.txt) is an index of the docs.

Two [Agent Skills](https://agentskills.io/specification) are in the repo: [`bunnycdn-cli`](https://github.com/yolabingo/bunny-cdn-sdk/blob/main/.github/skills/bunnycdn-cli/SKILL.md) for using the CLI safely, and [`bunny-cdn-sdk-logging`](https://github.com/yolabingo/bunny-cdn-sdk/blob/main/.claude/skills/bunny-cdn-sdk-logging/SKILL.md) for debugging failed calls. Install them in your project with the [GitHub CLI](https://cli.github.com/manual/gh_skill_install) (2.90+), or copy the folders:

```bash
gh skill install yolabingo/bunny-cdn-sdk .github/skills/bunnycdn-cli --agent claude-code   # or codex, cursor, ...
gh skill install yolabingo/bunny-cdn-sdk .claude/skills/bunny-cdn-sdk-logging --agent claude-code
```

`gh` installs from `main`. To match an installed CLI, add its version to the path: `bunnycdn-cli@v2.11.2`.

### Scripts and other machine use

- **Output:** pass `--output-format` before the command, or set `BUNNY_OUTPUT_FORMAT`:
  - `human` (default): tables and text.
  - `json`: JSON on stdout.
  - `jsonl`: one compact JSON object per line.
  - `json-file`: JSON in the file that `--output-file PATH` names (it must end in `.json`), or in a new temp file, which isn't deleted automatically. Only the path is printed.
- **Errors** go to stderr. With a JSON format, an error is one JSON line and exits 1:
  `{"error": {"code": "rate_limited", "message": "Rate limited. Try again later.", "status": 429, "retryable": true}}`.
  `retryable` is true for rate limits, 5xx errors, timeouts and connection errors. Codes: `authentication_failed`, `not_found`, `rate_limited`, `server_error`, `api_error`, `timeout`, `connection_error`, `sdk_error`, `invalid_argument`, `missing_api_key`, `missing_storage_auth`, `output_error`. Bad usage exits 2 with plain text.
- **Dates** take `YYYY-MM-DD`, an ISO timestamp (UTC if it has no zone), or a relative time: `now`, `today`, `yesterday`, `30m`, `24h`, `7d`, `2w`. Statistics default to the last 7 days, and `logs` to the last 24 hours.
- **Plain text:** `NO_COLOR=1` drops colours, which also happens when stdout isn't a terminal. `BUNNY_PLAIN_HELP=1` drops the boxes in `--help`.

```bash
export NO_COLOR=1 BUNNY_PLAIN_HELP=1
bunnycdn --output-format json partner customer list | jq -r '.[].Email'
jq . "$(bunnycdn --output-format json-file partner customer list)"
bunnycdn schema | jq -r '.commands[].command'   # every command
```

## Requirements

Python 3.12+, [httpx2](https://www.python-httpx2.org/) and [structlog](https://www.structlog.org/). The `cli` extra adds [cyclopts](https://cyclopts.readthedocs.io/) and [rich](https://rich.readthedocs.io/).
