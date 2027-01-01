// Command partial-update changes only the fields you pass, leaving everything
// else on the track as it is.
//
//	SOUNDCLOUD_CLIENT_ID=... SOUNDCLOUD_ACCESS_TOKEN=... \
//	  go run ./examples/partial-update -track 123456789 -label "Night Shift" -downloadable=false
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
	trackID := flag.String("track", "", "track ID (required)")
	label := flag.String("label", "", "new label name")
	downloadable := flag.String("downloadable", "", "true or false; omit to leave as is")
	flag.Parse()
	if *trackID == "" {
		flag.Usage()
		os.Exit(2)
	}

	// Update sends only non-zero fields, so this Track touches nothing but
	// what was asked for.
	patch := &v1.Track{LabelName: *label}

	// Downloadable is a *bool: nil leaves it alone, a pointer to false sets
	// it false. A plain bool could not tell those apart.
	if *downloadable != "" {
		d, err := strconv.ParseBool(*downloadable)
		if err != nil {
			log.Fatalf("-downloadable: %v", err)
		}
		patch.Downloadable = &d
	}

	client, err := clientset.NewForConfig(os.Getenv("SOUNDCLOUD_ACCESS_TOKEN"), os.Getenv("SOUNDCLOUD_CLIENT_ID"))
	if err != nil {
		log.Fatal(err)
	}
	track, err := client.SoundcloudV1().Tracks().Update(context.Background(), *trackID, patch)
	if err != nil {
		log.Fatalf("update: %v", err)
	}
	fmt.Printf("%q: label=%q downloadable=%v\n", track.Title, track.LabelName, track.Downloadable != nil && *track.Downloadable)
}
