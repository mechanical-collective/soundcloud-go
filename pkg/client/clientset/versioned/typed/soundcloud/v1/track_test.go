package v1

import (
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	v1 "github.com/mechanical-collective/soundcloud-go/pkg/apis/soundcloud/v1"
	"github.com/mechanical-collective/soundcloud-go/pkg/client/rest"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) (*SoundcloudV1Client, func()) {
	t.Helper()
	server := httptest.NewServer(handler)
	baseURL, _ := url.Parse(server.URL)
	restClient, _ := rest.NewRESTClient(baseURL, "", "", http.DefaultClient)
	return New(restClient), server.Close
}

func TestTracks_Get(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/tracks/42" {
			t.Errorf("expected path /tracks/42, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 42, "title": "My Track"}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	got, err := client.Tracks().Get(context.Background(), "42")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != 42 {
		t.Errorf("Get() ID = %d, want 42", got.ID)
	}
	if got.Title != "My Track" {
		t.Errorf("Get() Title = %q, want %q", got.Title, "My Track")
	}
}

func TestTracks_Get_NotFound(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		if _, err := w.Write([]byte(`{"error": "not found"}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	_, err := client.Tracks().Get(context.Background(), "99999")
	if err == nil {
		t.Fatal("Get() expected error for 404, got nil")
	}
}

func TestTracks_List(t *testing.T) {
	tests := []struct {
		name                     string
		opts                     v1.ListOptions
		handler                  func(w http.ResponseWriter, r *http.Request)
		wantLen                  int
		wantErr                  bool
		wantLinkedPartitioning   bool
		wantNoLinkedPartitioning bool
	}{
		{
			name: "List with limit",
			opts: v1.ListOptions{Limit: 10},
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("limit") != "10" {
					t.Errorf("expected limit=10, got %s", r.URL.Query().Get("limit"))
				}
				if r.URL.Query().Get("linked_partitioning") != "true" {
					t.Errorf("expected linked_partitioning=true, got %s", r.URL.Query().Get("linked_partitioning"))
				}
				// Verify limit is not duplicated
				if len(r.URL.Query()["limit"]) > 1 {
					t.Errorf("limit param sent %d times, want 1", len(r.URL.Query()["limit"]))
				}
				w.WriteHeader(http.StatusOK)
				if _, err := w.Write([]byte(`{"collection": [{"id": 1}, {"id": 2}]}`)); err != nil {
					t.Error(err)
				}
			},
			wantLen: 2,
		},
		{
			name: "List with LinkedPartitioning flag only",
			opts: v1.ListOptions{LinkedPartitioning: true},
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("linked_partitioning") != "true" {
					t.Errorf("expected linked_partitioning=true, got %s", r.URL.Query().Get("linked_partitioning"))
				}
				if r.URL.Query().Get("limit") != "" {
					t.Errorf("expected no limit param, got %s", r.URL.Query().Get("limit"))
				}
				w.WriteHeader(http.StatusOK)
				if _, err := w.Write([]byte(`{"collection": [{"id": 1}]}`)); err != nil {
					t.Error(err)
				}
			},
			wantLen: 1,
		},
		{
			name: "List with Q filter",
			opts: v1.ListOptions{Q: "techno", Limit: 5},
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("q") != "techno" {
					t.Errorf("expected q=techno, got %s", r.URL.Query().Get("q"))
				}
				w.WriteHeader(http.StatusOK)
				if _, err := w.Write([]byte(`{"collection": [{"id": 10}]}`)); err != nil {
					t.Error(err)
				}
			},
			wantLen: 1,
		},
		{
			name: "List empty opts — no linked_partitioning",
			opts: v1.ListOptions{},
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("linked_partitioning") != "" {
					t.Errorf("expected no linked_partitioning, got %s", r.URL.Query().Get("linked_partitioning"))
				}
				if r.URL.Query().Get("q") != "" {
					t.Errorf("expected no q param, got %s", r.URL.Query().Get("q"))
				}
				if r.URL.Query().Get("limit") != "" {
					t.Errorf("expected no limit param, got %s", r.URL.Query().Get("limit"))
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

			got, err := scClient.Tracks().List(context.Background(), tt.opts)
			if (err != nil) != tt.wantErr {
				t.Errorf("List() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(got.Collection) != tt.wantLen {
				t.Errorf("List() len = %d, want %d", len(got.Collection), tt.wantLen)
			}
		})
	}
}

func TestTracks_Search(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "ambient" {
			t.Errorf("expected q=ambient, got %s", r.URL.Query().Get("q"))
		}
		if r.URL.Query().Get("limit") != "3" {
			t.Errorf("expected limit=3, got %s", r.URL.Query().Get("limit"))
		}
		if r.URL.Query().Get("linked_partitioning") != "true" {
			t.Errorf("expected linked_partitioning=true, got %s", r.URL.Query().Get("linked_partitioning"))
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"collection": [{"id": 1}, {"id": 2}, {"id": 3}]}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	got, err := client.Tracks().Search(context.Background(), "ambient", 3)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(got.Collection) != 3 {
		t.Errorf("Search() len = %d, want 3", len(got.Collection))
	}
}

func readMultipartFiles(t *testing.T, r *http.Request) (fields map[string]string, files map[string]struct{ content, filename string }) {
	t.Helper()
	mr := multipart.NewReader(r.Body, extractBoundary(r.Header.Get("Content-Type")))
	fields = map[string]string{}
	files = map[string]struct{ content, filename string }{}
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("reading multipart: %v", err)
		}
		data, _ := io.ReadAll(p)
		if fn := p.FileName(); fn != "" {
			files[p.FormName()] = struct{ content, filename string }{string(data), fn}
		} else {
			fields[p.FormName()] = string(data)
		}
	}
	return
}

func TestTracks_Create(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/tracks" {
			t.Errorf("expected path /tracks, got %s", r.URL.Path)
		}

		fields, files := readMultipartFiles(t, r)

		if fields["track[title]"] != "Test Track" {
			t.Errorf("expected track[title]=Test Track, got %q", fields["track[title]"])
		}
		if fields["track[sharing]"] != "public" {
			t.Errorf("expected track[sharing]=public, got %q", fields["track[sharing]"])
		}
		if fields["track[genre]"] != "Electronic" {
			t.Errorf("expected track[genre]=Electronic, got %q", fields["track[genre]"])
		}
		audio := files["track[asset_data]"]
		if audio.content != "fake audio data" {
			t.Errorf("expected audio content %q, got %q", "fake audio data", audio.content)
		}
		if audio.filename != "track.mp3" {
			t.Errorf("expected audio filename track.mp3, got %q", audio.filename)
		}
		if _, hasCover := files["track[artwork_data]"]; hasCover {
			t.Errorf("expected no artwork_data when cover is nil")
		}

		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 999, "title": "Test Track", "permalink_url": "https://soundcloud.com/user/test-track"}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	track := &v1.Track{Title: "Test Track", Sharing: "public", Genre: "Electronic"}
	audio := &v1.FileUpdate{Filename: "track.mp3", Reader: strings.NewReader("fake audio data")}
	got, err := client.Tracks().Create(context.Background(), track, audio, nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got.ID != 999 {
		t.Errorf("Create() ID = %d, want 999", got.ID)
	}
	if got.PermalinkURL != "https://soundcloud.com/user/test-track" {
		t.Errorf("Create() PermalinkURL = %q, want https://soundcloud.com/user/test-track", got.PermalinkURL)
	}
}

func TestTracks_Create_WithCover(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, files := readMultipartFiles(t, r)

		audio := files["track[asset_data]"]
		if audio.content != "fake audio data" {
			t.Errorf("expected audio content %q, got %q", "fake audio data", audio.content)
		}
		cover := files["track[artwork_data]"]
		if cover.content != "fake image data" {
			t.Errorf("expected cover content %q, got %q", "fake image data", cover.content)
		}
		if cover.filename != "cover.jpg" {
			t.Errorf("expected cover filename cover.jpg, got %q", cover.filename)
		}

		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 1000, "title": "Covered Track"}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	track := &v1.Track{Title: "Covered Track", Sharing: "private"}
	audio := &v1.FileUpdate{Filename: "track.mp3", Reader: strings.NewReader("fake audio data")}
	cover := &v1.FileUpdate{Filename: "cover.jpg", Reader: strings.NewReader("fake image data")}
	got, err := client.Tracks().Create(context.Background(), track, audio, cover)
	if err != nil {
		t.Fatalf("Create() with cover error = %v", err)
	}
	if got.ID != 1000 {
		t.Errorf("Create() ID = %d, want 1000", got.ID)
	}
}

func TestTracks_Update(t *testing.T) {
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		if r.URL.Path != "/tracks/42" {
			t.Errorf("expected path /tracks/42, got %s", r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if r.FormValue("track[title]") != "Updated Title" {
			t.Errorf("expected track[title]=Updated Title, got %q", r.FormValue("track[title]"))
		}
		if r.FormValue("track[sharing]") != "private" {
			t.Errorf("expected track[sharing]=private, got %q", r.FormValue("track[sharing]"))
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 42, "title": "Updated Title"}`)); err != nil {
			t.Error(err)
		}
	})
	defer close()

	track := &v1.Track{
		Title:   "Updated Title",
		Sharing: "private",
	}
	got, err := client.Tracks().Update(context.Background(), "42", track)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if got.ID != 42 {
		t.Errorf("Update() ID = %d, want 42", got.ID)
	}
	if got.Title != "Updated Title" {
		t.Errorf("Update() Title = %q, want Updated Title", got.Title)
	}
}

