# Security Policy

## Supported versions

Python: the latest release on PyPI. Go: the current `main` branch. Check that the problem is still there before you report it.

## Reporting a vulnerability

Report it privately through GitHub: **Security → Report a vulnerability** on this repository
(<https://github.com/yolabingo/bunny-cdn-sdk/security/advisories/new>).
Do not open a public issue for a vulnerability.

Include the SDK and version, what you did, what happened, and the impact.
You get an answer within 7 days, and credit in the advisory unless you ask not to be named.

## Secrets

Both SDKs redact API keys, passwords and tokens in their logs.
If you find a log line or exception that shows one, report it as a vulnerability.
