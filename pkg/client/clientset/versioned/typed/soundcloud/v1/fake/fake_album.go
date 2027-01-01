package fake

import (
	"context"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	clientv1 "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned/typed/soundcloud/v1"
)

type FakeAlbums struct {
	Data      *Data
	Playlists *FakePlaylists
}

func (c *FakeAlbums) Get(ctx context.Context, id string) (*v1.Playlist, error) {
	return c.Playlists.Get(ctx, id)
}

func (c *FakeAlbums) List(ctx context.Context, opts v1.ListOptions) (*v1.PlaylistList, error) {
	all, err := c.Playlists.List(ctx, opts)
	if err != nil {
		return nil, err
	}
	filtered := &v1.PlaylistList{NextHref: all.NextHref}
	for _, p := range all.Collection {
		if p.PlaylistType == clientv1.PlaylistTypeAlbum {
			filtered.Collection = append(filtered.Collection, p)
		}
	}
	return filtered, nil
}

func (c *FakeAlbums) Create(ctx context.Context, album *v1.Playlist, cover *v1.FileUpdate) (*v1.Playlist, error) {
	if album == nil {
		album = &v1.Playlist{}
	}
	album.PlaylistType = clientv1.PlaylistTypeAlbum
	return c.Playlists.Create(ctx, album, cover)
}

func (c *FakeAlbums) Update(ctx context.Context, id string, album *v1.Playlist) (*v1.Playlist, error) {
	if album == nil {
		album = &v1.Playlist{}
	}
	album.PlaylistType = clientv1.PlaylistTypeAlbum
	return c.Playlists.Update(ctx, id, album)
}

func (c *FakeAlbums) Delete(ctx context.Context, id string) error {
	return c.Playlists.Delete(ctx, id)
}

func (c *FakeAlbums) GetTracks(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error) {
	return c.Playlists.GetTracks(ctx, id, opts)
}

func (c *FakeAlbums) GetReposters(ctx context.Context, id string, opts v1.ListOptions) (*v1.UserList, error) {
	return c.Playlists.GetReposters(ctx, id, opts)
}

func (c *FakeAlbums) SetTracks(ctx context.Context, id string, trackIDs []int64) (*v1.Playlist, error) {
	return c.Playlists.SetTracks(ctx, id, trackIDs)
}

func (c *FakeAlbums) AddTrack(ctx context.Context, id string, trackID int64) (*v1.Playlist, error) {
	return c.Playlists.AddTrack(ctx, id, trackID)
}

func (c *FakeAlbums) RemoveTrack(ctx context.Context, id string, trackID int64) (*v1.Playlist, error) {
	return c.Playlists.RemoveTrack(ctx, id, trackID)
}

func (c *FakeAlbums) UpdateArtwork(ctx context.Context, id string, cover *v1.FileUpdate) (*v1.Playlist, error) {
	return c.Playlists.UpdateArtwork(ctx, id, cover)
}
