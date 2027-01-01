package testing

import (
	"context"
	"testing"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	"github.com/mechanical-collective/soundcloud-go/pkg/client/clientset/versioned/fake"
)

func TestRetitle_SendsOnlyTheTitle(t *testing.T) {
	// The fake keys seeded tracks by URN, so that is the ID to pass.
	sc := fake.NewSimpleClientset(&v1.Track{
		URN:   "soundcloud:tracks:1",
		Title: "Night Bus",
		Genre: "Electronic",
	})

	if err := Retitle(context.Background(), sc, "soundcloud:tracks:1", "[Remastered]"); err != nil {
		t.Fatal(err)
	}

	// TrackUpdateCalls records each Update payload by value, so the test can
	// see what was SENT, not just what the stored track ended up as.
	calls := sc.Data.TrackUpdateCalls
	if len(calls) != 1 {
		t.Fatalf("want 1 update, got %d", len(calls))
	}
	if calls[0].Title != "[Remastered] Night Bus" {
		t.Errorf("title: got %q", calls[0].Title)
	}
	if calls[0].Genre != "" {
		t.Errorf("genre was sent (%q); a partial update must leave it alone", calls[0].Genre)
	}
}

func TestRetitle_SkipsATrackAlreadyRetitled(t *testing.T) {
	sc := fake.NewSimpleClientset(&v1.Track{URN: "soundcloud:tracks:1", Title: "[Remastered] Night Bus"})

	if err := Retitle(context.Background(), sc, "soundcloud:tracks:1", "[Remastered]"); err != nil {
		t.Fatal(err)
	}
	if n := len(sc.Data.TrackUpdateCalls); n != 0 {
		t.Errorf("want no update, got %d", n)
	}
}

func TestRetitle_ReportsAMissingTrack(t *testing.T) {
	sc := fake.NewSimpleClientset()
	if err := Retitle(context.Background(), sc, "soundcloud:tracks:404", "[Remastered]"); err == nil {
		t.Fatal("want an error for a track that does not exist")
	}
}
