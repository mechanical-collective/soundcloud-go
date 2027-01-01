package v1

import (
	"context"
	"fmt"
	"strconv"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	"github.com/mechanical-collective/soundcloud-go/pkg/client/rest"
)

type PlaylistsGetter interface {
	Playlists() PlaylistInterface
}

type PlaylistInterface interface {
	Get(ctx context.Context, id string) (*v1.Playlist, error)
	List(ctx context.Context, opts v1.ListOptions) (*v1.PlaylistList, error)
	// Create creates a new playlist. cover is optional; pass nil to skip artwork.
	Create(ctx context.Context, playlist *v1.Playlist, cover *v1.FileUpdate) (*v1.Playlist, error)
	// Update updates the playlist metadata. The tracks list is replaced if non-nil
	// on the passed playlist (use SetTracks for clarity when only changing tracks).
	Update(ctx context.Context, id string, playlist *v1.Playlist) (*v1.Playlist, error)
	Delete(ctx context.Context, id string) error
	GetTracks(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error)
	GetReposters(ctx context.Context, id string, opts v1.ListOptions) (*v1.UserList, error)
	// SetTracks replaces the playlist's track list with exactly the given IDs, in order.
	SetTracks(ctx context.Context, id string, trackIDs []int64) (*v1.Playlist, error)
	// AddTrack appends a track to the end of the playlist. It fetches the current
	// track list, appends, and PUTs the new order.
	AddTrack(ctx context.Context, id string, trackID int64) (*v1.Playlist, error)
	// RemoveTrack removes the first occurrence of trackID from the playlist.
	RemoveTrack(ctx context.Context, id string, trackID int64) (*v1.Playlist, error)
	// UpdateArtwork uploads a new cover image for the playlist.
	UpdateArtwork(ctx context.Context, id string, cover *v1.FileUpdate) (*v1.Playlist, error)
}

type playlists struct {
	client rest.Interface
}

func newPlaylists(c *SoundcloudV1Client) *playlists {
	return &playlists{client: c.RESTClient()}
}

func (c *playlists) Get(ctx context.Context, id string) (result *v1.Playlist, err error) {
	result = &v1.Playlist{}
	err = c.client.Get().Resource("playlists").Name(id).Do(ctx).Into(result)
	return
}

