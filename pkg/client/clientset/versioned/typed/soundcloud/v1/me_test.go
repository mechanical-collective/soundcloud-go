package v1

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	"github.com/mechanical-collective/soundcloud-go/pkg/client/rest"
)

func TestMe_Get(t *testing.T) {
	tests := []struct {
		name    string
		handler func(w http.ResponseWriter, r *http.Request)
		wantID  int64
		wantErr bool
	}{
		{
			name: "Get Success",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/me" {
					t.Errorf("Expected path /me, got %s", r.URL.Path)
				}
				w.WriteHeader(http.StatusOK)
				if _, err := w.Write([]byte(`{"id": 123, "username": "testuser"}`)); err != nil {
					t.Errorf("failed to write response: %v", err)
				}
			},
			wantID: 123,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(tt.handler))
			defer server.Close()

			baseURL, _ := url.Parse(server.URL)
			restClient, _ := rest.NewRESTClient(baseURL, "", "", http.DefaultClient)

			scClient := New(restClient)
			meClient := scClient.Me()

			got, err := meClient.Get(context.Background())
			if (err != nil) != tt.wantErr {
				t.Errorf("Get() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.ID != tt.wantID {
				t.Errorf("Get() got ID = %v, want %v", got.ID, tt.wantID)
			}
		})
	}
}

func TestMe_ListTracks(t *testing.T) {
	tests := []struct {
		name    string
		opts    v1.ListOptions
		handler func(w http.ResponseWriter, r *http.Request)
		wantLen int
		wantErr bool
	}{
		{
			name: "List Tracks Success",
			opts: v1.ListOptions{Limit: 5},
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/me/tracks" {
					t.Errorf("Expected path /me/tracks, got %s", r.URL.Path)
				}
				if r.URL.Query().Get("limit") != "5" {
					t.Errorf("Expected limit=5, got %s", r.URL.Query().Get("limit"))
				}
				if r.URL.Query().Get("linked_partitioning") != "true" {
					t.Errorf("Expected linked_partitioning=true, got %s", r.URL.Query().Get("linked_partitioning"))
				}
				w.WriteHeader(http.StatusOK)
				if _, err := w.Write([]byte(`{"collection": [{"id": 1}, {"id": 2}]}`)); err != nil {
					t.Errorf("failed to write response: %v", err)
				}
			},
			wantLen: 2,
		},
		{
			name: "List Tracks no spurious params when opts empty",
			opts: v1.ListOptions{},
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("q") != "" {
					t.Errorf("expected no q param, got %q", r.URL.Query().Get("q"))
				}
				if r.URL.Query().Get("limit") != "" {
					t.Errorf("expected no limit param, got %q", r.URL.Query().Get("limit"))
				}
				// linked_partitioning is always sent by ListTracks
				if r.URL.Query().Get("linked_partitioning") != "true" {
					t.Errorf("expected linked_partitioning=true, got %q", r.URL.Query().Get("linked_partitioning"))
				}
				w.WriteHeader(http.StatusOK)
				if _, err := w.Write([]byte(`{"collection": []}`)); err != nil {
					t.Error(err)
				}
			},
			wantLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(tt.handler))
			defer server.Close()

			baseURL, _ := url.Parse(server.URL)
			restClient, _ := rest.NewRESTClient(baseURL, "", "", http.DefaultClient)

			scClient := New(restClient)
			meClient := scClient.Me()

			got, err := meClient.ListTracks(context.Background(), tt.opts)
			if (err != nil) != tt.wantErr {
				t.Errorf("ListTracks() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(got.Collection) != tt.wantLen {
				t.Errorf("ListTracks() got len = %v, want %v", len(got.Collection), tt.wantLen)
			}
		})
	}
}

func TestMe_ListPlaylists(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me/playlists" {
			t.Errorf("expected /me/playlists, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("linked_partitioning") != "true" {
			t.Errorf("expected linked_partitioning=true, got %s", r.URL.Query().Get("linked_partitioning"))
		}
		if r.URL.Query().Get("q") != "" {
			t.Errorf("expected no q param, got %q", r.URL.Query().Get("q"))
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"collection": [{"id": 1, "title": "My Mix"}]}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	got, err := client.Me().ListPlaylists(context.Background(), v1.ListOptions{})
	if err != nil {
		t.Fatalf("ListPlaylists() error = %v", err)
	}
	if len(got.Collection) != 1 {
		t.Errorf("ListPlaylists() len = %d, want 1", len(got.Collection))
	}
}

func TestMe_ListLikedTracks(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me/likes/tracks" {
			t.Errorf("expected /me/likes/tracks, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("linked_partitioning") != "true" {
			t.Errorf("expected linked_partitioning=true, got %s", r.URL.Query().Get("linked_partitioning"))
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"collection": [{"id": 10}, {"id": 20}]}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	got, err := client.Me().ListLikedTracks(context.Background(), v1.ListOptions{})
	if err != nil {
		t.Fatalf("ListLikedTracks() error = %v", err)
	}
	if len(got.Collection) != 2 {
		t.Errorf("ListLikedTracks() len = %d, want 2", len(got.Collection))
	}
}

func TestMe_ListFollowings(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me/followings" {
			t.Errorf("expected /me/followings, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("linked_partitioning") != "true" {
			t.Errorf("expected linked_partitioning=true, got %s", r.URL.Query().Get("linked_partitioning"))
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"collection": [{"id": 100, "username": "artist1"}]}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	got, err := client.Me().ListFollowings(context.Background(), v1.ListOptions{})
	if err != nil {
		t.Fatalf("ListFollowings() error = %v", err)
	}
	if len(got.Collection) != 1 {
		t.Errorf("ListFollowings() len = %d, want 1", len(got.Collection))
	}
}

func TestMe_ListFollowers(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/me/followers" {
			t.Errorf("expected /me/followers, got %s", r.URL.Path)
		}
		if r.URL.Query().Get("linked_partitioning") != "true" {
			t.Errorf("expected linked_partitioning=true, got %s", r.URL.Query().Get("linked_partitioning"))
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"collection": [{"id": 200, "username": "fan1"}, {"id": 201, "username": "fan2"}]}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	got, err := client.Me().ListFollowers(context.Background(), v1.ListOptions{})
	if err != nil {
		t.Fatalf("ListFollowers() error = %v", err)
	}
	if len(got.Collection) != 2 {
		t.Errorf("ListFollowers() len = %d, want 2", len(got.Collection))
	}
}
