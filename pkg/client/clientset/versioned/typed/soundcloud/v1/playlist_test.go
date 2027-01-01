package v1

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	"github.com/mechanical-collective/soundcloud-go/pkg/client/rest"
)

func TestPlaylists_Get(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/playlists/77" {
			t.Errorf("expected path /playlists/77, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 77, "title": "Best Of", "playlist_type": "album"}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	got, err := client.Playlists().Get(context.Background(), "77")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != 77 || got.PlaylistType != "album" {
		t.Errorf("Get() = %+v, want ID=77, PlaylistType=album", got)
	}
}

func TestPlaylists_List(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/playlists" {
			t.Errorf("expected /playlists, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("q") != "ambient" {
			t.Errorf("expected q=ambient, got %s", r.URL.Query().Get("q"))
		}
		if r.URL.Query().Get("limit") != "5" {
			t.Errorf("expected limit=5, got %s", r.URL.Query().Get("limit"))
		}
		if r.URL.Query().Get("linked_partitioning") != "true" {
			t.Errorf("expected linked_partitioning=true, got %s", r.URL.Query().Get("linked_partitioning"))
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"collection": [{"id": 1}, {"id": 2}]}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	got, err := client.Playlists().List(context.Background(), v1.ListOptions{Q: "ambient", Limit: 5})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(got.Collection) != 2 {
		t.Errorf("List() len = %d, want 2", len(got.Collection))
	}
}

func TestPlaylists_Create_FormEncoded(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/playlists" {
			t.Errorf("expected /playlists, got %s", r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/x-www-form-urlencoded") {
			t.Errorf("expected x-www-form-urlencoded, got %s", ct)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if r.FormValue("playlist[title]") != "Mixtape Vol 1" {
			t.Errorf("playlist[title] = %q, want Mixtape Vol 1", r.FormValue("playlist[title]"))
		}
		if r.FormValue("playlist[sharing]") != "public" {
			t.Errorf("playlist[sharing] = %q, want public", r.FormValue("playlist[sharing]"))
		}
		if r.FormValue("playlist[set_type]") != "album" {
			t.Errorf("playlist[set_type] = %q, want album", r.FormValue("playlist[set_type]"))
		}
		got := r.PostForm["playlist[tracks][][id]"]
		want := []string{"10", "20", "30"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("playlist[tracks][][id] = %v, want %v", got, want)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 555, "title": "Mixtape Vol 1"}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	p := &v1.Playlist{
		Title:        "Mixtape Vol 1",
		Sharing:      "public",
		PlaylistType: "album",
		Tracks:       []v1.Track{{ID: 10}, {ID: 20}, {ID: 30}},
	}
	got, err := client.Playlists().Create(context.Background(), p, nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got.ID != 555 {
		t.Errorf("Create() ID = %d, want 555", got.ID)
	}
}

func TestPlaylists_Create_WithCover_Multipart(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			t.Errorf("expected multipart, got %s", r.Header.Get("Content-Type"))
		}
		fields, files := readMultipartFiles(t, r)
		if fields["playlist[title]"] != "With Cover" {
			t.Errorf("title = %q, want With Cover", fields["playlist[title]"])
		}
		cover := files["playlist[artwork_data]"]
		if cover.content != "image bytes" {
			t.Errorf("cover content = %q, want image bytes", cover.content)
		}
		if cover.filename != "cover.png" {
			t.Errorf("cover filename = %q, want cover.png", cover.filename)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 1, "title": "With Cover"}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	p := &v1.Playlist{Title: "With Cover"}
	cover := &v1.FileUpdate{Filename: "cover.png", Reader: strings.NewReader("image bytes")}
	if _, err := client.Playlists().Create(context.Background(), p, cover); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
}

func TestPlaylists_Update_ReleaseDate(t *testing.T) {
	t.Run("ReleaseDate is sent as playlist[release_date]", func(t *testing.T) {
		client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Fatalf("ParseForm: %v", err)
			}
			if got := r.FormValue("playlist[release_date]"); got != "2026-03-17" {
				t.Errorf("playlist[release_date] = %q, want 2026-03-17", got)
			}
			// release_day/month/year are response-only; must never be written.
			for _, k := range []string{"playlist[release_day]", "playlist[release_month]", "playlist[release_year]"} {
				if v := r.FormValue(k); v != "" {
					t.Errorf("%s should not be set, got %q", k, v)
				}
			}
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte(`{"id": 42}`)); err != nil {
				t.Error(err)
			}
		})
		defer close()

		_, err := client.Playlists().Update(context.Background(), "42", &v1.Playlist{ReleaseDate: "2026-03-17"})
		if err != nil {
			t.Fatalf("Update() error = %v", err)
		}
	})

	t.Run("Release{Year,Month,Day} are formatted into playlist[release_date]", func(t *testing.T) {
		client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Fatalf("ParseForm: %v", err)
			}
			if got := r.FormValue("playlist[release_date]"); got != "2026-03-07" {
				t.Errorf("playlist[release_date] = %q, want 2026-03-07", got)
			}
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte(`{"id": 42}`)); err != nil {
				t.Error(err)
			}
		})
		defer close()

		_, err := client.Playlists().Update(context.Background(), "42", &v1.Playlist{
			ReleaseYear: 2026, ReleaseMonth: 3, ReleaseDay: 7,
		})
		if err != nil {
			t.Fatalf("Update() error = %v", err)
		}
	})
}

