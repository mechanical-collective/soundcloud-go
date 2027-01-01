---
title: Users
---

# Users

```go
users := client.SoundcloudV1().Users()
```

| Method | Endpoint |
|---|---|
| `Get(ctx, id)` | `GET /users/{id}` |
| `List(ctx, opts)` | `GET /users`; honours `Q`, `Limit`, `Offset` |
| `Search(ctx, query, limit)` | `List` with `Q` and `Limit` |
| `GetFollowers(ctx, id, opts)` | `GET /users/{id}/followers` |
| `GetFollowings(ctx, id, opts)` | `GET /users/{id}/followings` |
| `GetTracks(ctx, id, opts)` | `GET /users/{id}/tracks` |
| `GetPlaylists(ctx, id, opts)` | `GET /users/{id}/playlists` |
| `GetLikedTracks(ctx, id, opts)` | `GET /users/{id}/likes/tracks` |
| `GetLikedPlaylists(ctx, id, opts)` | `GET /users/{id}/likes/playlists` |
| `GetRepostedTracks(ctx, id, opts)` | `GET /users/{id}/reposts/tracks` |
| `GetRepostedPlaylists(ctx, id, opts)` | `GET /users/{id}/reposts/playlists` |
| `GetWebProfiles(ctx, id, limit)` | `GET /users/{id}/web-profiles`: the links on a profile |
| `GetFavorites(ctx, id, opts)` | **Deprecated.** Use `GetLikedTracks`. |

The `Get*` calls honour `Limit` and `LinkedPartitioning`.

For the signed-in user, use [`Me()`](./me.md). It returns the extra
private fields (`MeUser`) that `Users().Get` doesn't.
