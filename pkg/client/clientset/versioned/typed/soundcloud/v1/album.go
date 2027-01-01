package v1

import (
	"context"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
)

// PlaylistTypeAlbum is the playlist_type value SoundCloud uses for albums.
const PlaylistTypeAlbum = "album"

type AlbumsGetter interface {
	Albums() AlbumInterface
}

// AlbumInterface mirrors PlaylistInterface but operates only on playlists of
// type "album". SoundCloud has no separate /albums endpoint — albums are
// playlists with playlist_type=album — so this is a convenience wrapper around
// PlaylistInterface that pins the type on writes and filters reads.
type AlbumInterface interface {
	Get(ctx context.Context, id string) (*v1.Playlist, error)
	List(ctx context.Context, opts v1.ListOptions) (*v1.PlaylistList, error)
	Create(ctx context.Context, album *v1.Playlist, cover *v1.FileUpdate) (*v1.Playlist, error)
	Update(ctx context.Context, id string, album *v1.Playlist) (*v1.Playlist, error)
	Delete(ctx context.Context, id string) error
	GetTracks(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error)
	GetReposters(ctx context.Context, id string, opts v1.ListOptions) (*v1.UserList, error)
	SetTracks(ctx context.Context, id string, trackIDs []int64) (*v1.Playlist, error)
	AddTrack(ctx context.Context, id string, trackID int64) (*v1.Playlist, error)
	RemoveTrack(ctx context.Context, id string, trackID int64) (*v1.Playlist, error)
	UpdateArtwork(ctx context.Context, id string, cover *v1.FileUpdate) (*v1.Playlist, error)
}

type albums struct {
	playlists PlaylistInterface
}

func newAlbums(c *SoundcloudV1Client) *albums {
	return &albums{playlists: c.Playlists()}
}

func (a *albums) Get(ctx context.Context, id string) (*v1.Playlist, error) {
	p, err := a.playlists.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (a *albums) List(ctx context.Context, opts v1.ListOptions) (*v1.PlaylistList, error) {
	list, err := a.playlists.List(ctx, opts)
	if err != nil {
		return nil, err
	}
	filtered := &v1.PlaylistList{NextHref: list.NextHref}
	for _, p := range list.Collection {
		if p.PlaylistType == PlaylistTypeAlbum {
			filtered.Collection = append(filtered.Collection, p)
		}
	}
	return filtered, nil
}

func (a *albums) Create(ctx context.Context, album *v1.Playlist, cover *v1.FileUpdate) (*v1.Playlist, error) {
	withType := albumWithType(album)
	return a.playlists.Create(ctx, withType, cover)
}

func (a *albums) Update(ctx context.Context, id string, album *v1.Playlist) (*v1.Playlist, error) {
	withType := albumWithType(album)
	return a.playlists.Update(ctx, id, withType)
}

func (a *albums) Delete(ctx context.Context, id string) error {
	return a.playlists.Delete(ctx, id)
}

func (a *albums) GetTracks(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error) {
	return a.playlists.GetTracks(ctx, id, opts)
}

func (a *albums) GetReposters(ctx context.Context, id string, opts v1.ListOptions) (*v1.UserList, error) {
	return a.playlists.GetReposters(ctx, id, opts)
}

func (a *albums) SetTracks(ctx context.Context, id string, trackIDs []int64) (*v1.Playlist, error) {
	return a.playlists.SetTracks(ctx, id, trackIDs)
}

func (a *albums) AddTrack(ctx context.Context, id string, trackID int64) (*v1.Playlist, error) {
	return a.playlists.AddTrack(ctx, id, trackID)
}

func (a *albums) RemoveTrack(ctx context.Context, id string, trackID int64) (*v1.Playlist, error) {
	return a.playlists.RemoveTrack(ctx, id, trackID)
}

func (a *albums) UpdateArtwork(ctx context.Context, id string, cover *v1.FileUpdate) (*v1.Playlist, error) {
	return a.playlists.UpdateArtwork(ctx, id, cover)
}

// albumWithType returns a shallow copy of p with PlaylistType forced to "album".
// Copying avoids mutating the caller's struct.
func albumWithType(p *v1.Playlist) *v1.Playlist {
	if p == nil {
		return &v1.Playlist{PlaylistType: PlaylistTypeAlbum}
	}
	c := *p
	c.PlaylistType = PlaylistTypeAlbum
	return &c
}
