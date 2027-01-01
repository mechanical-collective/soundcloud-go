---
title: Clientset
---

# Clientset

```go
import clientset "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned"
```

The clientset is the entry point. Build one per token and reach every resource
through `SoundcloudV1()`.

```go
client, err := clientset.NewForConfig(accessToken, clientID)
if err != nil { /* ... */ }

tracks := client.SoundcloudV1().Tracks()
```

## Constructors

| Function | Use |
|---|---|
| `NewForConfig(token, clientID string) (*Clientset, error)` | The normal constructor. Talks to `https://api.soundcloud.com` with `http.DefaultClient`. |
| `New(c rest.Interface) *Clientset` | Build on your own REST client, for a custom `http.Client`. See [REST client](./rest-client.md). |

## `Interface`

Depend on `clientset.Interface`, not on `*Clientset`, in your own code. It's
what lets a test pass the [fake](./fake-clientset.md) instead.

```go
type Interface interface {
	SoundcloudV1() soundcloudv1.SoundcloudV1Interface
}
```

## Resources

`SoundcloudV1()` returns one typed client per resource:

| Accessor | Reference |
|---|---|
| `Tracks()` | [Tracks](./tracks.md) |
| `Playlists()` | [Playlists and albums](./playlists-and-albums.md) |
| `Albums()` | [Playlists and albums](./playlists-and-albums.md#albums) |
| `Users()` | [Users](./users.md) |
| `Me()` | [Me](./me.md) |
| `Comments(trackID string)` | [Comments](./comments.md) |
| `Likes()`, `Reposts()` | [Likes and reposts](./likes-and-reposts.md) |
| `Resolver()` | [Resolver](./resolver.md) |
| `RESTClient()` | the underlying [`rest.Interface`](./rest-client.md) |

Accessors are cheap and hold no state, so call them inline rather than caching
them.

## Identifiers

- Methods that take `id string` expect the resource's **numeric ID as a
  string**, e.g. `"123456789"`: `strconv.FormatInt(track.ID, 10)`.
- Likes, reposts and follows take a **URN** (`soundcloud:tracks:123456789`).
  The parameter names say which.
- Playlist track lists take `[]int64` IDs.

## Timeouts and cancellation

`NewForConfig` uses `http.DefaultClient`, **which has no timeout**. Give every
call a context with a deadline:

```go
ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
defer cancel()
track, err := client.SoundcloudV1().Tracks().Get(ctx, "123456789")
```

Uploads need a longer deadline than metadata calls. To set a transport-level
timeout instead, build the client with [`New`](./rest-client.md#custom-http-client).
