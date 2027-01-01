// Command refresh-token keeps a SoundCloud token fresh across runs by storing
// it in a JSON file and refreshing it shortly before it expires.
//
// The first run does the interactive login; later runs reuse or refresh the
// stored token without opening a browser.
//
//	SOUNDCLOUD_CLIENT_ID=... SOUNDCLOUD_CLIENT_SECRET=... \
//	  go run ./examples/refresh-token -store token.json
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/mechanical-collective/soundcloud-go/pkg/client/auth"
	clientset "github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned"
)

type storedToken struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func main() {
	store := flag.String("store", "token.json", "where to keep the token (it is a credential: keep it private)")
	flag.Parse()
	clientID := os.Getenv("SOUNDCLOUD_CLIENT_ID")
	clientSecret := os.Getenv("SOUNDCLOUD_CLIENT_SECRET")

	tok, err := load(*store)
	switch {
	case errors.Is(err, os.ErrNotExist):
		resp, err := auth.LoginFull(clientID, clientSecret)
		if err != nil {
			log.Fatalf("login: %v", err)
		}
		tok = fromResponse(resp)
	case err != nil:
		log.Fatal(err)
	case time.Until(tok.ExpiresAt) < 5*time.Minute:
		resp, err := auth.RefreshToken(tok.RefreshToken, clientID, clientSecret)
		var tokenErr *auth.TokenError
		if errors.As(err, &tokenErr) && tokenErr.Code == "invalid_grant" {
			log.Fatalf("refresh token no longer valid; delete %s and log in again", *store)
		}
		if err != nil {
			log.Fatalf("refresh: %v", err)
		}
		tok = fromResponse(resp)
	}
	if err := save(*store, tok); err != nil {
		log.Fatal(err)
	}

	client, err := clientset.NewForConfig(tok.AccessToken, clientID)
	if err != nil {
		log.Fatal(err)
	}
	me, err := client.SoundcloudV1().Me().Get(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("signed in as %s; token valid until %s\n", me.Username, tok.ExpiresAt.Format(time.RFC3339))
}

func fromResponse(r *auth.TokenResponse) storedToken {
	t := storedToken{AccessToken: r.AccessToken, RefreshToken: r.RefreshToken}
	if r.ExpiresIn > 0 {
		t.ExpiresAt = time.Now().Add(time.Duration(r.ExpiresIn) * time.Second)
	}
	return t
}

func load(path string) (storedToken, error) {
	var t storedToken
	b, err := os.ReadFile(path)
	if err != nil {
		return t, err
	}
	return t, json.Unmarshal(b, &t)
}

func save(path string, t storedToken) error {
	b, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}
