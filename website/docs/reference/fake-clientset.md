---
title: Fake clientset
---

# Fake clientset

```go
import "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned/fake"
```

An in-memory `clientset.Interface` for unit tests. It makes no network calls.
It is a **stand-in, not an emulator**: enough to exercise your code's logic,
not to reproduce SoundCloud's behaviour.

```go
sc := fake.NewSimpleClientset(
	&v1.Track{URN: "soundcloud:tracks:1", Title: "Night Bus"},
	&v1.User{URN: "soundcloud:users:7", Username: "someone"},
)

var _ clientset.Interface = sc // pass it wherever your code takes the interface
```

## Seeding

`NewSimpleClientset(objects...)` accepts `*v1.Track`, `*v1.Playlist`,
`*v1.User` and `*v1.Comment`:

| Object | Stored under |
|---|---|
| `*v1.Track`, `*v1.Playlist` | its `URN` |
| `*v1.User` | its `URN`, or `Username` if the URN is empty |
| `*v1.Comment` | its `TrackID` |

Lookups use the same keys, so in tests **pass the URN as the ID**:
`sc.SoundcloudV1().Tracks().Get(ctx, "soundcloud:tracks:1")`.

## Asserting what was sent

The fake mutates stored objects in place, so the stored track can't tell you
which fields your code *sent*. For that, every `Tracks().Update` payload is
recorded by value:

```go
calls := sc.Data.TrackUpdateCalls // []v1.Track, one per Update
```

`sc.Data` also exposes the backing maps (`TracksMap`, `PlaylistsMap`,
`UsersMap`, `LikedTracksMap`, ...) for seeding relationships or inspecting
state directly.

## Behaviour to know

- `Tracks().Create` always assigns ID `12345`, and `Playlists().Create`
  always assigns `99999` / `soundcloud:playlists:99999`.
- `Me()` is the user stored under `fake.FakeMeID` (`"fake-me-id"`), or a
  placeholder if you didn't seed one. Likes and reposts are recorded against it.
- Missing objects return an error, but it isn't shaped like a real API
  error for every resource. Test that you handle an error, not its text.
- Filters other than `Q` are ignored, and nothing paginates.

See [Test with the fake](../examples/test-with-the-fake.mdx) for a complete example.
