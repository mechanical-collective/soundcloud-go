package v1

import (
	"context"
	"fmt"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	"github.com/mechanical-collective/soundcloud-go/pkg/client/rest"
)

type CommentsGetter interface {
	Comments(trackID string) CommentInterface
}

type CommentInterface interface {
	List(ctx context.Context, opts v1.ListOptions) (*v1.CommentList, error)
	Create(ctx context.Context, comment *v1.Comment) (*v1.Comment, error)
}

type comments struct {
	client  rest.Interface
	trackID string
}

func newComments(c *SoundcloudV1Client, trackID string) *comments {
	return &comments{
		client:  c.RESTClient(),
		trackID: trackID,
	}
}

func (c *comments) List(ctx context.Context, opts v1.ListOptions) (result *v1.CommentList, err error) {
	result = &v1.CommentList{}
	req := c.client.Get().
		Resource("tracks").
		Name(c.trackID).
		Resource("comments")

	if opts.Limit > 0 {
		req.Param("limit", fmt.Sprintf("%d", opts.Limit))
	}
	if opts.LinkedPartitioning {
		req.Param("linked_partitioning", "true")
	}
	err = req.Do(ctx).Into(result)
	return
}

func (c *comments) Create(ctx context.Context, comment *v1.Comment) (result *v1.Comment, err error) {
	result = &v1.Comment{}
	err = c.client.Post().
		Resource("tracks").
		Name(c.trackID).
		Resource("comments").
		Body(comment).
		Do(ctx).
		Into(result)
	return
}
