package v1

import (
	"context"

	"github.com/mechanical-collective/soundcloud-go/pkg/client/rest"
)

type LikesGetter interface {
	Likes() LikesInterface
}

// LikesInterface manages track and playlist likes for the authenticated user.
type LikesInterface interface {
	LikeTrack(ctx context.Context, trackURN string) error
	UnlikeTrack(ctx context.Context, trackURN string) error
	LikePlaylist(ctx context.Context, playlistURN string) error
	UnlikePlaylist(ctx context.Context, playlistURN string) error
}

type likes struct {
	client rest.Interface
}

func newLikes(c *SoundcloudV1Client) *likes {
	return &likes{client: c.RESTClient()}
}

func (c *likes) LikeTrack(ctx context.Context, trackURN string) error {
	return c.client.Post().Resource("likes").Resource("tracks").Name(trackURN).Do(ctx).Error()
}

func (c *likes) UnlikeTrack(ctx context.Context, trackURN string) error {
	return c.client.Delete().Resource("likes").Resource("tracks").Name(trackURN).Do(ctx).Error()
}

func (c *likes) LikePlaylist(ctx context.Context, playlistURN string) error {
	return c.client.Post().Resource("likes").Resource("playlists").Name(playlistURN).Do(ctx).Error()
}

func (c *likes) UnlikePlaylist(ctx context.Context, playlistURN string) error {
	return c.client.Delete().Resource("likes").Resource("playlists").Name(playlistURN).Do(ctx).Error()
}
