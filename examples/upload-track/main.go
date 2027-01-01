// Command upload-track uploads an audio file, with optional cover art, as a new
// private SoundCloud track.
//
//	SOUNDCLOUD_CLIENT_ID=... SOUNDCLOUD_ACCESS_TOKEN=... \
//	  go run ./examples/upload-track -audio song.wav -cover cover.jpg -title "Night Bus"
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	clientset "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned"
)

func main() {
	audioPath := flag.String("audio", "", "path to the audio file (required)")
	coverPath := flag.String("cover", "", "path to a cover image (optional)")
	title := flag.String("title", "", "track title (required)")
	sharing := flag.String("sharing", "private", "public or private")
	flag.Parse()
	if *audioPath == "" || *title == "" {
		flag.Usage()
		os.Exit(2)
	}

	client, err := clientset.NewForConfig(os.Getenv("SOUNDCLOUD_ACCESS_TOKEN"), os.Getenv("SOUNDCLOUD_CLIENT_ID"))
	if err != nil {
		log.Fatal(err)
	}

	audio, err := os.Open(*audioPath)
	if err != nil {
		log.Fatal(err)
	}
	defer audio.Close()

	// The cover is optional: a nil *FileUpdate means "no artwork".
	var cover *v1.FileUpdate
	if *coverPath != "" {
		f, err := os.Open(*coverPath)
		if err != nil {
			log.Fatal(err)
		}
		defer f.Close()
		cover = &v1.FileUpdate{Filename: filepath.Base(*coverPath), Reader: f}
	}

	downloadable := false
	track, err := client.SoundcloudV1().Tracks().Create(context.Background(),
		&v1.Track{
			Title:        *title,
			Sharing:      *sharing,
			Genre:        "Electronic",
			TagList:      `ambient "field recording"`,
			Downloadable: &downloadable,
		},
		&v1.FileUpdate{Filename: filepath.Base(*audioPath), Reader: audio},
		cover,
	)
	if err != nil {
		log.Fatalf("upload: %v", err)
	}
	fmt.Printf("uploaded %q as %s\n%s\n", track.Title, track.URN, track.PermalinkURL)
}
