package v1

import (
	"net/url"

	"github.com/mechanical-collective/soundcloud-go/pkg/client/rest"
)

type SoundcloudV1Interface interface {
	RESTClient() rest.Interface
	UsersGetter
	TracksGetter
	PlaylistsGetter
	AlbumsGetter
	CommentsGetter
	MeGetter
	LikesGetter
	RepostsGetter
	ResolverGetter
}

type SoundcloudV1Client struct {
	restClient rest.Interface
	baseURL    *url.URL
	token      string
	clientID   string
}

func (c *SoundcloudV1Client) Users() UserInterface {
	return newUsers(c)
}

func (c *SoundcloudV1Client) Tracks() TrackInterface {
	return newTracks(c)
}

func (c *SoundcloudV1Client) Playlists() PlaylistInterface {
	return newPlaylists(c)
}

func (c *SoundcloudV1Client) Albums() AlbumInterface {
	return newAlbums(c)
}

func (c *SoundcloudV1Client) Comments(trackID string) CommentInterface {
	return newComments(c, trackID)
}

func (c *SoundcloudV1Client) Me() MeInterface {
	return newMe(c)
}

func (c *SoundcloudV1Client) Likes() LikesInterface {
	return newLikes(c)
}

func (c *SoundcloudV1Client) Reposts() RepostsInterface {
	return newReposts(c)
}

func (c *SoundcloudV1Client) Resolver() ResolverInterface {
	return newResolver(c.baseURL, c.token, c.clientID)
}

// RESTClient returns the underlying REST client.
func (c *SoundcloudV1Client) RESTClient() rest.Interface {
	if c == nil {
		return nil
	}
	return c.restClient
}

// NewForConfig creates a new SoundcloudV1Client for the given token and client ID.
func NewForConfig(token string, clientID string) (*SoundcloudV1Client, error) {
	baseURL, _ := url.Parse("https://api.soundcloud.com")
	client, err := rest.NewRESTClient(baseURL, token, clientID, nil)
	if err != nil {
		return nil, err
	}
	return &SoundcloudV1Client{
		restClient: client,
		baseURL:    baseURL,
		token:      token,
		clientID:   clientID,
	}, nil
}

// New creates a new SoundcloudV1Client from an existing RESTClient.
// Resolver will use an empty base URL; prefer NewForConfig when possible.
func New(c rest.Interface) *SoundcloudV1Client {
	base, _ := url.Parse("https://api.soundcloud.com")
	return &SoundcloudV1Client{restClient: c, baseURL: base}
}
