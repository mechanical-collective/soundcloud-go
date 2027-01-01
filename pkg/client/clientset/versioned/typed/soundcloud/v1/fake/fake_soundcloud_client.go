package fake

import (
	v1 "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned/typed/soundcloud/v1"
	"github.com/mechanical-collective/soundcloud-go/pkg/client/rest"

	api "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
)

// Data holds the in-memory state shared across all fake resource clients.
type Data struct {
	UsersMap     map[string]*api.User
	TracksMap    map[string]*api.Track
	PlaylistsMap map[string]*api.Playlist
	CommentsMap  map[string][]*api.Comment
	// Per-user relationship maps (keyed by user URN)
	FollowersMap         map[string][]string // userURN → follower URNs
	FollowingsMap        map[string][]string // userURN → following URNs
	LikedTracksMap       map[string][]string // userURN → track URNs
	LikedPlaylistsMap    map[string][]string // userURN → playlist URNs
	RepostedTracksMap    map[string][]string // userURN → track URNs
	RepostedPlaylistsMap map[string][]string // userURN → playlist URNs

	// TrackUpdateCalls captures the input payload of every Tracks().Update
	// call, by value (snapshot). Use this in tests to assert which fields a
	// caller actually sent — relying on TracksMap state isn't enough because
	// the fake mutates the stored entry by pointer, so test reads can't tell
	// "this field was sent" from "this field was already there".
	TrackUpdateCalls []api.Track
}

type FakeSoundcloudV1 struct {
	Data *Data
}

func (c *FakeSoundcloudV1) Users() v1.UserInterface {
	return &FakeUsers{Data: c.Data}
}

func (c *FakeSoundcloudV1) Tracks() v1.TrackInterface {
	return &FakeTracks{Data: c.Data}
}

func (c *FakeSoundcloudV1) Playlists() v1.PlaylistInterface {
	return &FakePlaylists{Data: c.Data}
}

func (c *FakeSoundcloudV1) Albums() v1.AlbumInterface {
	return &FakeAlbums{Data: c.Data, Playlists: &FakePlaylists{Data: c.Data}}
}

func (c *FakeSoundcloudV1) Comments(trackID string) v1.CommentInterface {
	return &FakeComments{Data: c.Data, TrackID: trackID}
}

func (c *FakeSoundcloudV1) Me() v1.MeInterface {
	return &FakeMe{Data: c.Data}
}

func (c *FakeSoundcloudV1) Likes() v1.LikesInterface {
	return &FakeLikes{Data: c.Data}
}

func (c *FakeSoundcloudV1) Reposts() v1.RepostsInterface {
	return &FakeReposts{Data: c.Data}
}

func (c *FakeSoundcloudV1) Resolver() v1.ResolverInterface {
	return &FakeResolver{}
}

func (c *FakeSoundcloudV1) RESTClient() rest.Interface {
	return nil
}
