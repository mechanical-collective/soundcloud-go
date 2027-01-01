package fake

import (
	"context"
)

type FakeLikes struct {
	Data *Data
}

func (c *FakeLikes) LikeTrack(ctx context.Context, trackURN string) error {
	c.Data.LikedTracksMap[FakeMeID] = append(c.Data.LikedTracksMap[FakeMeID], trackURN)
	return nil
}

func (c *FakeLikes) UnlikeTrack(ctx context.Context, trackURN string) error {
	liked := c.Data.LikedTracksMap[FakeMeID]
	filtered := liked[:0]
	for _, u := range liked {
		if u != trackURN {
			filtered = append(filtered, u)
		}
	}
	c.Data.LikedTracksMap[FakeMeID] = filtered
	return nil
}

func (c *FakeLikes) LikePlaylist(ctx context.Context, playlistURN string) error {
	c.Data.LikedPlaylistsMap[FakeMeID] = append(c.Data.LikedPlaylistsMap[FakeMeID], playlistURN)
	return nil
}

func (c *FakeLikes) UnlikePlaylist(ctx context.Context, playlistURN string) error {
	liked := c.Data.LikedPlaylistsMap[FakeMeID]
	filtered := liked[:0]
	for _, u := range liked {
		if u != playlistURN {
			filtered = append(filtered, u)
		}
	}
	c.Data.LikedPlaylistsMap[FakeMeID] = filtered
	return nil
}
