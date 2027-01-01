package auth

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Every credential below is a made-up fixture, shaped like the real thing
// (SoundCloud's `2-<app>-<user>-<random>` tokens) but never valid.
const (
	fakeAccessToken  = "2-294384-11223344-aBcDeFgHiJkLmN"
	fakeRefreshToken = "2-294384-11223344-zYxWvUtSrQpOnM"
	fakeClientSecret = "4f8a1c9b2e7d6a5f3c0b9e8d7a6f5c4b"
)

// The regression this file exists for: fullTokenRequest used to return
// fmt.Errorf("failed to get token: status %d, body: %s", ...). The token
// endpoint's body is credentials — tokens on a success-shaped response, and an
// echo of the rejected request parameters (refresh_token, client_secret) on
// failure — so that error string carried them into logs, traces and a stored
// job row.
func TestNewTokenError_NeverCarriesTheBody(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		// want is the exact Error() text.
		want string
		// secrets must not appear anywhere in Error().
		secrets []string
	}{
		{
			name:    "oauth error with a description",
			status:  401,
			body:    `{"error":"invalid_grant","error_description":"refresh token is expired"}`,
			want:    "oauth token request failed: status 401: invalid_grant: refresh token is expired",
			secrets: nil,
		},
		{
			name:   "failure that echoes the rejected request parameters",
			status: 401,
			body: `{"error":"invalid_client","error_description":"client authentication failed",` +
				`"request":{"grant_type":"refresh_token","refresh_token":"` + fakeRefreshToken +
				`","client_secret":"` + fakeClientSecret + `"}}`,
			want:    "oauth token request failed: status 401: invalid_client: client authentication failed",
			secrets: []string{fakeRefreshToken, fakeClientSecret},
		},
		{
			// A success-shaped body arriving with a non-2xx status: the worst
			// case, and the one the old format printed verbatim.
			name:   "a token body on an error status",
			status: 503,
			body: `{"access_token":"` + fakeAccessToken + `","refresh_token":"` + fakeRefreshToken +
				`","expires_in":3599,"scope":"non-expiring"}`,
			want:    "oauth token request failed: status 503 (response body omitted: it may contain credentials)",
			secrets: []string{fakeAccessToken, fakeRefreshToken},
		},
		{
			name:    "soundcloud errors array",
			status:  403,
			body:    `{"errors":[{"error_message":"Client id is not valid"}]}`,
			want:    "oauth token request failed: status 403: Client id is not valid",
			secrets: nil,
		},
		{
			name:    "error code only",
			status:  400,
			body:    `{"error":"unsupported_grant_type"}`,
			want:    "oauth token request failed: status 400: unsupported_grant_type",
			secrets: nil,
		},
		{
			// An HTML error page from a proxy, or a request dump. Unparseable,
			// so nothing but the status survives — explicitly, rather than by
			// accident.
			name:   "an unparseable body, possibly a request dump",
			status: 403,
			body: "<html><body>403 Forbidden<!-- Authorization: Basic " +
				"Y2xpZW50aWQ6Y2xpZW50c2VjcmV0 --></body></html>",
			want:    "oauth token request failed: status 403 (response body omitted: it may contain credentials)",
			secrets: []string{"Y2xpZW50aWQ6Y2xpZW50c2VjcmV0", "Authorization"},
		},
		{
			name:    "an empty body",
			status:  500,
			body:    "",
			want:    "oauth token request failed: status 500 (response body omitted: it may contain credentials)",
			secrets: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := newTokenError(tc.status, []byte(tc.body))
			got := err.Error()

			if got != tc.want {
				t.Fatalf("Error() =\n  %q\nwant\n  %q", got, tc.want)
			}
			for _, s := range tc.secrets {
				if strings.Contains(got, s) {
					t.Errorf("error string leaked %q:\n  %s", s, got)
				}
			}
			// Belt and braces: no substring of the body longer than a few
			// characters should be reachable except through the parsed fields.
			if tc.body != "" && strings.Contains(got, tc.body) {
				t.Errorf("error string contains the raw body verbatim:\n  %s", got)
			}
		})
	}
}

