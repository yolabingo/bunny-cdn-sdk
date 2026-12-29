# Bunny CDN SDK for Go

A typed client for the [Bunny CDN](https://bunny.net) REST APIs. It needs Go 1.27 and has no dependencies outside the standard library. It covers the same endpoints as the [Python SDK](../python/README.md).

This module is used from this repository and has no releases. From another module in a checkout, point to it with a `replace`:

```bash
go mod edit -replace github.com/yolabingo/bunny-cdn-sdk/golang=../bunny-cdn-sdk/golang
go get github.com/yolabingo/bunny-cdn-sdk/golang
```

## Use

```go
import (
	bunnycdn "github.com/yolabingo/bunny-cdn-sdk/golang"
	"github.com/yolabingo/bunny-cdn-sdk/golang/models/core"
)

client := bunnycdn.NewCoreClient(apiKey, bunnycdn.WithMaxRetries(3))

zone, err := client.CreatePullZone(ctx, core.PullZoneAddModel{
	Name:      new("my-site"),
	OriginUrl: new("https://example.com"),
})
if err != nil {
	return err
}

for dns, err := range client.IterDNSZones(ctx, "", 0) {
	if err != nil {
		return err
	}
	fmt.Println(*dns.Domain)
}
```

| Client | Credential |
|---|---|
| `NewCoreClient(apiKey)` | account API key |
| `NewShieldClient(apiKey)` | account API key |
| `NewLoggingClient(apiKey)` | account API key |
| `NewStorageClient(zone, password, region)` | the storage zone's password |
| `NewPartnerClient(apiKey)` | partner API key |

`List` methods return one page; `Iter` methods fetch every page. Clients are safe for concurrent use.

## Fields are pointers

In a request, nil means "leave unchanged" and is not sent, while `new(false)`, `new("")` and `[]string{}` are sent. In a response, nil means that Bunny didn't send the field, so check before you dereference it.

`Do` calls an endpoint that has no method here. It also sends what the typed methods can't, such as an explicit null, and reads fields that Bunny's spec leaves out:

```go
err := client.Do(ctx, "POST", "/pullzone/1", nil, map[string]any{"ErrorPageCustomCode": nil}, nil)
```

## Errors

```go
if errors.Is(err, bunnycdn.ErrNotFound) { … }     // also ErrAuthentication, ErrRateLimit, ErrServer
if e, ok := errors.AsType[*bunnycdn.APIError](err); ok { … }        // e.StatusCode, e.Message, e.Body
if e, ok := errors.AsType[*bunnycdn.ConnectionError](err); ok { … } // e.Timeout()
```

Bunny's specs don't always match its API. A response value of the wrong type is left nil and logged as a warning; the call still succeeds.

## Retries and timeouts

`WithMaxRetries(n)` retries HTTP 429 and connections that were never made. It retries 5xx responses and timeouts only for GET and DELETE, because Bunny may already have applied the other requests. An upload is retried when its data can be read again, such as a file or `bytes.Reader`.

A request fails when Bunny takes more than 60 seconds to start answering. Set any other limit with the context.

## Logging

The SDK logs structured events to `slog.Default()`, or to your own logger. Your handler sets the format, level and destination. For JSON:

```go
logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))
client := bunnycdn.NewCoreClient(apiKey, bunnycdn.WithLogger(logger))
```

| Event | Level |
|---|---|
| `bunnycdn: request_failed`, `request_error`, `request_retry` | debug |
| `bunnycdn: response_type_mismatch` | warn |

Secrets are redacted by name (keys, passwords, tokens), but a failed request logs its full bodies, so treat debug logs as sensitive.

## Development

`mise run check` runs the linters and tests, and checks that `models/` is current. See [docs/BUILD.md](../docs/BUILD.md).
