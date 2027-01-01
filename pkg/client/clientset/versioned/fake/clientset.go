package fake

import (
	"fmt"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	soundcloudv1 "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned/typed/soundcloud/v1"
	fakesoundcloudv1 "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned/typed/soundcloud/v1/fake"
)

// Clientset implements clientset.Interface.
type Clientset struct {
	Data *fakesoundcloudv1.Data
}

func (c *Clientset) SoundcloudV1() soundcloudv1.SoundcloudV1Interface {
	return &fakesoundcloudv1.FakeSoundcloudV1{Data: c.Data}
}

// NewSimpleClientset returns a clientset that will respond with the provided objects.
func NewSimpleClientset(objects ...interface{}) *Clientset {
	data := &fakesoundcloudv1.Data{
		UsersMap:             make(map[string]*v1.User),
		TracksMap:            make(map[string]*v1.Track),
		PlaylistsMap:         make(map[string]*v1.Playlist),
		CommentsMap:          make(map[string][]*v1.Comment),
		FollowersMap:         make(map[string][]string),
		FollowingsMap:        make(map[string][]string),
		LikedTracksMap:       make(map[string][]string),
		LikedPlaylistsMap:    make(map[string][]string),
		RepostedTracksMap:    make(map[string][]string),
		RepostedPlaylistsMap: make(map[string][]string),
	}

	for _, obj := range objects {
		switch o := obj.(type) {
		case *v1.User:
			id := o.URN
			if id == "" {
				id = o.Username
			}
			data.UsersMap[id] = o
		case *v1.Track:
			data.TracksMap[o.URN] = o
		case *v1.Playlist:
			data.PlaylistsMap[o.URN] = o
		case *v1.Comment:
			key := fmt.Sprintf("%d", o.TrackID)
			data.CommentsMap[key] = append(data.CommentsMap[key], o)
		}
	}

	return &Clientset{Data: data}
}
