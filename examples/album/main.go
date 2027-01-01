// Command album creates a private album from existing tracks, in order.
//
//	SOUNDCLOUD_CLIENT_ID=... SOUNDCLOUD_ACCESS_TOKEN=... \
//	  go run ./examples/album -title "Late Returns" 1234567 2345678 3456789
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	clientset "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned"
)

func main() {
	title := flag.String("title", "", "album title (required)")
	releaseDate := flag.String("release-date", "", "release date, yyyy-mm-dd (optional)")
	flag.Parse()
	if *title == "" || flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: album -title TITLE TRACK_ID...")
		os.Exit(2)
	}

	var trackIDs []int64
	for _, arg := range flag.Args() {
		id, err := strconv.ParseInt(arg, 10, 64)
		if err != nil {
			log.Fatalf("track id %q: %v", arg, err)
		}
		trackIDs = append(trackIDs, id)
	}

	client, err := clientset.NewForConfig(os.Getenv("SOUNDCLOUD_ACCESS_TOKEN"), os.Getenv("SOUNDCLOUD_CLIENT_ID"))
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	albums := client.SoundcloudV1().Albums()

	// Albums() pins playlist_type=album on every write, so this is an album,
	// not a plain playlist. ReleaseDate is the write-side field; responses
	// carry it back as ReleaseYear/Month/Day.
	album, err := albums.Create(ctx, &v1.Playlist{
		Title:       *title,
		Sharing:     "private",
		ReleaseDate: *releaseDate,
	}, nil)
	if err != nil {
		log.Fatalf("create album: %v", err)
	}

	// SetTracks replaces the whole track list with exactly these IDs, in order.
	id := strconv.FormatInt(album.ID, 10)
	album, err = albums.SetTracks(ctx, id, trackIDs)
	if err != nil {
		log.Fatalf("set tracks: %v", err)
	}
	fmt.Printf("album %q has %d tracks\n%s\n", album.Title, album.TrackCount, album.PermalinkURL)
}
