---
title: Types
---

# Types

```go
import v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
```

The structs mirror SoundCloud's JSON: field names are the Go spelling of the
API's snake_case, and every field is `omitempty`. The full field list is on
[pkg.go.dev](https://pkg.go.dev/github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1).
This page covers what isn't obvious from it.

## Resources

| Type | Notes |
|---|---|
| `Track` | `Duration` is **milliseconds**. `Downloadable` is `*bool` (see [Tracks](./tracks.md#updating-metadata)). |
| `Playlist` | Also used for albums. `ReleaseDate` is write-only; responses use `ReleaseYear/Month/Day`. |
| `User` | Public profile. |
| `MeUser` | `User` plus private fields of the signed-in account, including `Quota`. |
| `Comment` | `Timestamp` is milliseconds into the track. |
| `Activity` | A feed item. `Origin` is `json.RawMessage`; decode it by `Type`. |
| `WebProfile` | A link on a user's profile. |
| `Streams` | HLS and progressive stream URLs for a track. |

## Lists

`TrackList`, `PlaylistList`, `UserList`, `CommentList` and `ActivityList` wrap
`Collection` plus `NextHref`. `WebProfileList` has no `NextHref`.

## `ListOptions`

One options struct shared by every list call. **Not every endpoint honours
every field**: each resource page says which ones apply.

| Field | Sent as | Honoured by |
|---|---|---|
| `Q` | `q` | `Tracks().List`, `Playlists().List`, `Users().List`, some `Me()` lists |
| `Limit` | `limit` | all lists |
| `Offset` | `offset` | `Tracks().List`, `Playlists().List`, `Users().List` |
| `LinkedPartitioning` | `linked_partitioning=true` | all lists; forced on where SoundCloud requires it |
| `Access` | `access` (comma-joined) | `Tracks().List` |
| `Genres`, `Tags` | `genres`, `tags` (comma-separated) | `Tracks().List` |
| `BPMFrom`, `BPMTo` | `bpm[from]`, `bpm[to]` | `Tracks().List` |
| `DurationFrom`, `DurationTo` | `duration[from]`, `duration[to]` (ms) | `Tracks().List` |
| `CreatedAtFrom`, `CreatedAtTo` | `created_at[from]`, `created_at[to]` | `Tracks().List` |

## `FileUpdate`

```go
type FileUpdate struct {
	Filename string
	Reader   io.Reader
}
```

A file to send in a multipart request: audio or artwork. `Filename` is what
SoundCloud sees, and its extension matters. A nil `*FileUpdate` means "don't
send this file".

## `SoundCloudTime`

Wraps `time.Time` and parses SoundCloud's `2006/01/02 15:04:05 -0700` layout,
falling back to RFC 3339. A zero time marshals as `null`. Use it like a
`time.Time`: `track.CreatedAt.Year()`.
