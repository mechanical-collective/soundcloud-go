// Command search finds playable tracks by query, genre and tempo.
//
//	SOUNDCLOUD_CLIENT_ID=... SOUNDCLOUD_ACCESS_TOKEN=... \
//	  go run ./examples/search -q "dub techno" -bpm-from 118 -bpm-to 124
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	clientset "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned"
)

func main() {
	q := flag.String("q", "", "free-text query")
	genres := flag.String("genres", "", "comma-separated genres")
	bpmFrom := flag.Float64("bpm-from", 0, "minimum BPM")
	bpmTo := flag.Float64("bpm-to", 0, "maximum BPM")
	limit := flag.Int("limit", 20, "results per page")
	flag.Parse()

	client, err := clientset.NewForConfig(os.Getenv("SOUNDCLOUD_ACCESS_TOKEN"), os.Getenv("SOUNDCLOUD_CLIENT_ID"))
	if err != nil {
		log.Fatal(err)
	}

	tracks, err := client.SoundcloudV1().Tracks().List(context.Background(), v1.ListOptions{
		Q:       *q,
		Genres:  *genres,
		BPMFrom: *bpmFrom,
		BPMTo:   *bpmTo,
		Access:  []string{"playable"},
		Limit:   *limit,
	})
	if err != nil {
		log.Fatalf("search: %v", err)
	}

	for _, t := range tracks.Collection {
		artist := "unknown"
		if t.User != nil {
			artist = t.User.Username
		}
		length := (time.Duration(t.Duration) * time.Millisecond).Round(time.Second)
		fmt.Printf("%-40.40s  %-20.20s  %6s  %s\n", t.Title, artist, length, t.PermalinkURL)
	}
	if tracks.NextHref != "" {
		fmt.Println("(more results: raise -limit, or page with ListOptions.Offset)")
	}
}
