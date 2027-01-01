package rest

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestRESTClient_Do(t *testing.T) {
	tests := []struct {
		name       string
		verb       string
		path       string
		params     map[string]string
		token      string
		handler    func(w http.ResponseWriter, r *http.Request)
		wantStatus int
		wantErr    bool
	}{
		{
			name:  "GET Success",
			verb:  "GET",
			path:  "/tracks",
			token: "test-token",
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" {
					t.Errorf("Expected method GET, got %s", r.Method)
				}
				if r.URL.Path != "/tracks" {
					t.Errorf("Expected path /tracks, got %s", r.URL.Path)
				}
				if r.Header.Get("Authorization") != "OAuth test-token" {
					t.Errorf("Expected Authorization header OAuth test-token, got %s", r.Header.Get("Authorization"))
				}
				w.WriteHeader(http.StatusOK)
				if _, err := w.Write([]byte(`{"id": 1}`)); err != nil {
					t.Errorf("failed to write response: %v", err)
				}
			},
			wantStatus: http.StatusOK,
		},
		{
			name:   "GET with Params",
			verb:   "GET",
			path:   "/tracks",
			params: map[string]string{"q": "test"},
			handler: func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("q") != "test" {
					t.Errorf("Expected query param q=test, got %s", r.URL.Query().Get("q"))
				}
				w.WriteHeader(http.StatusOK)
				if _, err := w.Write([]byte(`{}`)); err != nil {
					t.Errorf("failed to write response: %v", err)
				}
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "404 Error",
			verb: "GET",
			path: "/unknown",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				if _, err := w.Write([]byte(`Not Found`)); err != nil {
					t.Errorf("failed to write response: %v", err)
				}
			},
			wantStatus: http.StatusNotFound,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(tt.handler))
			defer server.Close()

			baseURL, _ := url.Parse(server.URL)
			client, err := NewRESTClient(baseURL, tt.token, "", http.DefaultClient)
			if err != nil {
				t.Fatalf("NewRESTClient() error = %v", err)
			}

			req := client.Verb(tt.verb).Resource(tt.path[1:]) // remove leading slash for Resource()
			for k, v := range tt.params {
				req.Param(k, v)
			}

			result := req.Do(context.Background())
			if (result.Error() != nil) != tt.wantErr {
				t.Errorf("Do() error = %v, wantErr %v", result.Error(), tt.wantErr)
			}
			if !tt.wantErr && result.statusCode != tt.wantStatus {
				t.Errorf("Do() status = %v, want %v", result.statusCode, tt.wantStatus)
			}
		})
	}
}

func TestRESTClient_Post_FormParams(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if r.FormValue("track[title]") != "My Song" {
			t.Errorf("expected track[title]=My Song, got %q", r.FormValue("track[title]"))
		}
		if r.FormValue("track[sharing]") != "public" {
			t.Errorf("expected track[sharing]=public, got %q", r.FormValue("track[sharing]"))
		}
		if r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			t.Errorf("expected urlencoded content-type, got %q", r.Header.Get("Content-Type"))
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 1}`)); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()

	baseURL, _ := url.Parse(server.URL)
	client, _ := NewRESTClient(baseURL, "token", "", http.DefaultClient)

	var result struct {
		ID int `json:"id"`
	}
	err := client.Post().
		Resource("tracks").
		FormParam("track[title]", "My Song").
		FormParam("track[sharing]", "public").
		Do(context.Background()).
		Into(&result)

	if err != nil {
		t.Fatalf("Post() error = %v", err)
	}
	if result.ID != 1 {
		t.Errorf("Post() ID = %d, want 1", result.ID)
	}
}

func TestRESTClient_Put_FormParams(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		if r.URL.Path != "/tracks/42" {
			t.Errorf("expected /tracks/42, got %s", r.URL.Path)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		if r.FormValue("track[title]") != "Updated" {
			t.Errorf("expected track[title]=Updated, got %q", r.FormValue("track[title]"))
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 42, "title": "Updated"}`)); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()

	baseURL, _ := url.Parse(server.URL)
	client, _ := NewRESTClient(baseURL, "token", "", http.DefaultClient)

	var result struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
	}
	err := client.Put().
		Resource("tracks").
		Name("42").
		FormParam("track[title]", "Updated").
		Do(context.Background()).
		Into(&result)

	if err != nil {
		t.Fatalf("Put() error = %v", err)
	}
	if result.Title != "Updated" {
		t.Errorf("Put() Title = %q, want Updated", result.Title)
	}
}

func TestRESTClient_Post_Multipart(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			t.Errorf("expected multipart/form-data, got %q", r.Header.Get("Content-Type"))
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatalf("ParseMultipartForm: %v", err)
		}
		if r.FormValue("track[title]") != "Upload Test" {
			t.Errorf("expected track[title]=Upload Test, got %q", r.FormValue("track[title]"))
		}
		f, header, err := r.FormFile("track[asset_data]")
		if err != nil {
			t.Fatalf("FormFile: %v", err)
		}
		defer f.Close()
		data, _ := io.ReadAll(f)
		if string(data) != "audio bytes" {
			t.Errorf("expected file content %q, got %q", "audio bytes", string(data))
		}
		if header.Filename != "song.mp3" {
			t.Errorf("expected filename song.mp3, got %q", header.Filename)
		}
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"id": 55}`)); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()

	baseURL, _ := url.Parse(server.URL)
	client, _ := NewRESTClient(baseURL, "token", "", http.DefaultClient)

	var result struct {
		ID int `json:"id"`
	}
	err := client.Post().
		Resource("tracks").
		FileParam("track[asset_data]", "song.mp3", strings.NewReader("audio bytes")).
		FormParam("track[title]", "Upload Test").
		Do(context.Background()).
		Into(&result)

	if err != nil {
		t.Fatalf("Post multipart error = %v", err)
	}
	if result.ID != 55 {
		t.Errorf("Post multipart ID = %d, want 55", result.ID)
	}
}
