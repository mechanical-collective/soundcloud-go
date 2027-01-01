// Command quickstart signs in interactively and lists your five most recent
// tracks.
//
//	SOUNDCLOUD_CLIENT_ID=... SOUNDCLOUD_CLIENT_SECRET=... go run ./examples/quickstart
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	"github.com/mechanical-collective/soundcloud-go/pkg/client/auth"
	clientset "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned"
)

func main() {
	clientID := os.Getenv("SOUNDCLOUD_CLIENT_ID")
	clientSecret := os.Getenv("SOUNDCLOUD_CLIENT_SECRET")

	if clientID == "" || clientSecret == "" {
		log.Fatal("Please set SOUNDCLOUD_CLIENT_ID and SOUNDCLOUD_CLIENT_SECRET environment variables")
	}

	// 1. Get Access Token using Authorization Code Flow (Interactive)
	token, err := auth.Login(clientID, clientSecret)
	if err != nil {
		log.Fatalf("Error getting token: %v", err)
	}
	fmt.Println("Signed in.")

	// 2. Create the Client
	client, err := clientset.NewForConfig(token, clientID)
	if err != nil {
		log.Fatalf("Error creating client: %v", err)
	}

	// 3. Use the Client
	listTracks(client)
}

func listTracks(client clientset.Interface) {
	ctx := context.Background()

	me, err := client.SoundcloudV1().Me().Get(ctx)
	if err != nil {
		log.Fatalf("Error getting me: %v", err)
	}
	fmt.Printf("Found me: %s\n", me.Username)

	tracks, err := client.SoundcloudV1().Me().ListTracks(ctx, v1.ListOptions{Limit: 5})
	if err != nil {
		log.Fatalf("Error listing tracks: %v", err)
	}

	fmt.Printf("Found %d tracks:\n", len(tracks.Collection))
	for _, track := range tracks.Collection {
		username := "unknown"
		if track.User != nil {
			username = track.User.Username
		}
		fmt.Printf("- %s by %s (URN: %s)\n", track.Title, username, track.URN)
	}
}
