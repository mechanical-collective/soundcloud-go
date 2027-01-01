package v1

import (
	"context"
	"fmt"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	"github.com/mechanical-collective/soundcloud-go/pkg/client/rest"
)

// MeGetter provides access to the authenticated user's resources.
type MeGetter interface {
	Me() MeInterface
}

// MeInterface has methods to work with the authenticated user's resources.
type MeInterface interface {
	Get(ctx context.Context) (*v1.MeUser, error)
	ListTracks(ctx context.Context, opts v1.ListOptions) (*v1.TrackList, error)
	ListPlaylists(ctx context.Context, opts v1.ListOptions) (*v1.PlaylistList, error)
	ListLikedTracks(ctx context.Context, opts v1.ListOptions) (*v1.TrackList, error)
	ListLikedPlaylists(ctx context.Context, opts v1.ListOptions) (*v1.PlaylistList, error)
	ListFollowings(ctx context.Context, opts v1.ListOptions) (*v1.UserList, error)
	ListFollowingsTracks(ctx context.Context, opts v1.ListOptions) (*v1.TrackList, error)
	ListFollowers(ctx context.Context, opts v1.ListOptions) (*v1.UserList, error)
	ListRepostedTracks(ctx context.Context, opts v1.ListOptions) (*v1.TrackList, error)
	ListRepostedPlaylists(ctx context.Context, opts v1.ListOptions) (*v1.PlaylistList, error)
	ListFeed(ctx context.Context, opts v1.ListOptions) (*v1.ActivityList, error)
	ListFeedTracks(ctx context.Context, opts v1.ListOptions) (*v1.TrackList, error)
	Follow(ctx context.Context, userURN string) error
	Unfollow(ctx context.Context, userURN string) error
}

type me struct {
	client rest.Interface
}

func newMe(c *SoundcloudV1Client) *me {
	return &me{client: c.RESTClient()}
}

func (c *me) Get(ctx context.Context) (result *v1.MeUser, err error) {
	result = &v1.MeUser{}
	err = c.client.Get().Resource("me").Do(ctx).Into(result)
	return
}

func (c *me) ListTracks(ctx context.Context, opts v1.ListOptions) (result *v1.TrackList, err error) {
	result = &v1.TrackList{}
	req := c.client.Get().Resource("me").Name("tracks")
	if opts.Q != "" {
		req.Param("q", opts.Q)
	}
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	req.Param("linked_partitioning", "true")
	err = req.Do(ctx).Into(result)
	return
}

func (c *me) ListPlaylists(ctx context.Context, opts v1.ListOptions) (result *v1.PlaylistList, err error) {
	result = &v1.PlaylistList{}
	req := c.client.Get().Resource("me").Name("playlists")
	if opts.Q != "" {
		req.Param("q", opts.Q)
	}
	req.Param("linked_partitioning", "true")
	err = req.Do(ctx).Into(result)
	return
}

func (c *me) ListLikedTracks(ctx context.Context, opts v1.ListOptions) (result *v1.TrackList, err error) {
	result = &v1.TrackList{}
	req := c.client.Get().Resource("me").Resource("likes").Resource("tracks")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	req.Param("linked_partitioning", "true")
	err = req.Do(ctx).Into(result)
	return
}

func (c *me) ListLikedPlaylists(ctx context.Context, opts v1.ListOptions) (result *v1.PlaylistList, err error) {
	result = &v1.PlaylistList{}
	req := c.client.Get().Resource("me").Resource("likes").Resource("playlists")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	req.Param("linked_partitioning", "true")
	err = req.Do(ctx).Into(result)
	return
}

func (c *me) ListFollowings(ctx context.Context, opts v1.ListOptions) (result *v1.UserList, err error) {
	result = &v1.UserList{}
	req := c.client.Get().Resource("me").Name("followings")
	if opts.Q != "" {
		req.Param("q", opts.Q)
	}
	req.Param("linked_partitioning", "true")
	err = req.Do(ctx).Into(result)
	return
}

func (c *me) ListFollowingsTracks(ctx context.Context, opts v1.ListOptions) (result *v1.TrackList, err error) {
	result = &v1.TrackList{}
	req := c.client.Get().Resource("me").Resource("followings").Resource("tracks")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	req.Param("linked_partitioning", "true")
	err = req.Do(ctx).Into(result)
	return
}

func (c *me) ListFollowers(ctx context.Context, opts v1.ListOptions) (result *v1.UserList, err error) {
	result = &v1.UserList{}
	req := c.client.Get().Resource("me").Name("followers")
	if opts.Q != "" {
		req.Param("q", opts.Q)
	}
	req.Param("linked_partitioning", "true")
	err = req.Do(ctx).Into(result)
	return
}

func (c *me) ListRepostedTracks(ctx context.Context, opts v1.ListOptions) (result *v1.TrackList, err error) {
	result = &v1.TrackList{}
	req := c.client.Get().Resource("me").Resource("reposts").Resource("tracks")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	req.Param("linked_partitioning", "true")
	err = req.Do(ctx).Into(result)
	return
}

func (c *me) ListRepostedPlaylists(ctx context.Context, opts v1.ListOptions) (result *v1.PlaylistList, err error) {
	result = &v1.PlaylistList{}
	req := c.client.Get().Resource("me").Resource("reposts").Resource("playlists")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	req.Param("linked_partitioning", "true")
	err = req.Do(ctx).Into(result)
	return
}

func (c *me) ListFeed(ctx context.Context, opts v1.ListOptions) (result *v1.ActivityList, err error) {
	result = &v1.ActivityList{}
	req := c.client.Get().Resource("me").Resource("feed")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *me) ListFeedTracks(ctx context.Context, opts v1.ListOptions) (result *v1.TrackList, err error) {
	result = &v1.TrackList{}
	req := c.client.Get().Resource("me").Resource("feed").Resource("tracks")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	req.Param("linked_partitioning", "true")
	err = req.Do(ctx).Into(result)
	return
}

func (c *me) Follow(ctx context.Context, userURN string) error {
	return c.client.Put().Resource("me").Resource("followings").Name(userURN).Do(ctx).Error()
}

func (c *me) Unfollow(ctx context.Context, userURN string) error {
	return c.client.Delete().Resource("me").Resource("followings").Name(userURN).Do(ctx).Error()
}
