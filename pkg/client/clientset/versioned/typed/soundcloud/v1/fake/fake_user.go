package fake

import (
	"context"
	"fmt"
	"strings"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
)

type FakeUsers struct {
	Data *Data
}

func (c *FakeUsers) Get(ctx context.Context, id string) (*v1.User, error) {
	if user, ok := c.Data.UsersMap[id]; ok {
		return user, nil
	}
	return nil, fmt.Errorf("user %s not found", id)
}

func (c *FakeUsers) List(ctx context.Context, opts v1.ListOptions) (*v1.UserList, error) {
	list := &v1.UserList{}
	for _, user := range c.Data.UsersMap {
		if opts.Q != "" && !strings.Contains(user.Username, opts.Q) {
			continue
		}
		list.Collection = append(list.Collection, *user)
	}
	return list, nil
}

func (c *FakeUsers) Search(ctx context.Context, query string, limit int) (*v1.UserList, error) {
	return c.List(ctx, v1.ListOptions{Q: query, Limit: limit})
}

func (c *FakeUsers) GetFollowers(ctx context.Context, id string, opts v1.ListOptions) (*v1.UserList, error) {
	list := &v1.UserList{}
	for _, followerURN := range c.Data.FollowersMap[id] {
		if user, ok := c.Data.UsersMap[followerURN]; ok {
			list.Collection = append(list.Collection, *user)
		}
	}
	return list, nil
}

func (c *FakeUsers) GetFollowings(ctx context.Context, id string, opts v1.ListOptions) (*v1.UserList, error) {
	list := &v1.UserList{}
	for _, followingURN := range c.Data.FollowingsMap[id] {
		if user, ok := c.Data.UsersMap[followingURN]; ok {
			list.Collection = append(list.Collection, *user)
		}
	}
	return list, nil
}

func (c *FakeUsers) GetPlaylists(ctx context.Context, id string, opts v1.ListOptions) (*v1.PlaylistList, error) {
	list := &v1.PlaylistList{}
	for _, playlist := range c.Data.PlaylistsMap {
		if playlist.User != nil && playlist.User.URN == id {
			list.Collection = append(list.Collection, *playlist)
		}
	}
	return list, nil
}

func (c *FakeUsers) GetTracks(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error) {
	list := &v1.TrackList{}
	for _, track := range c.Data.TracksMap {
		if track.User != nil && track.User.URN == id {
			list.Collection = append(list.Collection, *track)
		}
	}
	return list, nil
}

func (c *FakeUsers) GetWebProfiles(ctx context.Context, id string, limit int) (*v1.WebProfileList, error) {
	return &v1.WebProfileList{}, nil
}

func (c *FakeUsers) GetLikedTracks(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error) {
	list := &v1.TrackList{}
	for _, trackURN := range c.Data.LikedTracksMap[id] {
		if track, ok := c.Data.TracksMap[trackURN]; ok {
			list.Collection = append(list.Collection, *track)
		}
	}
	return list, nil
}

func (c *FakeUsers) GetLikedPlaylists(ctx context.Context, id string, opts v1.ListOptions) (*v1.PlaylistList, error) {
	list := &v1.PlaylistList{}
	for _, playlistURN := range c.Data.LikedPlaylistsMap[id] {
		if playlist, ok := c.Data.PlaylistsMap[playlistURN]; ok {
			list.Collection = append(list.Collection, *playlist)
		}
	}
	return list, nil
}

func (c *FakeUsers) GetRepostedTracks(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error) {
	list := &v1.TrackList{}
	for _, trackURN := range c.Data.RepostedTracksMap[id] {
		if track, ok := c.Data.TracksMap[trackURN]; ok {
			list.Collection = append(list.Collection, *track)
		}
	}
	return list, nil
}

func (c *FakeUsers) GetRepostedPlaylists(ctx context.Context, id string, opts v1.ListOptions) (*v1.PlaylistList, error) {
	list := &v1.PlaylistList{}
	for _, playlistURN := range c.Data.RepostedPlaylistsMap[id] {
		if playlist, ok := c.Data.PlaylistsMap[playlistURN]; ok {
			list.Collection = append(list.Collection, *playlist)
		}
	}
	return list, nil
}

func (c *FakeUsers) GetFavorites(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error) {
	return c.GetLikedTracks(ctx, id, opts)
}
