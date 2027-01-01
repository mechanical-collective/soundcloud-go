package fake

import (
	"context"
	"fmt"
	"strings"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
)

type FakeTracks struct {
	Data *Data
}

func (c *FakeTracks) Get(ctx context.Context, id string) (*v1.Track, error) {
	if track, ok := c.Data.TracksMap[id]; ok {
		return track, nil
	}
	return nil, fmt.Errorf("request failed with status 404 (body 0 bytes): track %s not found", id)
}

func (c *FakeTracks) List(ctx context.Context, opts v1.ListOptions) (*v1.TrackList, error) {
	list := &v1.TrackList{}
	for _, track := range c.Data.TracksMap {
		if opts.Q != "" && !strings.Contains(track.Title, opts.Q) {
			continue
		}
		list.Collection = append(list.Collection, *track)
	}
	return list, nil
}

func (c *FakeTracks) Search(ctx context.Context, query string, limit int) (*v1.TrackList, error) {
	return c.List(ctx, v1.ListOptions{Q: query, Limit: limit})
}

func (c *FakeTracks) Create(ctx context.Context, track *v1.Track, audio *v1.FileUpdate, cover *v1.FileUpdate) (*v1.Track, error) {
	track.ID = 12345
	track.PermalinkURL = "http://fake.soundcloud.com/track/12345"
	c.Data.TracksMap["12345"] = track
	return track, nil
}

func (c *FakeTracks) Update(ctx context.Context, trackID string, track *v1.Track) (*v1.Track, error) {
	// Snapshot the input by value so tests can assert what the caller
	// actually sent — see TrackUpdateCalls doc on Data.
	c.Data.TrackUpdateCalls = append(c.Data.TrackUpdateCalls, *track)
	existing, ok := c.Data.TracksMap[trackID]
	if !ok {
		return nil, fmt.Errorf("request failed with status 404 (body 0 bytes): track %s not found", trackID)
	}
	if track.Title != "" {
		existing.Title = track.Title
	}
	if track.Description != "" {
		existing.Description = track.Description
	}
	if track.Genre != "" {
		existing.Genre = track.Genre
	}
	if track.Sharing != "" {
		existing.Sharing = track.Sharing
	}
	if track.TagList != "" {
		existing.TagList = track.TagList
	}
	if track.License != "" {
		existing.License = track.License
	}
	if track.LabelName != "" {
		existing.LabelName = track.LabelName
	}
	if track.MetadataArtist != "" {
		existing.MetadataArtist = track.MetadataArtist
	}
	return existing, nil
}

func (c *FakeTracks) UpdateFiles(ctx context.Context, trackID string, cover, audio *v1.FileUpdate) (*v1.Track, error) {
	existing, ok := c.Data.TracksMap[trackID]
	if !ok {
		return nil, fmt.Errorf("request failed with status 404 (body 0 bytes): track %s not found", trackID)
	}
	return existing, nil
}

func (c *FakeTracks) Delete(ctx context.Context, id string) error {
	if _, ok := c.Data.TracksMap[id]; !ok {
		return fmt.Errorf("request failed with status 404 (body 0 bytes): track %s not found", id)
	}
	delete(c.Data.TracksMap, id)
	return nil
}

func (c *FakeTracks) GetStreams(ctx context.Context, id string) (*v1.Streams, error) {
	if _, ok := c.Data.TracksMap[id]; !ok {
		return nil, fmt.Errorf("request failed with status 404 (body 0 bytes): track %s not found", id)
	}
	return &v1.Streams{
		HTTPMP3128URL: fmt.Sprintf("http://fake.soundcloud.com/stream/%s.mp3", id),
	}, nil
}

func (c *FakeTracks) GetComments(ctx context.Context, id string, opts v1.ListOptions) (*v1.CommentList, error) {
	list := &v1.CommentList{}
	if comments, ok := c.Data.CommentsMap[id]; ok {
		for _, comment := range comments {
			list.Collection = append(list.Collection, *comment)
		}
	}
	return list, nil
}

func (c *FakeTracks) GetFavoriters(ctx context.Context, id string, opts v1.ListOptions) (*v1.UserList, error) {
	list := &v1.UserList{}
	for userURN, trackURNs := range c.Data.LikedTracksMap {
		for _, tURN := range trackURNs {
			if tURN == id {
				if user, ok := c.Data.UsersMap[userURN]; ok {
					list.Collection = append(list.Collection, *user)
				}
				break
			}
		}
	}
	return list, nil
}

func (c *FakeTracks) GetReposters(ctx context.Context, id string, opts v1.ListOptions) (*v1.UserList, error) {
	list := &v1.UserList{}
	for userURN, trackURNs := range c.Data.RepostedTracksMap {
		for _, tURN := range trackURNs {
			if tURN == id {
				if user, ok := c.Data.UsersMap[userURN]; ok {
					list.Collection = append(list.Collection, *user)
				}
				break
			}
		}
	}
	return list, nil
}

func (c *FakeTracks) GetRelated(ctx context.Context, id string, opts v1.ListOptions) (*v1.TrackList, error) {
	list := &v1.TrackList{}
	count := 0
	for trackID, track := range c.Data.TracksMap {
		if trackID == id {
			continue
		}
		if opts.Limit > 0 && count >= opts.Limit {
			break
		}
		list.Collection = append(list.Collection, *track)
		count++
	}
	return list, nil
}
