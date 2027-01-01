---
title: Likes and reposts
---

# Likes and reposts

Actions taken **as the signed-in user**. They take URNs and return only an error.

```go
likes := client.SoundcloudV1().Likes()
reposts := client.SoundcloudV1().Reposts()

err := likes.LikeTrack(ctx, "soundcloud:tracks:123456789")
err = reposts.RepostPlaylist(ctx, "soundcloud:playlists:987654321")
```

| Method | Endpoint |
|---|---|
| `Likes().LikeTrack(ctx, urn)` / `UnlikeTrack` | `POST` / `DELETE /likes/tracks/{urn}` |
| `Likes().LikePlaylist(ctx, urn)` / `UnlikePlaylist` | `POST` / `DELETE /likes/playlists/{urn}` |
| `Reposts().RepostTrack(ctx, urn)` / `UnrepostTrack` | `POST` / `DELETE /reposts/tracks/{urn}` |
| `Reposts().RepostPlaylist(ctx, urn)` / `UnrepostPlaylist` | `POST` / `DELETE /reposts/playlists/{urn}` |

To read likes and reposts, use `Me().ListLikedTracks`, `Users().GetRepostedTracks`
and friends.