func TestPlaylists_Update(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		if r.URL.Path != "/playlists/42" {
			t.Errorf("expected /playlists/42, got %s", r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if r.FormValue("playlist[title]") != "Renamed" {
			t.Errorf("title = %q, want Renamed", r.FormValue("playlist[title]"))
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 42, "title": "Renamed"}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	got, err := client.Playlists().Update(context.Background(), "42", &v1.Playlist{Title: "Renamed"})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if got.Title != "Renamed" {
		t.Errorf("Title = %q, want Renamed", got.Title)
	}
}

func TestPlaylists_Delete(t *testing.T) {
	called := false
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.Method != http.MethodDelete {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/playlists/99" {
			t.Errorf("expected /playlists/99, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	})
	defer close()

	if err := client.Playlists().Delete(context.Background(), "99"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if !called {
		t.Error("handler not called")
	}
}

func TestPlaylists_SetTracks(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		if r.URL.Path != "/playlists/7" {
			t.Errorf("expected /playlists/7, got %s", r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		got := r.PostForm["playlist[tracks][][id]"]
		want := []string{"100", "200"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("tracks = %v, want %v", got, want)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 7, "tracks": [{"id": 100}, {"id": 200}]}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	got, err := client.Playlists().SetTracks(context.Background(), "7", []int64{100, 200})
	if err != nil {
		t.Fatalf("SetTracks() error = %v", err)
	}
	if len(got.Tracks) != 2 {
		t.Errorf("returned %d tracks, want 2", len(got.Tracks))
	}
}

func TestPlaylists_SetTracks_Empty_ClearsList(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		// Sending the field with empty value is what signals "clear" to SoundCloud;
		// omitting the field would be treated as no-op.
		got := r.PostForm["playlist[tracks][][id]"]
		if len(got) != 1 || got[0] != "" {
			t.Errorf("expected single empty entry, got %v", got)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 7, "tracks": []}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	if _, err := client.Playlists().SetTracks(context.Background(), "7", nil); err != nil {
		t.Fatalf("SetTracks() error = %v", err)
	}
}

func TestPlaylists_AddTrack(t *testing.T) {
	// AddTrack should GET the playlist, append, then PUT the full list.
	var sawGet, sawPut bool
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			sawGet = true
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte(`{"id": 5, "tracks": [{"id": 1}, {"id": 2}]}`)); err != nil {
				t.Error(err)
			}
		case http.MethodPut:
			sawPut = true
			if err := r.ParseForm(); err != nil {
				t.Fatalf("ParseForm: %v", err)
			}
			got := r.PostForm["playlist[tracks][][id]"]
			want := []string{"1", "2", "3"}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("tracks = %v, want %v", got, want)
			}
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte(`{"id": 5, "tracks": [{"id": 1}, {"id": 2}, {"id": 3}]}`)); err != nil {
				t.Error(err)
			}
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	})
	defer close()

	got, err := client.Playlists().AddTrack(context.Background(), "5", 3)
	if err != nil {
		t.Fatalf("AddTrack() error = %v", err)
	}
	if !sawGet || !sawPut {
		t.Errorf("expected both GET and PUT, got GET=%v PUT=%v", sawGet, sawPut)
	}
	if len(got.Tracks) != 3 {
		t.Errorf("returned %d tracks, want 3", len(got.Tracks))
	}
}

func TestPlaylists_RemoveTrack(t *testing.T) {
	var sawPut bool
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte(`{"id": 5, "tracks": [{"id": 1}, {"id": 2}, {"id": 3}]}`)); err != nil {
				t.Error(err)
			}
		case http.MethodPut:
			sawPut = true
			if err := r.ParseForm(); err != nil {
				t.Fatalf("ParseForm: %v", err)
			}
			got := r.PostForm["playlist[tracks][][id]"]
			want := []string{"1", "3"}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("tracks = %v, want %v", got, want)
			}
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte(`{"id": 5, "tracks": [{"id": 1}, {"id": 3}]}`)); err != nil {
				t.Error(err)
			}
		}
	})
	defer close()

	if _, err := client.Playlists().RemoveTrack(context.Background(), "5", 2); err != nil {
		t.Fatalf("RemoveTrack() error = %v", err)
	}
	if !sawPut {
		t.Error("expected PUT to be called")
	}
}

