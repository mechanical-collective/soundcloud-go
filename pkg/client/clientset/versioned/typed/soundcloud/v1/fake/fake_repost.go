package fake

import (
	"context"
)

type FakeReposts struct {
	Data *Data
}

func (c *FakeReposts) RepostTrack(ctx context.Context, trackURN string) error {
	c.Data.RepostedTracksMap[FakeMeID] = append(c.Data.RepostedTracksMap[FakeMeID], trackURN)
	return nil
}

func (c *FakeReposts) UnrepostTrack(ctx context.Context, trackURN string) error {
	reposted := c.Data.RepostedTracksMap[FakeMeID]
	filtered := reposted[:0]
	for _, u := range reposted {
		if u != trackURN {
			filtered = append(filtered, u)
		}
	}
	c.Data.RepostedTracksMap[FakeMeID] = filtered
	return nil
}

func (c *FakeReposts) RepostPlaylist(ctx context.Context, playlistURN string) error {
	c.Data.RepostedPlaylistsMap[FakeMeID] = append(c.Data.RepostedPlaylistsMap[FakeMeID], playlistURN)
	return nil
}

func (c *FakeReposts) UnrepostPlaylist(ctx context.Context, playlistURN string) error {
	reposted := c.Data.RepostedPlaylistsMap[FakeMeID]
	filtered := reposted[:0]
	for _, u := range reposted {
		if u != playlistURN {
			filtered = append(filtered, u)
		}
	}
	c.Data.RepostedPlaylistsMap[FakeMeID] = filtered
	return nil
}
