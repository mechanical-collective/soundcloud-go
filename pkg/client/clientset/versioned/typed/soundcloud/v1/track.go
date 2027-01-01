package v1

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	"github.com/mechanical-collective/soundcloud-go/pkg/client/rest"
)

type TracksGetter interface {
	Tracks() TrackInterface
}

type TrackInterface interface {
	Get(ctx context.Context, id string) (*v1.Track, error)
	List(ctx context.Context, opts v1.ListOptions) (*v1.TrackList, error)
	Search(ctx context.Context, query string, limit int) (*v1.TrackList, error)
	// Create uploads a new track. audio is required; cover is optional and sent
	// as track[artwork_data] in the same multipart request if non-nil.
	Create(ctx context.Context, track *v1.Track, audio *v1.FileUpdate, cover *v1.FileUpdate) (*v1.Track, error)
	Update(ctx context.Context, trackID string, track *v1.Track) (*v1.Track, error)
	// UpdateFiles uploads new cover and/or audio to an existing track.
	// Pass nil for cover or audio to skip updating that file.
	UpdateFiles(ctx context.Context, trackID string, cover, audio *v1.FileUpdate) (*v1.Track, error)
	Delete(ctx context.Context, id string) error
	GetStreams(ctx context.Context, id string) (*v1.Streams, error)
	GetComments(ctx context.Context, id string, opts v1.ListOptions) (*v1.CommentList, error)
	GetFavoriters(ctx context.Context, id string, opts v1.ListOptions) (*v1.UserList, error)
	GetReposters(ctx context.Context, id string, opts v1.ListOptions) (*v1.UserList, error)
	GetRelated(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error)
}

type tracks struct {
	client rest.Interface
}

func newTracks(c *SoundcloudV1Client) *tracks {
	return &tracks{client: c.RESTClient()}
}

func (c *tracks) Get(ctx context.Context, id string) (result *v1.Track, err error) {
	result = &v1.Track{}
	err = c.client.Get().Resource("tracks").Name(id).Do(ctx).Into(result)
	return
}