func (c *playlists) List(ctx context.Context, opts v1.ListOptions) (result *v1.PlaylistList, err error) {
	result = &v1.PlaylistList{}
	req := c.client.Get().Resource("playlists")
	if opts.Q != "" {
		req.Param("q", opts.Q)
	}
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.Offset > 0 {
		req.Param("offset", fmt.Sprintf("%d", opts.Offset))
	}
	if opts.Limit > 0 || opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *playlists) Create(ctx context.Context, playlist *v1.Playlist, cover *v1.FileUpdate) (result *v1.Playlist, err error) {
	result = &v1.Playlist{}
	req := c.client.Post().Resource("playlists")
	applyPlaylistForm(req, playlist)
	if cover != nil {
		req.FileParam("playlist[artwork_data]", cover.Filename, cover.Reader)
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *playlists) Update(ctx context.Context, id string, playlist *v1.Playlist) (result *v1.Playlist, err error) {
	result = &v1.Playlist{}
	req := c.client.Put().Resource("playlists").Name(id)
	applyPlaylistForm(req, playlist)
	err = req.Do(ctx).Into(result)
	return
}

func (c *playlists) Delete(ctx context.Context, id string) error {
	return c.client.Delete().Resource("playlists").Name(id).Do(ctx).Error()
}

func (c *playlists) GetTracks(ctx context.Context, id string, opts v1.ListOptions) (result *v1.TrackList, err error) {
	result = &v1.TrackList{}
	req := c.client.Get().Resource("playlists").Name(id).Resource("tracks")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *playlists) GetReposters(ctx context.Context, id string, opts v1.ListOptions) (result *v1.UserList, err error) {
	result = &v1.UserList{}
	req := c.client.Get().Resource("playlists").Name(id).Resource("reposters")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *playlists) SetTracks(ctx context.Context, id string, trackIDs []int64) (result *v1.Playlist, err error) {
	result = &v1.Playlist{}
	req := c.client.Put().Resource("playlists").Name(id)
	applyTrackIDs(req, trackIDs)
	err = req.Do(ctx).Into(result)
	return
}

func (c *playlists) AddTrack(ctx context.Context, id string, trackID int64) (*v1.Playlist, error) {
	current, err := c.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	ids := trackIDsFromPlaylist(current)
	ids = append(ids, trackID)
	return c.SetTracks(ctx, id, ids)
}

func (c *playlists) RemoveTrack(ctx context.Context, id string, trackID int64) (*v1.Playlist, error) {
	current, err := c.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	ids := trackIDsFromPlaylist(current)
	filtered := make([]int64, 0, len(ids))
	removed := false
	for _, tID := range ids {
		if !removed && tID == trackID {
			removed = true
			continue
		}
		filtered = append(filtered, tID)
	}
	if !removed {
		return current, nil
	}
	return c.SetTracks(ctx, id, filtered)
}

func (c *playlists) UpdateArtwork(ctx context.Context, id string, cover *v1.FileUpdate) (result *v1.Playlist, err error) {
	if cover == nil {
		return nil, fmt.Errorf("cover is required")
	}
	result = &v1.Playlist{}
	err = c.client.Put().Resource("playlists").Name(id).
		FileParam("playlist[artwork_data]", cover.Filename, cover.Reader).
		Do(ctx).Into(result)
	return
}

// applyPlaylistForm writes the playlist's metadata onto req as form fields. Only
// non-empty fields are set so callers can do partial updates. The Tracks slice
// (if non-empty) is sent as playlist[tracks][][id] entries.
func applyPlaylistForm(req *rest.Request, p *v1.Playlist) {
	if p == nil {
		return
	}
	if p.Title != "" {
		req.FormParam("playlist[title]", p.Title)
	}
	if p.Description != "" {
		req.FormParam("playlist[description]", p.Description)
	}
	if p.Sharing != "" {
		req.FormParam("playlist[sharing]", p.Sharing)
	}
	if p.Genre != "" {
		req.FormParam("playlist[genre]", p.Genre)
	}
	if p.TagList != "" {
		req.FormParam("playlist[tag_list]", p.TagList)
	}
	if p.PlaylistType != "" {
		// SoundCloud's write API accepts `playlist[set_type]`, not
		// `playlist[playlist_type]` — the read response uses the latter, but
		// PUT/POST with `playlist_type` is silently dropped. Verified empirically
		// against api.soundcloud.com: only `set_type` mutates the field.
		req.FormParam("playlist[set_type]", p.PlaylistType)
	}
	if p.LabelName != "" {
		req.FormParam("playlist[label_name]", p.LabelName)
	}
	if p.License != "" {
		req.FormParam("playlist[license]", p.License)
	}
	if p.Permalink != "" {
		req.FormParam("playlist[permalink]", p.Permalink)
	}
	if p.EmbeddableBy != "" {
		req.FormParam("playlist[embeddable_by]", p.EmbeddableBy)
	}
	if p.EAN != "" {
		req.FormParam("playlist[ean]", p.EAN)
	}
	if p.PurchaseTitle != "" {
		req.FormParam("playlist[purchase_title]", p.PurchaseTitle)
	}
	if p.PurchaseURL != "" {
		req.FormParam("playlist[purchase_url]", p.PurchaseURL)
	}
	if p.Release != "" {
		req.FormParam("playlist[release]", p.Release)
	}
	// playlist[release_date] is the canonical write field per the OpenAPI spec
	// (formatted yyyy-mm-dd). The release_day/month/year fields are response-only;
	// SoundCloud silently drops them on write.
	if p.ReleaseDate != "" {
		req.FormParam("playlist[release_date]", p.ReleaseDate)
	} else if p.ReleaseYear > 0 && p.ReleaseMonth > 0 && p.ReleaseDay > 0 {
		// Convenience: callers that populated the response-shaped integer fields
		// get them serialized as the documented string form.
		req.FormParam("playlist[release_date]",
			fmt.Sprintf("%04d-%02d-%02d", p.ReleaseYear, p.ReleaseMonth, p.ReleaseDay))
	}
	if len(p.Tracks) > 0 {
		ids := make([]int64, 0, len(p.Tracks))
		for _, t := range p.Tracks {
			if t.ID > 0 {
				ids = append(ids, t.ID)
			}
		}
		applyTrackIDs(req, ids)
	}
}

func applyTrackIDs(req *rest.Request, trackIDs []int64) {
	// SoundCloud accepts playlist[tracks][][id] repeated entries to set the track list.
	// An empty list clears the playlist; send a single empty marker so the server sees
	// the field and clears the tracks rather than treating the update as a no-op.
	if len(trackIDs) == 0 {
		req.FormParam("playlist[tracks][][id]", "")
		return
	}
	for _, id := range trackIDs {
		req.FormParam("playlist[tracks][][id]", strconv.FormatInt(id, 10))
	}
}

func trackIDsFromPlaylist(p *v1.Playlist) []int64 {
	if p == nil {
		return nil
	}
	ids := make([]int64, 0, len(p.Tracks))
	for _, t := range p.Tracks {
		if t.ID > 0 {
			ids = append(ids, t.ID)
		}
	}
	return ids
}
