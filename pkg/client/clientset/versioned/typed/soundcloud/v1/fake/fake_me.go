package fake

import (
	"context"
	"strings"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
)

type FakeMe struct {
	Data *Data
}

// FakeMeID is the URN used to identify the "current user" in fake data.
const FakeMeID = "fake-me-id"

func (c *FakeMe) Get(ctx context.Context) (*v1.MeUser, error) {
	me := &v1.MeUser{}
	if user, ok := c.Data.UsersMap[FakeMeID]; ok {
		me.User = *user
	} else {
		me.User = v1.User{URN: FakeMeID, Username: "FakeMe", FullName: "Fake Me User"}
	}
	return me, nil
}

func (c *FakeMe) ListTracks(ctx context.Context, opts v1.ListOptions) (*v1.TrackList, error) {
	list := &v1.TrackList{}
	for _, track := range c.Data.TracksMap {
		if track.User != nil && track.User.URN == FakeMeID {
			if opts.Q != "" && !strings.Contains(track.Title, opts.Q) {
				continue
			}
			list.Collection = append(list.Collection, *track)
		}
	}
	return list, nil
}

func (c *FakeMe) ListPlaylists(ctx context.Context, opts v1.ListOptions) (*v1.PlaylistList, error) {
	list := &v1.PlaylistList{}
	for _, playlist := range c.Data.PlaylistsMap {
		if playlist.User != nil && playlist.User.URN == FakeMeID {
			if opts.Q != "" && !strings.Contains(playlist.Title, opts.Q) {
				continue
			}
			list.Collection = append(list.Collection, *playlist)
		}
	}
	return list, nil
}

func (c *FakeMe) ListLikedTracks(ctx context.Context, opts v1.ListOptions) (*v1.TrackList, error) {
	list := &v1.TrackList{}
	for _, trackURN := range c.Data.LikedTracksMap[FakeMeID] {
		if track, ok := c.Data.TracksMap[trackURN]; ok {
			list.Collection = append(list.Collection, *track)
		}
	}
	return list, nil
}

func (c *FakeMe) ListLikedPlaylists(ctx context.Context, opts v1.ListOptions) (*v1.PlaylistList, error) {
	list := &v1.PlaylistList{}
	for _, playlistURN := range c.Data.LikedPlaylistsMap[FakeMeID] {
		if playlist, ok := c.Data.PlaylistsMap[playlistURN]; ok {
			list.Collection = append(list.Collection, *playlist)
		}
	}
	return list, nil
}

func (c *FakeMe) ListFollowings(ctx context.Context, opts v1.ListOptions) (*v1.UserList, error) {
	list := &v1.UserList{}
	for _, userURN := range c.Data.FollowingsMap[FakeMeID] {
		if user, ok := c.Data.UsersMap[userURN]; ok {
			list.Collection = append(list.Collection, *user)
		}
	}
	return list, nil
}

func (c *FakeMe) ListFollowingsTracks(ctx context.Context, opts v1.ListOptions) (*v1.TrackList, error) {
	list := &v1.TrackList{}
	for _, followingURN := range c.Data.FollowingsMap[FakeMeID] {
		for _, track := range c.Data.TracksMap {
			if track.User != nil && track.User.URN == followingURN {
				list.Collection = append(list.Collection, *track)
			}
		}
	}
	return list, nil
}

func (c *FakeMe) ListFollowers(ctx context.Context, opts v1.ListOptions) (*v1.UserList, error) {
	list := &v1.UserList{}
	for _, userURN := range c.Data.FollowersMap[FakeMeID] {
		if user, ok := c.Data.UsersMap[userURN]; ok {
			list.Collection = append(list.Collection, *user)
		}
	}
	return list, nil
}

func (c *FakeMe) ListRepostedTracks(ctx context.Context, opts v1.ListOptions) (*v1.TrackList, error) {
	list := &v1.TrackList{}
	for _, trackURN := range c.Data.RepostedTracksMap[FakeMeID] {
		if track, ok := c.Data.TracksMap[trackURN]; ok {
			list.Collection = append(list.Collection, *track)
		}
	}
	return list, nil
}

func (c *FakeMe) ListRepostedPlaylists(ctx context.Context, opts v1.ListOptions) (*v1.PlaylistList, error) {
	list := &v1.PlaylistList{}
	for _, playlistURN := range c.Data.RepostedPlaylistsMap[FakeMeID] {
		if playlist, ok := c.Data.PlaylistsMap[playlistURN]; ok {
			list.Collection = append(list.Collection, *playlist)
		}
	}
	return list, nil
}

func (c *FakeMe) ListFeed(ctx context.Context, opts v1.ListOptions) (*v1.ActivityList, error) {
	return &v1.ActivityList{}, nil
}

func (c *FakeMe) ListFeedTracks(ctx context.Context, opts v1.ListOptions) (*v1.TrackList, error) {
	return c.ListFollowingsTracks(ctx, opts)
}

func (c *FakeMe) Follow(ctx context.Context, userURN string) error {
	c.Data.FollowingsMap[FakeMeID] = append(c.Data.FollowingsMap[FakeMeID], userURN)
	c.Data.FollowersMap[userURN] = append(c.Data.FollowersMap[userURN], FakeMeID)
	return nil
}

func (c *FakeMe) Unfollow(ctx context.Context, userURN string) error {
	followings := c.Data.FollowingsMap[FakeMeID]
	filtered := followings[:0]
	for _, u := range followings {
		if u != userURN {
			filtered = append(filtered, u)
		}
	}
	c.Data.FollowingsMap[FakeMeID] = filtered

	followers := c.Data.FollowersMap[userURN]
	fFiltered := followers[:0]
	for _, u := range followers {
		if u != FakeMeID {
			fFiltered = append(fFiltered, u)
		}
	}
	c.Data.FollowersMap[userURN] = fFiltered
	return nil
}
