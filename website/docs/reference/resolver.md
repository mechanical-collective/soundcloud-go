---
title: Resolver
---

# Resolver

Turns a `soundcloud.com` link into the canonical API URL of whatever it
points at.

```go
apiURL, err := client.SoundcloudV1().Resolver().Resolve(ctx,
	"https://soundcloud.com/artist/track-name")
// apiURL == "https://api.soundcloud.com/tracks/123456789"
```

`Resolve` calls `GET /resolve?url=...` **without following the redirect** and
returns the `Location` header. It doesn't fetch the resource itself, so you
can decide what to do based on the path (`/tracks/`, `/playlists/`,
`/users/`). [Resolve a URL](../examples/resolve-a-url.mdx) does exactly that.

It returns an error for any response other than `301` or `302`, including a
`404` for a link that doesn't exist.

:::note
The resolver makes its own HTTP request with a non-redirecting client. It
doesn't go through the REST client, so a custom `http.Client` passed via
`clientset.New` doesn't apply to it. A clientset built with `New` also sends
no credentials on resolve. Use `NewForConfig` if you need `Resolve`.
:::
