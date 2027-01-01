package versioned

import (
	soundcloudv1 "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned/typed/soundcloud/v1"
	"github.com/mechanical-collective/soundcloud-go/pkg/client/rest"
)

type Interface interface {
	SoundcloudV1() soundcloudv1.SoundcloudV1Interface
}

type Clientset struct {
	soundcloudV1 *soundcloudv1.SoundcloudV1Client
}

func (c *Clientset) SoundcloudV1() soundcloudv1.SoundcloudV1Interface {
	return c.soundcloudV1
}

// NewForConfig creates a new Clientset for the given config.
func NewForConfig(token string, clientID string) (*Clientset, error) {
	var cs Clientset
	var err error
	cs.soundcloudV1, err = soundcloudv1.NewForConfig(token, clientID)
	if err != nil {
		return nil, err
	}
	return &cs, nil
}

// New creates a new Clientset for the given RESTClient.
func New(c rest.Interface) *Clientset {
	var cs Clientset
	cs.soundcloudV1 = soundcloudv1.New(c)
	return &cs
}
