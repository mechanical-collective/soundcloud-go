// Package testing shows how to unit-test code that uses soundcloud-go with the
// fake clientset, without touching the network.
package testing

import (
	"context"
	"fmt"
	"strings"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	clientset "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned"
)

// Retitle prefixes a track's title, e.g. "[Remastered] Night Bus". It takes
// clientset.Interface rather than *clientset.Clientset, which is what lets a
// test hand it the fake.
func Retitle(ctx context.Context, sc clientset.Interface, trackID, prefix string) error {
	tracks := sc.SoundcloudV1().Tracks()
	t, err := tracks.Get(ctx, trackID)
	if err != nil {
		return fmt.Errorf("get track %s: %w", trackID, err)
	}
	if strings.HasPrefix(t.Title, prefix) {
		return nil // already done; don't send a no-op update
	}
	_, err = tracks.Update(ctx, trackID, &v1.Track{Title: prefix + " " + t.Title})
	return err
}
