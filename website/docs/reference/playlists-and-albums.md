---
title: Playlists and albums
---

# Playlists and albums

```go
playlists := client.SoundcloudV1().Playlists()
albums := client.SoundcloudV1().Albums()
```

| Method | Notes |
|---|---|
| `Get(ctx, id)` | |
| `List(ctx, opts)` | honours `Q`, `Limit`, `Offset` |
| `Create(ctx, playlist, cover)` | `cover` may be nil |
| `Update(ctx, id, playlist)` | partial: only non-empty fields are sent |
| `Delete(ctx, id)` | |
| `GetTracks(ctx, id, opts)` | honours `Limit` |
| `GetReposters(ctx, id, opts)` | honours `Limit` |
| `SetTracks(ctx, id, trackIDs)` | replaces the track list with exactly these IDs, in order |
| `AddTrack(ctx, id, trackID)` | appends |
| `RemoveTrack(ctx, id, trackID)` | removes the first occurrence; no-op if absent |
| `UpdateArtwork(ctx, id, cover)` | `cover` is required |

## Track order

`SetTracks` is the one to reach for: it states the whole list, so calling it
twice with the same IDs gives the same result.

`AddTrack` and `RemoveTrack` are convenience wrappers that **read the current
list, change it, and write it back** (`GET` then `PUT`). Two concurrent calls
on the same playlist can lose one another's change. If more than one process
edits a playlist, compute the list yourself and call `SetTracks`.

## Fields on write

`Create` and `Update` send non-empty fields only. Two mappings are worth knowing:

- **`PlaylistType` is sent as `playlist[set_type]`.** SoundCloud reads
  `playlist_type` but silently drops it on write, so the client sends the
  field that works.
- **`ReleaseDate` (`yyyy-mm-dd`) is the write-side release date.** Responses
  return it split into `ReleaseYear`, `ReleaseMonth` and `ReleaseDay`, which
  SoundCloud ignores on write. If `ReleaseDate` is empty and all three
  integers are set, the client formats them into `ReleaseDate` for you.

## Albums

SoundCloud has no separate album endpoint: an album is a playlist whose
`playlist_type` is `album`. `Albums()` is a thin wrapper over `Playlists()`:

- `Create` and `Update` **force** `PlaylistType` to `"album"`. They copy the
  struct you pass rather than mutating it.
- `List` returns only albums. It filters client-side, so a page can hold
  **fewer than `Limit`** results even when more albums exist.
- `Get` and every other method pass straight through. `Albums().Get` on a
  plain playlist returns it, so check `PlaylistType` if it matters.

The constant `v1.PlaylistTypeAlbum` (in the typed client package) is `"album"`.

See [Build an album](../examples/build-an-album.mdx).