func (c *tracks) List(ctx context.Context, opts v1.ListOptions) (result *v1.TrackList, err error) {
	result = &v1.TrackList{}
	req := c.client.Get().Resource("tracks")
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
	if len(opts.Access) > 0 {
		req.Param("access", strings.Join(opts.Access, ","))
	}
	if opts.Genres != "" {
		req.Param("genres", opts.Genres)
	}
	if opts.Tags != "" {
		req.Param("tags", opts.Tags)
	}
	if opts.BPMFrom > 0 {
		req.Param("bpm[from]", fmt.Sprintf("%g", opts.BPMFrom))
	}
	if opts.BPMTo > 0 {
		req.Param("bpm[to]", fmt.Sprintf("%g", opts.BPMTo))
	}
	if opts.DurationFrom > 0 {
		req.Param("duration[from]", fmt.Sprintf("%d", opts.DurationFrom))
	}
	if opts.DurationTo > 0 {
		req.Param("duration[to]", fmt.Sprintf("%d", opts.DurationTo))
	}
	if opts.CreatedAtFrom != "" {
		req.Param("created_at[from]", opts.CreatedAtFrom)
	}
	if opts.CreatedAtTo != "" {
		req.Param("created_at[to]", opts.CreatedAtTo)
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *tracks) Search(ctx context.Context, query string, limit int) (*v1.TrackList, error) {
	return c.List(ctx, v1.ListOptions{Q: query, Limit: limit, LinkedPartitioning: true})
}

func (c *tracks) Create(ctx context.Context, track *v1.Track, audio *v1.FileUpdate, cover *v1.FileUpdate) (result *v1.Track, err error) {
	result = &v1.Track{}
	req := c.client.Post().Resource("tracks").
		FileParam("track[asset_data]", audio.Filename, audio.Reader).
		FormParam("track[title]", track.Title).
		FormParam("track[description]", track.Description).
		FormParam("track[sharing]", track.Sharing).
		FormParam("track[genre]", track.Genre).
		FormParam("track[tag_list]", track.TagList)
	if cover != nil {
		req.FileParam("track[artwork_data]", cover.Filename, cover.Reader)
	}
	// Downloadable is a *bool so the caller can distinguish "leave alone"
	// (nil) from "set false". Emit only when explicitly set.
	if track.Downloadable != nil {
		req.FormParam("track[downloadable]", strconv.FormatBool(*track.Downloadable))
	}
	if track.LabelName != "" {
		req.FormParam("track[label_name]", track.LabelName)
	}
	// metadata_artist is documented in the Track response schema as
	// "Optional artist name, when different from user" but is not listed in
	// the TrackMetadataRequest / TrackDataRequest write schemas. SoundCloud
	// accepts it in practice (mirrors what the official web upload form
	// sends), so we forward it when the caller sets it. If SoundCloud ever
	// tightens schema validation this would surface as a 400; the omit-on-
	// empty guard prevents that from biting sparse-Update callers.
	if track.MetadataArtist != "" {
		req.FormParam("track[metadata_artist]", track.MetadataArtist)
	}
	if track.License != "" {
		req.FormParam("track[license]", track.License)
	}
	if track.Permalink != "" {
		req.FormParam("track[permalink]", track.Permalink)
	}
	if track.PurchaseURL != "" {
		req.FormParam("track[purchase_url]", track.PurchaseURL)
	}
	if track.EmbeddableBy != "" {
		req.FormParam("track[embeddable_by]", track.EmbeddableBy)
	}
	if track.ISRC != "" {
		req.FormParam("track[isrc]", track.ISRC)
	}
	if track.Commentable {
		req.FormParam("track[commentable]", "true")
	}
	if track.Streamable {
		req.FormParam("track[streamable]", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

// Update emits PATCH-like semantics over SoundCloud's PUT endpoint: every
// FormParam is conditional on the corresponding Go field being non-zero, so a
// sparse Track only sends what the caller explicitly set. The earlier version
// of this method emitted track[title]/[sharing]/[genre]/[tag_list] unconditionally,
// which (a) made sparse updates impossible — SoundCloud rejects empty sharing
// with HTTP 400 "Unsupported sharing: ..." — and (b) would have silently
// clobbered server-side values with "" on any field SoundCloud was lenient
// about. track[downloadable] is a *bool: nil leaves whatever the user toggled
// in the SoundCloud UI untouched, while a non-nil value flips it. This is what
// the track-import flow uses to flip a track downloadable, fetch its master,
// then flip it back.
func (c *tracks) Update(ctx context.Context, trackID string, track *v1.Track) (result *v1.Track, err error) {
	result = &v1.Track{}
	req := c.client.Put().Resource("tracks").Name(trackID)
	if track.Title != "" {
		req.FormParam("track[title]", track.Title)
	}
	if track.Description != "" {
		req.FormParam("track[description]", track.Description)
	}
	if track.Sharing != "" {
		req.FormParam("track[sharing]", track.Sharing)
	}
	if track.Genre != "" {
		req.FormParam("track[genre]", track.Genre)
	}
	if track.TagList != "" {
		req.FormParam("track[tag_list]", track.TagList)
	}
	if track.Downloadable != nil {
		req.FormParam("track[downloadable]", strconv.FormatBool(*track.Downloadable))
	}
	if track.LabelName != "" {
		req.FormParam("track[label_name]", track.LabelName)
	}
	// See the matching block in Create above for the metadata_artist
	// "documented in response, not in request" caveat.
	if track.MetadataArtist != "" {
		req.FormParam("track[metadata_artist]", track.MetadataArtist)
	}
	if track.License != "" {
		req.FormParam("track[license]", track.License)
	}
	if track.Permalink != "" {
		req.FormParam("track[permalink]", track.Permalink)
	}
	if track.PurchaseURL != "" {
		req.FormParam("track[purchase_url]", track.PurchaseURL)
	}
	if track.EmbeddableBy != "" {
		req.FormParam("track[embeddable_by]", track.EmbeddableBy)
	}
	if track.ISRC != "" {
		req.FormParam("track[isrc]", track.ISRC)
	}
	if track.Commentable {
		req.FormParam("track[commentable]", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *tracks) UpdateFiles(ctx context.Context, trackID string, cover, audio *v1.FileUpdate) (result *v1.Track, err error) {
	result = &v1.Track{}
	req := c.client.Put().Resource("tracks").Name(trackID)
	if cover != nil {
		req.FileParam("track[artwork_data]", cover.Filename, cover.Reader)
	}
	if audio != nil {
		req.FileParam("track[asset_data]", audio.Filename, audio.Reader)
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *tracks) Delete(ctx context.Context, id string) error {
	return c.client.Delete().Resource("tracks").Name(id).Do(ctx).Error()
}

func (c *tracks) GetStreams(ctx context.Context, id string) (result *v1.Streams, err error) {
	result = &v1.Streams{}
	err = c.client.Get().Resource("tracks").Name(id).Resource("streams").Do(ctx).Into(result)
	return
}

func (c *tracks) GetComments(ctx context.Context, id string, opts v1.ListOptions) (result *v1.CommentList, err error) {
	result = &v1.CommentList{}
	req := c.client.Get().Resource("tracks").Name(id).Resource("comments")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *tracks) GetFavoriters(ctx context.Context, id string, opts v1.ListOptions) (result *v1.UserList, err error) {
	result = &v1.UserList{}
	req := c.client.Get().Resource("tracks").Name(id).Resource("favoriters")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *tracks) GetReposters(ctx context.Context, id string, opts v1.ListOptions) (result *v1.UserList, err error) {
	result = &v1.UserList{}
	req := c.client.Get().Resource("tracks").Name(id).Resource("reposters")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *tracks) GetRelated(ctx context.Context, id string, opts v1.ListOptions) (result *v1.TrackList, err error) {
	result = &v1.TrackList{}
	req := c.client.Get().Resource("tracks").Name(id).Resource("related")
	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}
