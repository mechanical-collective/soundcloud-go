---
title: Tracks
---

# Tracks

```go
tracks := client.SoundcloudV1().Tracks()
```

| Method | Endpoint |
|---|---|
| `Get(ctx, id)` | `GET /tracks/{id}` |
| `List(ctx, opts)` | `GET /tracks` |
| `Search(ctx, query, limit)` | `GET /tracks?q=` |
| `Create(ctx, track, audio, cover)` | `POST /tracks` (multipart) |
| `Update(ctx, id, track)` | `PUT /tracks/{id}` |
| `UpdateFiles(ctx, id, cover, audio)` | `PUT /tracks/{id}` (multipart) |
| `Delete(ctx, id)` | `DELETE /tracks/{id}` |
| `GetStreams(ctx, id)` | `GET /tracks/{id}/streams` |
| `GetComments(ctx, id, opts)` | `GET /tracks/{id}/comments` |
| `GetFavoriters(ctx, id, opts)` | `GET /tracks/{id}/favoriters` |
| `GetReposters(ctx, id, opts)` | `GET /tracks/{id}/reposters` |
| `GetRelated(ctx, id, opts)` | `GET /tracks/{id}/related` |

## Listing and searching

`List` honours every field of [`ListOptions`](./types.md#listoptions):

```go
list, err := tracks.List(ctx, v1.ListOptions{
	Q:       "dub techno",
	Genres:  "Techno,Ambient",
	BPMFrom: 118,
	BPMTo:   124,
	Access:  []string{"playable"},
	Limit:   50,
	Offset:  50, // second page
})
```

`Search(ctx, q, limit)` is shorthand for `List` with just `Q` and `Limit`.

The `Get*` sub-resource calls (comments, favoriters, reposters, related)
honour only `Limit` and `LinkedPartitioning`.

:::note[Pagination]
List responses carry `NextHref`, but the client can't follow it yet. To page
`Tracks().List`, `Playlists().List` or `Users().List`, step `Offset`
yourself. The sub-resource lists return the first page only.
:::

## Uploading

```go
track, err := tracks.Create(ctx,
	&v1.Track{Title: "Night Bus", Sharing: "private"},
	&v1.FileUpdate{Filename: "night-bus.wav", Reader: audioFile},
	&v1.FileUpdate{Filename: "cover.jpg", Reader: coverFile}, // or nil
)
```

- `audio` is **required**. Passing nil panics.
- `cover` is optional and goes in the same request as `track[artwork_data]`.
- `Title`, `Description`, `Sharing`, `Genre` and `TagList` are always sent.
  `Downloadable` is sent when non-nil. `LabelName`, `MetadataArtist`,
  `License`, `Permalink`, `PurchaseURL`, `EmbeddableBy` and `ISRC` are sent
  when non-empty. `Commentable` and `Streamable` are sent only when true.
- `TagList` is space-separated. Quote multi-word tags: `ambient "field recording"`.

:::warning[Uploads are buffered in memory]
The whole multipart body, audio included, is assembled in memory before the
request starts. A 200 MB master costs about 200 MB of RAM for the duration of
the upload. Size your process, or your Lambda, for it.
:::

`MetadataArtist` appears in SoundCloud's response schema but not its write
schema. SoundCloud accepts it in practice, and the client forwards it only
when set.

## Updating metadata

`Update` sends **only the fields you set**, so a sparse `Track` is a partial update:

```go
_, err := tracks.Update(ctx, "123456789", &v1.Track{LabelName: "Night Shift"})
```

This has consequences:

- You **can't clear a string field** to `""`, because an empty string means "not set".
- `Commentable` can only be turned **on** through `Update`. `false` is indistinguishable from unset.
- `Downloadable` is a `*bool` precisely so it can go both ways: `nil` leaves
  it alone and a pointer to `false` turns downloads off.
- `Streamable` is not sent by `Update` at all.

See [Partial updates](../examples/partial-updates.mdx).

## Replacing files

`UpdateFiles(ctx, id, cover, audio)` sends either or both; pass nil to skip one.

:::warning[Audio replacement]
In our testing, SoundCloud's public API accepts `track[asset_data]` on an
existing track and returns success **without replacing the audio**. Artwork
replacement works. To change a track's audio, upload a new track.
:::
