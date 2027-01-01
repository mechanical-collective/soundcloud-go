// Command resolve turns a soundcloud.com link into an API resource and
// fetches it.
//
//	SOUNDCLOUD_CLIENT_ID=... SOUNDCLOUD_ACCESS_TOKEN=... \
//	  go run ./examples/resolve https://soundcloud.com/artist/track-name
package main

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"path"
	"strings"

	clientset "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: resolve SOUNDCLOUD_URL")
		os.Exit(2)
	}

	client, err := clientset.NewForConfig(os.Getenv("SOUNDCLOUD_ACCESS_TOKEN"), os.Getenv("SOUNDCLOUD_CLIENT_ID"))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// Resolve returns the canonical API URL, e.g.
	// https://api.soundcloud.com/tracks/123456789
	apiURL, err := client.SoundcloudV1().Resolver().Resolve(ctx, os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	u, err := url.Parse(apiURL)
	if err != nil {
		log.Fatal(err)
	}
	kind, id := path.Split(u.Path) // "/tracks/", "123456789"

	switch strings.Trim(kind, "/") {
	case "tracks":
		t, err := client.SoundcloudV1().Tracks().Get(ctx, id)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("track %q, %d plays\n", t.Title, t.PlaybackCount)
	case "playlists":
		p, err := client.SoundcloudV1().Playlists().Get(ctx, id)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s %q, %d tracks\n", p.PlaylistType, p.Title, p.TrackCount)
	case "users":
		usr, err := client.SoundcloudV1().Users().Get(ctx, id)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("user %s, %d followers\n", usr.Username, usr.FollowersCount)
	default:
		fmt.Println("resolved to", apiURL)
	}
}