func TestPlaylists_RemoveTrack_NotPresent_NoPUT(t *testing.T) {
	var sawPut bool
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte(`{"id": 5, "tracks": [{"id": 1}, {"id": 2}]}`)); err != nil {
				t.Error(err)
			}
		case http.MethodPut:
			sawPut = true
		}
	})
	defer close()

	if _, err := client.Playlists().RemoveTrack(context.Background(), "5", 999); err != nil {
		t.Fatalf("RemoveTrack() error = %v", err)
	}
	if sawPut {
		t.Error("PUT should not be called when track is not present")
	}
}

func TestPlaylists_UpdateArtwork(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			t.Errorf("expected multipart, got %s", r.Header.Get("Content-Type"))
		}
		_, files := readMultipartFiles(t, r)
		cover := files["playlist[artwork_data]"]
		if cover.content != "new image" {
			t.Errorf("cover content = %q, want new image", cover.content)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 9, "artwork_url": "https://i1.sndcdn.com/artworks-x.jpg"}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	cover := &v1.FileUpdate{Filename: "art.png", Reader: strings.NewReader("new image")}
	got, err := client.Playlists().UpdateArtwork(context.Background(), "9", cover)
	if err != nil {
		t.Fatalf("UpdateArtwork() error = %v", err)
	}
	if got.ArtworkURL == "" {
		t.Error("expected ArtworkURL to be populated")
	}
}

func TestPlaylists_UpdateArtwork_NilCover_Errors(t *testing.T) {
	// Should fail without ever making a request.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called")
	}))
	defer server.Close()
	baseURL, _ := url.Parse(server.URL)
	restClient, _ := rest.NewRESTClient(baseURL, "", "", http.DefaultClient)
	client := New(restClient)

	if _, err := client.Playlists().UpdateArtwork(context.Background(), "9", nil); err == nil {
		t.Fatal("expected error for nil cover")
	}
}

func TestPlaylists_GetTracks(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/playlists/12/tracks" {
			t.Errorf("path = %s, want /playlists/12/tracks", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"collection": [{"id": 1}, {"id": 2}]}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	got, err := client.Playlists().GetTracks(context.Background(), "12", v1.ListOptions{})
	if err != nil {
		t.Fatalf("GetTracks() error = %v", err)
	}
	if len(got.Collection) != 2 {
		t.Errorf("got %d tracks, want 2", len(got.Collection))
	}
}
