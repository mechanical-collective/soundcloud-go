package v1

import (
	"context"

	"github.com/mechanical-collective/soundcloud-go/pkg/client/rest"
)

type RepostsGetter interface {
	Reposts() RepostsInterface
}

// RepostsInterface manages track and playlist reposts for the authenticated user.
type RepostsInterface interface {
	RepostTrack(ctx context.Context, trackURN string) error
	UnrepostTrack(ctx context.Context, trackURN string) error
	RepostPlaylist(ctx context.Context, playlistURN string) error
	UnrepostPlaylist(ctx context.Context, playlistURN string) error
}

type reposts struct {
	client rest.Interface
}

func newReposts(c *SoundcloudV1Client) *reposts {
	return &reposts{client: c.RESTClient()}
}

func (c *reposts) RepostTrack(ctx context.Context, trackURN string) error {
	return c.client.Post().Resource("reposts").Resource("tracks").Name(trackURN).Do(ctx).Error()
}

func (c *reposts) UnrepostTrack(ctx context.Context, trackURN string) error {
	return c.client.Delete().Resource("reposts").Resource("tracks").Name(trackURN).Do(ctx).Error()
}

func (c *reposts) RepostPlaylist(ctx context.Context, playlistURN string) error {
	return c.client.Post().Resource("reposts").Resource("playlists").Name(playlistURN).Do(ctx).Error()
}

func (c *reposts) UnrepostPlaylist(ctx context.Context, playlistURN string) error {
	return c.client.Delete().Resource("reposts").Resource("playlists").Name(playlistURN).Do(ctx).Error()
}
