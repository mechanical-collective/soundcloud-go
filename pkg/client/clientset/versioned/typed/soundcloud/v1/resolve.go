package v1

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

type ResolverGetter interface {
	Resolver() ResolverInterface
}

// ResolverInterface resolves SoundCloud web URLs to their API equivalents.
type ResolverInterface interface {
	// Resolve takes a soundcloud.com URL and returns the canonical API URL for
	// that resource (e.g. https://api.soundcloud.com/tracks/123456789).
	Resolve(ctx context.Context, soundcloudURL string) (string, error)
}

type resolver struct {
	base     *url.URL
	token    string
	clientID string
}

func newResolver(base *url.URL, token, clientID string) *resolver {
	return &resolver{base: base, token: token, clientID: clientID}
}

func (r *resolver) Resolve(ctx context.Context, soundcloudURL string) (string, error) {
	u := *r.base
	u.Path = "/resolve"
	u.RawQuery = "url=" + url.QueryEscape(soundcloudURL)

	// Use a client that does not follow redirects so we can capture Location.
	noRedirectClient := &http.Client{
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", fmt.Errorf("resolve: build request: %w", err)
	}
	if r.token != "" {
		req.Header.Set("Authorization", "OAuth "+r.token)
	}
	if r.clientID != "" {
		req.Header.Set("Client-ID", r.clientID)
	}

	resp, err := noRedirectClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("resolve: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusFound || resp.StatusCode == http.StatusMovedPermanently {
		loc := resp.Header.Get("Location")
		if loc == "" {
			return "", fmt.Errorf("resolve: empty Location header in %d response", resp.StatusCode)
		}
		return loc, nil
	}
	return "", fmt.Errorf("resolve: unexpected status %d", resp.StatusCode)
}
