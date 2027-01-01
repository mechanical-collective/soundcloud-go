package fake

import (
	"context"
	"fmt"
)

type FakeResolver struct{}

// Resolve returns a fake API URL based on the provided SoundCloud web URL.
func (r *FakeResolver) Resolve(ctx context.Context, soundcloudURL string) (string, error) {
	if soundcloudURL == "" {
		return "", fmt.Errorf("resolve: empty URL")
	}
	return "https://api.soundcloud.com/tracks/fake-resolved-id", nil
}
