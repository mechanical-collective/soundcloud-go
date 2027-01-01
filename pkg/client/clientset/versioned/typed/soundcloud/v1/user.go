package v1

import (
	"context"
	"fmt"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	"github.com/mechanical-collective/soundcloud-go/pkg/client/rest"
)

type UsersGetter interface {
	Users() UserInterface
}

type UserInterface interface {
	Get(ctx context.Context, id string) (*v1.User, error)
	List(ctx context.Context, opts v1.ListOptions) (*v1.UserList, error)
	Search(ctx context.Context, query string, limit int) (*v1.UserList, error)
	GetFollowers(ctx context.Context, id string, opts v1.ListOptions) (*v1.UserList, error)
	GetFollowings(ctx context.Context, id string, opts v1.ListOptions) (*v1.UserList, error)
	GetPlaylists(ctx context.Context, id string, opts v1.ListOptions) (*v1.PlaylistList, error)
	GetTracks(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error)
	GetWebProfiles(ctx context.Context, id string, limit int) (*v1.WebProfileList, error)
	GetLikedTracks(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error)
	GetLikedPlaylists(ctx context.Context, id string, opts v1.ListOptions) (*v1.PlaylistList, error)
	GetRepostedTracks(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error)
	GetRepostedPlaylists(ctx context.Context, id string, opts v1.ListOptions) (*v1.PlaylistList, error)
	// GetFavorites is deprecated; use GetLikedTracks instead.
	GetFavorites(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error)
}

type users struct {
	client rest.Interface
}

func newUsers(c *SoundcloudV1Client) *users {
	return &users{client: c.RESTClient()}
}

func (c *users) Get(ctx context.Context, id string) (result *v1.User, err error) {
	result = &v1.User{}
	err = c.client.Get().Resource("users").Name(id).Do(ctx).Into(result)
	return
}

func (c *users) List(ctx context.Context, opts v1.ListOptions) (result *v1.UserList, err error) {
	result = &v1.UserList{}
	req := c.client.Get().Resource("users")
	if opts.Q != "" {
		req.Param("q", opts.Q)
	}
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.Offset > 0 {
		req.Param("offset", fmt.Sprintf("%d", opts.Offset))
	}
	req.Param("linked_partitioning", "true")
	err = req.Do(ctx).Into(result)
	return
}

func (c *users) Search(ctx context.Context, query string, limit int) (*v1.UserList, error) {
	return c.List(ctx, v1.ListOptions{Q: query, Limit: limit})
}

func (c *users) GetFollowers(ctx context.Context, id string, opts v1.ListOptions) (result *v1.UserList, err error) {
	result = &v1.UserList{}
	req := c.client.Get().Resource("users").Name(id).Resource("followers")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *users) GetFollowings(ctx context.Context, id string, opts v1.ListOptions) (result *v1.UserList, err error) {
	result = &v1.UserList{}
	req := c.client.Get().Resource("users").Name(id).Resource("followings")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *users) GetPlaylists(ctx context.Context, id string, opts v1.ListOptions) (result *v1.PlaylistList, err error) {
	result = &v1.PlaylistList{}
	req := c.client.Get().Resource("users").Name(id).Resource("playlists")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *users) GetTracks(ctx context.Context, id string, opts v1.ListOptions) (result *v1.TrackList, err error) {
	result = &v1.TrackList{}
	req := c.client.Get().Resource("users").Name(id).Resource("tracks")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *users) GetWebProfiles(ctx context.Context, id string, limit int) (result *v1.WebProfileList, err error) {
	result = &v1.WebProfileList{}
	req := c.client.Get().Resource("users").Name(id).Resource("web-profiles")
	if limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", limit))
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *users) GetLikedTracks(ctx context.Context, id string, opts v1.ListOptions) (result *v1.TrackList, err error) {
	result = &v1.TrackList{}
	req := c.client.Get().Resource("users").Name(id).Resource("likes").Resource("tracks")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *users) GetLikedPlaylists(ctx context.Context, id string, opts v1.ListOptions) (result *v1.PlaylistList, err error) {
	result = &v1.PlaylistList{}
	req := c.client.Get().Resource("users").Name(id).Resource("likes").Resource("playlists")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *users) GetRepostedTracks(ctx context.Context, id string, opts v1.ListOptions) (result *v1.TrackList, err error) {
	result = &v1.TrackList{}
	req := c.client.Get().Resource("users").Name(id).Resource("reposts").Resource("tracks")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *users) GetRepostedPlaylists(ctx context.Context, id string, opts v1.ListOptions) (result *v1.PlaylistList, err error) {
	result = &v1.PlaylistList{}
	req := c.client.Get().Resource("users").Name(id).Resource("reposts").Resource("playlists")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

// GetFavorites is deprecated by SoundCloud; use GetLikedTracks instead.
func (c *users) GetFavorites(ctx context.Context, id string, opts v1.ListOptions) (result *v1.TrackList, err error) {
	result = &v1.TrackList{}
	req := c.client.Get().Resource("users").Name(id).Resource("favorites")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}
