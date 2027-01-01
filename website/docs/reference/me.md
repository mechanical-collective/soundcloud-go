---
title: Me
---

# Me

The signed-in account. Requires a user token (not client credentials).

```go
me := client.SoundcloudV1().Me()
```

| Method | Endpoint |
|---|---|
| `Get(ctx)` | `GET /me` → `*v1.MeUser` |
| `ListTracks(ctx, opts)` | `GET /me/tracks` |
| `ListPlaylists(ctx, opts)` | `GET /me/playlists` |
| `ListLikedTracks(ctx, opts)` | `GET /me/likes/tracks` |
| `ListLikedPlaylists(ctx, opts)` | `GET /me/likes/playlists` |
| `ListFollowings(ctx, opts)` | `GET /me/followings` |
| `ListFollowingsTracks(ctx, opts)` | `GET /me/followings/tracks` |
| `ListFollowers(ctx, opts)` | `GET /me/followers` |
| `ListRepostedTracks(ctx, opts)` | `GET /me/reposts/tracks` |
| `ListRepostedPlaylists(ctx, opts)` | `GET /me/reposts/playlists` |
| `ListFeed(ctx, opts)` | `GET /me/feed` → `*v1.ActivityList` |
| `ListFeedTracks(ctx, opts)` | `GET /me/feed/tracks` |
| `Follow(ctx, userURN)` | `PUT /me/followings/{urn}` |
| `Unfollow(ctx, userURN)` | `DELETE /me/followings/{urn}` |

`MeUser` embeds `User` and adds the private fields: `Quota`,
`PrivateTracksCount`, `PrivatePlaylistsCount`, `PrimaryEmailConfirmed`,
`Locale`, and the like and comment counts.

## The feed

Feed items can be tracks or playlists, so `Activity.Origin` is left as
`json.RawMessage`. Decode it by `Type`:

```go
feed, err := me.ListFeed(ctx, v1.ListOptions{Limit: 20})
for _, a := range feed.Collection {
	if strings.HasPrefix(a.Type, "track") {
		var t v1.Track
		if err := json.Unmarshal(a.Origin, &t); err == nil {
			fmt.Println(t.Title)
		}
	}
}
```

If you only want tracks, `ListFeedTracks` already decodes them.
