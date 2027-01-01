---
slug: /
sidebar_position: 1
title: Introduction
---

# soundcloud-go

A Go client library for the [SoundCloud public API](https://developers.soundcloud.com/docs/api/guide),
built the way Kubernetes' [`client-go`](https://github.com/kubernetes/client-go)
is: typed API objects, a versioned clientset you reach resources through, and
an in-memory fake of that clientset for tests.

```go
client, _ := clientset.NewForConfig(token, clientID)

me, err := client.SoundcloudV1().Me().Get(ctx)
tracks, err := client.SoundcloudV1().Tracks().Search(ctx, "dub techno", 20)
album, err := client.SoundcloudV1().Albums().Create(ctx,
	&v1.Playlist{Title: "Late Returns"}, nil)
```

## What it covers

- **Tracks**: get, list and search with filters, upload with artwork,
  partial metadata updates, delete, streams, comments, favoriters, reposters, related.
- **Playlists and albums**: create, update, reorder, add and remove tracks, artwork.
- **Users and `/me`**: profiles, followers, followings, likes, reposts, the activity feed, follow and unfollow.
- **Comments, likes, reposts, and resolving** `soundcloud.com` links to API resources.
- **OAuth 2.1**: interactive login with a local callback, code exchange for
  web apps, client credentials, and refresh. Failed token requests never put the
  response body in the error (see [Errors](./reference/errors.md)).

## Package layout

| Package | What's in it |
|---|---|
| `pkg/apis/soundcloud/v1` | API types: `Track`, `Playlist`, `User`, `Comment`, list wrappers, `ListOptions`, `FileUpdate` |
| `pkg/client/clientset/versioned` | `Clientset` and `Interface`, the entry point |
| `pkg/client/clientset/versioned/typed/soundcloud/v1` | One typed client per resource (`Tracks()`, `Playlists()`, ...) |
| `pkg/client/clientset/versioned/fake` | In-memory `Interface` for unit tests |
| `pkg/client/auth` | OAuth flows and `TokenError` |
| `pkg/client/rest` | The request builder everything above is built on |

## Status

The library is **pre-1.0**. It has been used in production to upload tracks
and keep album playlists in sync, but the API surface can still change between
minor versions. See [Versioning](./versioning.md) for what that means
in practice.

This project is not affiliated with or endorsed by SoundCloud. Using the API
is subject to [SoundCloud's API terms](https://developers.soundcloud.com/docs/api/terms-of-use).

## Next

- [Quickstart](./quickstart.mdx): from zero to listing your own tracks.
- [Authentication](./authentication.md): which OAuth flow to use, and how to keep a token fresh.
- [Examples](./examples/upload-a-track.mdx): complete programs for common tasks.
