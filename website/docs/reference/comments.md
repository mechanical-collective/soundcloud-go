---
title: Comments
---

# Comments

Comments are scoped to a track, so the accessor takes the track ID:

```go
comments := client.SoundcloudV1().Comments("123456789")

list, err := comments.List(ctx, v1.ListOptions{Limit: 50})

c, err := comments.Create(ctx, &v1.Comment{
	Body:      "the break at 2:10",
	Timestamp: 130_000, // milliseconds into the track
})
```

| Method | Endpoint |
|---|---|
| `List(ctx, opts)` | `GET /tracks/{id}/comments`; honours `Limit`, `LinkedPartitioning` |
| `Create(ctx, comment)` | `POST /tracks/{id}/comments` |

`Tracks().GetComments(ctx, id, opts)` is the same listing, reached from the
track instead.