// TestTracks_Update_SparseTrackOmitsEmptyFields locks in the contract that a
// sparse Track (only the field the caller cares about is set) does NOT emit
// the unset string fields as empty form values. Before this guarantee,
// Update unconditionally sent track[title]/[description]/[sharing]/[genre]/
// [tag_list]/[downloadable] on every call. That made label-only updates
// impossible (SoundCloud 400s on sharing="") and would have silently
// clobbered server-side values with "" on any field SoundCloud accepted
// blanks for.
func TestTracks_Update_SparseTrackOmitsEmptyFields(t *testing.T) {
	var got url.Values
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		got = r.PostForm
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})
	defer close()

	_, err := client.Tracks().Update(context.Background(), "42", &v1.Track{LabelName: "ACME Records"})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if v := got.Get("track[label_name]"); v != "ACME Records" {
		t.Errorf("expected track[label_name]=ACME Records, got %q", v)
	}
	for _, key := range []string{
		"track[title]", "track[description]", "track[sharing]",
		"track[genre]", "track[tag_list]", "track[downloadable]",
	} {
		if _, ok := got[key]; ok {
			t.Errorf("sparse Track must omit %q; sending it overwrites the server-side value (got %q)",
				key, got.Get(key))
		}
	}
}

// TestTracks_Update_DownloadableFlip locks in the *bool contract for
// track[downloadable]: a non-nil value is emitted as "true"/"false" (the
// track-import flow flips this on to fetch the master, then off again), while
// nil leaves it untouched. The nil-omit case is covered by the sparse test
// above; here we assert both explicit values reach the wire.
func TestTracks_Update_DownloadableFlip(t *testing.T) {
	tru, fls := true, false
	cases := []struct {
		name string
		val  *bool
		want string
	}{
		{"on", &tru, "true"},
		{"off", &fls, "false"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got url.Values
			client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Fatalf("ParseForm: %v", err)
				}
				got = r.PostForm
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{}`))
			})
			defer close()

			_, err := client.Tracks().Update(context.Background(), "42", &v1.Track{Downloadable: tc.val})
			if err != nil {
				t.Fatalf("Update() error = %v", err)
			}
			if v, ok := got["track[downloadable]"]; !ok {
				t.Fatalf("expected track[downloadable] to be emitted")
			} else if got.Get("track[downloadable]") != tc.want {
				t.Errorf("track[downloadable] = %q, want %q", v, tc.want)
			}
		})
	}
}

// TestTracks_Create_DownloadableOmittedWhenNil confirms a Create with a nil
// Downloadable no longer sends track[downloadable] at all (it used to force
// "false" on every call). Set-to-true is asserted via the form value.
func TestTracks_Create_Downloadable(t *testing.T) {
	tru := true
	cases := []struct {
		name    string
		val     *bool
		wantSet bool
		want    string
	}{
		{"nil omits", nil, false, ""},
		{"true emitted", &tru, true, "true"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var fields map[string]string
			client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				fields, _ = readMultipartFiles(t, r)
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"id": 1}`))
			})
			defer close()

			track := &v1.Track{Title: "T", Sharing: "public", Downloadable: tc.val}
			audio := &v1.FileUpdate{Filename: "track.mp3", Reader: strings.NewReader("x")}
			if _, err := client.Tracks().Create(context.Background(), track, audio, nil); err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			v, ok := fields["track[downloadable]"]
			if ok != tc.wantSet {
				t.Fatalf("track[downloadable] present = %v, want %v (value %q)", ok, tc.wantSet, v)
			}
			if tc.wantSet && v != tc.want {
				t.Errorf("track[downloadable] = %q, want %q", v, tc.want)
			}
		})
	}
}

