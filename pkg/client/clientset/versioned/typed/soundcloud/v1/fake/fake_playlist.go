package fake

import (
	"context"
	"fmt"
	"strings"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
)

type FakePlaylists struct {
	Data *Data
}

func (c *FakePlaylists) Get(ctx context.Context, id string) (*v1.Playlist, error) {
	if playlist, ok := c.Data.PlaylistsMap[id]; ok {
		return playlist, nil
	}
	return nil, fmt.Errorf("playlist %s not found", id)
}

func (c *FakePlaylists) List(ctx context.Context, opts v1.ListOptions) (*v1.PlaylistList, error) {
	list := &v1.PlaylistList{}
	for _, playlist := range c.Data.PlaylistsMap {
		if opts.Q != "" && !strings.Contains(playlist.Title, opts.Q) {
			continue
		}
		list.Collection = append(list.Collection, *playlist)
	}
	return list, nil
}

func (c *FakePlaylists) Create(ctx context.Context, playlist *v1.Playlist, cover *v1.FileUpdate) (*v1.Playlist, error) {
	playlist.ID = 99999
	playlist.URN = "soundcloud:playlists:99999"
	c.Data.PlaylistsMap[playlist.URN] = playlist
	return playlist, nil
}

func (c *FakePlaylists) Update(ctx context.Context, id string, playlist *v1.Playlist) (*v1.Playlist, error) {
	existing, ok := c.Data.PlaylistsMap[id]
	if !ok {
		return nil, fmt.Errorf("playlist %s not found", id)
	}
	if playlist.Title != "" {
		existing.Title = playlist.Title
	}
	if playlist.Description != "" {
		existing.Description = playlist.Description
	}
	if playlist.Sharing != "" {
		existing.Sharing = playlist.Sharing
	}
	if playlist.Genre != "" {
		existing.Genre = playlist.Genre
	}
	if playlist.TagList != "" {
		existing.TagList = playlist.TagList
	}
	if playlist.PlaylistType != "" {
		existing.PlaylistType = playlist.PlaylistType
	}
	if len(playlist.Tracks) > 0 {
		existing.Tracks = playlist.Tracks
	}
	return existing, nil
}

func (c *FakePlaylists) Delete(ctx context.Context, id string) error {
	if _, ok := c.Data.PlaylistsMap[id]; !ok {
		return fmt.Errorf("playlist %s not found", id)
	}
	delete(c.Data.PlaylistsMap, id)
	return nil
}

func (c *FakePlaylists) GetTracks(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error) {
	playlist, ok := c.Data.PlaylistsMap[id]
	if !ok {
		return nil, fmt.Errorf("playlist %s not found", id)
	}
	list := &v1.TrackList{Collection: playlist.Tracks}
	return list, nil
}

func (c *FakePlaylists) GetReposters(ctx context.Context, id string, opts v1.ListOptions) (*v1.UserList, error) {
	list := &v1.UserList{}
	for userURN, playlistURNs := range c.Data.RepostedPlaylistsMap {
		for _, pURN := range playlistURNs {
			if pURN == id {
				if user, ok := c.Data.UsersMap[userURN]; ok {
					list.Collection = append(list.Collection, *user)
				}
				break
			}
		}
	}
	return list, nil
}

func (c *FakePlaylists) SetTracks(ctx context.Context, id string, trackIDs []int64) (*v1.Playlist, error) {
	playlist, ok := c.Data.PlaylistsMap[id]
	if !ok {
		return nil, fmt.Errorf("playlist %s not found", id)
	}
	tracks := make([]v1.Track, 0, len(trackIDs))
	for _, tID := range trackIDs {
		tracks = append(tracks, v1.Track{ID: tID})
	}
	playlist.Tracks = tracks
	playlist.TrackCount = len(tracks)
	return playlist, nil
}

func (c *FakePlaylists) AddTrack(ctx context.Context, id string, trackID int64) (*v1.Playlist, error) {
	playlist, ok := c.Data.PlaylistsMap[id]
	if !ok {
		return nil, fmt.Errorf("playlist %s not found", id)
	}
	playlist.Tracks = append(playlist.Tracks, v1.Track{ID: trackID})
	playlist.TrackCount = len(playlist.Tracks)
	return playlist, nil
}

func (c *FakePlaylists) RemoveTrack(ctx context.Context, id string, trackID int64) (*v1.Playlist, error) {
	playlist, ok := c.Data.PlaylistsMap[id]
	if !ok {
		return nil, fmt.Errorf("playlist %s not found", id)
	}
	filtered := make([]v1.Track, 0, len(playlist.Tracks))
	removed := false
	for _, t := range playlist.Tracks {
		if !removed && t.ID == trackID {
			removed = true
			continue
		}
		filtered = append(filtered, t)
	}
	playlist.Tracks = filtered
	playlist.TrackCount = len(filtered)
	return playlist, nil
}

func (c *FakePlaylists) UpdateArtwork(ctx context.Context, id string, cover *v1.FileUpdate) (*v1.Playlist, error) {
	playlist, ok := c.Data.PlaylistsMap[id]
	if !ok {
		return nil, fmt.Errorf("playlist %s not found", id)
	}
	if cover == nil {
		return nil, fmt.Errorf("cover is required")
	}
	playlist.ArtworkURL = "https://fake.soundcloud.com/artwork/" + id
	return playlist, nil
}