// A hostile or broken endpoint must not be able to put an unbounded string
// into our logs via error_description.
func TestNewTokenError_ClampsLongFields(t *testing.T) {
	long := strings.Repeat("x", maxTokenErrorFieldLen*4)
	body, err := json.Marshal(map[string]string{"error": "invalid_grant", "error_description": long})
	if err != nil {
		t.Fatal(err)
	}

	got := newTokenError(400, body).Error()

	if len(got) > maxTokenErrorFieldLen+200 {
		t.Fatalf("error string is %d bytes, want it clamped near %d", len(got), maxTokenErrorFieldLen)
	}
	if !strings.Contains(got, "…") {
		t.Errorf("expected a truncation marker in %q", got)
	}
	if !strings.Contains(got, "invalid_grant") {
		t.Errorf("the OAuth error code must survive clamping: %q", got)
	}
}

// TokenError keeps the status code addressable, so callers can branch on it
// instead of matching on message text.
func TestTokenError_FieldsAreAddressable(t *testing.T) {
	err := newTokenError(401, []byte(`{"error":"invalid_grant","error_description":"expired"}`))

	if err.StatusCode != 401 {
		t.Errorf("StatusCode = %d, want 401", err.StatusCode)
	}
	if err.Code != "invalid_grant" {
		t.Errorf("Code = %q, want invalid_grant", err.Code)
	}
	if err.Description != "expired" {
		t.Errorf("Description = %q, want expired", err.Description)
	}
}

// The end-to-end shape of the fix: a real HTTP round trip against a token
// endpoint that answers with the request echo SoundCloud actually sends, and
// an assertion that neither the refresh token we sent nor the client secret
// comes back out in the error.
func TestFullTokenRequest_ErrorOmitsCredentials(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Echo the posted form back, the way a chatty error response does.
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		resp, _ := json.Marshal(map[string]any{
			"error":             "invalid_client",
			"error_description": "client authentication failed",
			"request": map[string]string{
				"body":          string(body),
				"authorization": r.Header.Get("Authorization"),
			},
		})
		_, _ = w.Write(resp)
	}))
	defer srv.Close()

	prev := tokenEndpoint
	tokenEndpoint = srv.URL
	defer func() { tokenEndpoint = prev }()

	resp, err := RefreshToken(fakeRefreshToken, "fake-client-id", fakeClientSecret)

	if resp != nil {
		t.Fatalf("expected no token response, got %+v", resp)
	}
	if err == nil {
		t.Fatal("expected an error")
	}

	msg := err.Error()
	for _, secret := range []string{fakeRefreshToken, fakeClientSecret} {
		if strings.Contains(msg, secret) {
			t.Errorf("error leaked a credential (%q):\n  %s", secret, msg)
		}
	}
	// Base64 of "fake-client-id:<secret>" — the Basic header the client sends.
	basic := base64.StdEncoding.EncodeToString([]byte("fake-client-id:" + fakeClientSecret))
	if strings.Contains(msg, basic) {
		t.Errorf("error leaked the Basic auth header:\n  %s", msg)
	}
	// The diagnosis still survives.
	if want := "oauth token request failed: status 401: invalid_client: client authentication failed"; msg != want {
		t.Errorf("Error() = %q, want %q", msg, want)
	}

	var te *TokenError
	if !errors.As(err, &te) {
		t.Fatalf("error is %T, want *TokenError so callers can branch on the status", err)
	}
	if te.StatusCode != http.StatusUnauthorized {
		t.Errorf("StatusCode = %d, want 401", te.StatusCode)
	}
}

// A 2xx that is not exactly 200 is a success. It used to fall into the error
// branch, which meant a token-carrying body got interpolated into the message.
func TestFullTokenRequest_AcceptsAny2xx(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"access_token":"` + fakeAccessToken +
			`","refresh_token":"` + fakeRefreshToken + `","expires_in":3599}`))
	}))
	defer srv.Close()

	prev := tokenEndpoint
	tokenEndpoint = srv.URL
	defer func() { tokenEndpoint = prev }()

	resp, err := RefreshToken(fakeRefreshToken, "fake-client-id", fakeClientSecret)
	if err != nil {
		t.Fatalf("201 with a token body must be a success, got %v", err)
	}
	if resp.AccessToken != fakeAccessToken || resp.RefreshToken != fakeRefreshToken {
		t.Errorf("token response not decoded: %+v", resp)
	}
}
