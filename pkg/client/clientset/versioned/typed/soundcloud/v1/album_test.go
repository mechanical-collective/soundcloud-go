package v1

import (
	"context"
	"net/http"
	"testing"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
)

func TestAlbums_Create_ForcesAlbumType(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/playlists" {
			t.Errorf("expected /playlists, got %s", r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if got := r.FormValue("playlist[set_type]"); got != "album" {
			t.Errorf("set_type = %q, want album", got)
		}
		if got := r.FormValue("playlist[title]"); got != "Debut LP" {
			t.Errorf("title = %q, want Debut LP", got)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 1, "title": "Debut LP", "playlist_type": "album"}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	// Caller does NOT set PlaylistType — the wrapper must add it.
	got, err := client.Albums().Create(context.Background(), &v1.Playlist{Title: "Debut LP"}, nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got.PlaylistType != "album" {
		t.Errorf("returned PlaylistType = %q, want album", got.PlaylistType)
	}
}

func TestAlbums_Create_DoesNotMutateCaller(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 1}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	input := &v1.Playlist{Title: "Original"}
	if _, err := client.Albums().Create(context.Background(), input, nil); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if input.PlaylistType != "" {
		t.Errorf("caller's PlaylistType was mutated to %q", input.PlaylistType)
	}
}

func TestAlbums_Update_ForcesAlbumType(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if got := r.FormValue("playlist[set_type]"); got != "album" {
			t.Errorf("set_type = %q, want album", got)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 5}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	if _, err := client.Albums().Update(context.Background(), "5", &v1.Playlist{Title: "Renamed"}); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
}

func TestAlbums_List_FiltersToAlbums(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		// Mix of types — only the album should come back.
		if _, err := w.Write([]byte(`{"collection": [
			{"id": 1, "playlist_type": "album"},
			{"id": 2, "playlist_type": "ep single"},
			{"id": 3},
			{"id": 4, "playlist_type": "album"}
		]}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	got, err := client.Albums().List(context.Background(), v1.ListOptions{})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(got.Collection) != 2 {
		t.Fatalf("got %d entries, want 2", len(got.Collection))
	}
	if got.Collection[0].ID != 1 || got.Collection[1].ID != 4 {
		t.Errorf("got IDs %d, %d; want 1, 4", got.Collection[0].ID, got.Collection[1].ID)
	}
}

func TestAlbums_Get_PassThrough(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/playlists/8" {
			t.Errorf("path = %s, want /playlists/8", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 8, "playlist_type": "album"}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	got, err := client.Albums().Get(context.Background(), "8")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != 8 {
		t.Errorf("ID = %d, want 8", got.ID)
	}
}

func TestAlbums_TrackManagement_PassThrough(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		// Caller went through Albums().SetTracks — type is not forced here on purpose,
		// since playlist_type is a sticky attribute set at creation time.
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 3}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	if _, err := client.Albums().SetTracks(context.Background(), "3", []int64{1, 2}); err != nil {
		t.Fatalf("SetTracks() error = %v", err)
	}
}