// TestTracks_Update_MetadataArtistEmittedWhenSet confirms metadata_artist
// reaches the wire. The field is documented only in the Track *response*
// schema (not TrackMetadataRequest), so this test serves as both a coverage
// guard and the canonical reference for that contract.
func TestTracks_Update_MetadataArtistEmittedWhenSet(t *testing.T) {
	var got url.Values
	client, close := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		got = r.PostForm
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	})
	defer close()

	_, err := client.Tracks().Update(context.Background(), "42", &v1.Track{MetadataArtist: "DJ-A, DJ-B"})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if v := got.Get("track[metadata_artist]"); v != "DJ-A, DJ-B" {
		t.Errorf("expected track[metadata_artist]=DJ-A, DJ-B, got %q", v)
	}

	// Empty MetadataArtist must NOT emit the key — otherwise a sparse update
	// would silently clear whatever metadata_artist SoundCloud has on the row.
	_, err = client.Tracks().Update(context.Background(), "42", &v1.Track{LabelName: "X"})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if _, ok := got["track[metadata_artist]"]; ok {
		t.Errorf("sparse Track without MetadataArtist must omit the key (got %q)", got.Get("track[metadata_artist]"))
	}
}

// extractBoundary pulls the boundary value out of a Content-Type header.
func extractBoundary(contentType string) string {
	for _, part := range strings.Split(contentType, ";") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "boundary=") {
			return strings.TrimPrefix(part, "boundary=")
		}
	}
	return ""
}
