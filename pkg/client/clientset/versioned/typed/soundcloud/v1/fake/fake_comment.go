package fake

import (
	"context"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
)

type FakeComments struct {
	Data    *Data
	TrackID string
}

func (c *FakeComments) List(ctx context.Context, opts v1.ListOptions) (*v1.CommentList, error) {
	list := &v1.CommentList{}
	if comments, ok := c.Data.CommentsMap[c.TrackID]; ok {
		for _, comment := range comments {
			list.Collection = append(list.Collection, *comment)
		}
	}
	return list, nil
}

func (c *FakeComments) Create(ctx context.Context, comment *v1.Comment) (*v1.Comment, error) {
	c.Data.CommentsMap[c.TrackID] = append(c.Data.CommentsMap[c.TrackID], comment)
	return comment, nil
}
