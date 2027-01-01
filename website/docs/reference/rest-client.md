---
title: REST client
---

# REST client

```go
import "github.com/mechanical-collective/soundcloud-go/pkg/client/rest"
```

The typed clients are built on a small fluent request builder. You need it
directly only to call an endpoint the typed clients don't cover, or to supply
your own `http.Client`.

## Custom HTTP client

```go
base, _ := url.Parse("https://api.soundcloud.com")
rc, err := rest.NewRESTClient(base, accessToken, clientID, &http.Client{
	Timeout: 5 * time.Minute, // long enough for an upload
})
if err != nil { /* ... */ }

client := clientset.New(rc)
```

Passing `nil` for the client uses `http.DefaultClient`. The
[resolver](./resolver.md) doesn't use this client.

## Calling an endpoint directly

```go
var out struct {
	Collection []v1.Track `json:"collection"`
}
err := client.SoundcloudV1().RESTClient().Get().
	Resource("playlists").Name("987654321").Resource("tracks").
	Param("access", "playable").
	Do(ctx).
	Into(&out)
```

| Builder method | Effect |
|---|---|
| `Get()`, `Post()`, `Put()`, `Delete()`, `Verb(v)` | start a request |
| `Prefix(segments...)`, `Resource(r)`, `Name(n)` | build the path |
| `Param(k, v)` | query parameter |
| `FormParam(k, v)` | form field: URL-encoded, or multipart if there are files |
| `FileParam(k, filename, r)` | file field; makes the request multipart |
| `Body(obj)` | JSON body |
| `Do(ctx)` | send; returns a `Result` |

`Result.Into(&v)` decodes a 2xx JSON body into `v` and turns anything else into
an [API error](./errors.md#api-errors). `Result.Error()` is for calls with no
body you care about: it drains and closes the response and reports only the status.

Every request sends `Authorization: OAuth <token>`, `Client-ID` and
`Accept: application/json; charset=utf-8`.
