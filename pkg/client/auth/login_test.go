package auth

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"testing"
	"time"
)

func freeRedirectURI(t *testing.T, path string) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	return fmt.Sprintf("http://%s%s", addr, path)
}

// hitCallback retries until the login server is listening, then delivers code.
// It runs on its own goroutine, so it reports with Errorf, never Fatalf.
func hitCallback(t *testing.T, redirectURI, code string) {
	t.Helper()
	target := redirectURI + "?code=" + url.QueryEscape(code)
	deadline := time.Now().Add(5 * time.Second)
	for {
		resp, err := http.Get(target)
		if err == nil {
			_ = resp.Body.Close()
			return
		}
		if time.Now().After(deadline) {
			t.Errorf("callback server never came up: %v", err)
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestAwaitAuthorizationCode_UsesTheGivenRedirectAndSurvivesASecondLogin(t *testing.T) {
	// Two logins in one process: the old flow registered on
	// http.DefaultServeMux and panicked on the second.
	for i, path := range []string{"/callback", "/callback"} {
		redirectURI := freeRedirectURI(t, path)
		want := fmt.Sprintf("code-%d", i)
		go hitCallback(t, redirectURI, want)

		got, err := awaitAuthorizationCode("client", redirectURI)
		if err != nil {
			t.Fatalf("login %d: %v", i, err)
		}
		if got != want {
			t.Fatalf("login %d: got code %q, want %q", i, got, want)
		}
	}
}

func TestAwaitAuthorizationCode_RejectsANonHTTPRedirect(t *testing.T) {
	for _, uri := range []string{"https://localhost:8080/callback", "not a url", "/callback"} {
		if _, err := awaitAuthorizationCode("client", uri); err == nil {
			t.Errorf("%q: want an error, got none", uri)
		}
	}
}

func TestAuthorizeURL_EscapesTheRedirect(t *testing.T) {
	got := AuthorizeURL("my client", "http://localhost:9000/cb?x=1&y=2")
	u, err := url.Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("redirect_uri") != "http://localhost:9000/cb?x=1&y=2" {
		t.Errorf("redirect_uri did not round-trip: %q", q.Get("redirect_uri"))
	}
	if q.Get("client_id") != "my client" || q.Get("response_type") != "code" {
		t.Errorf("unexpected query: %v", q)
	}
	if q.Get("y") != "" {
		t.Errorf("redirect URI leaked into the outer query: %v", q)
	}
}
