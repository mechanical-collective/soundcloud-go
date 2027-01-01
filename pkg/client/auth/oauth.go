package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ClientCredentialsToken retrieves an access token using the Client Credentials Flow.
func ClientCredentialsToken(clientID, clientSecret string) (string, error) {
	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	return tokenRequest(data, clientID, clientSecret)
}

// PasswordCredentialsToken retrieves an access token using the Password Flow.
func PasswordCredentialsToken(username, password, clientID, clientSecret string) (string, error) {
	data := url.Values{}
	data.Set("grant_type", "password")
	data.Set("username", username)
	data.Set("password", password)
	return tokenRequest(data, clientID, clientSecret)
}

// PasswordCredentialsFull retrieves the full token response using the Password Flow.
func PasswordCredentialsFull(username, password, clientID, clientSecret string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "password")
	data.Set("username", username)
	data.Set("password", password)
	return fullTokenRequest(data, clientID, clientSecret)
}

// DefaultRedirectURI is the callback Login and LoginFull listen on. It must be
// registered as the redirect URI of your SoundCloud app; use LoginWithRedirect
// or LoginFullWithRedirect for any other value.
const DefaultRedirectURI = "http://localhost:8080/callback"

// loginTimeout bounds how long the interactive flow waits for the browser.
const loginTimeout = 2 * time.Minute

// Login performs the Authorization Code Flow to get a user token, listening on
// DefaultRedirectURI for the callback.
func Login(clientID, clientSecret string) (string, error) {
	return LoginWithRedirect(clientID, clientSecret, DefaultRedirectURI)
}

// LoginWithRedirect performs the Authorization Code Flow to get a user token.
// It starts a local server on the host and path of redirectURI, which must be
// an http URL on this machine registered with your SoundCloud app.
func LoginWithRedirect(clientID, clientSecret, redirectURI string) (string, error) {
	code, err := awaitAuthorizationCode(clientID, redirectURI)
	if err != nil {
		return "", err
	}
	return ExchangeCode(clientID, clientSecret, redirectURI, code)
}

// LoginFull performs the Authorization Code Flow and returns the full token
// response, listening on DefaultRedirectURI for the callback.
func LoginFull(clientID, clientSecret string) (*TokenResponse, error) {
	return LoginFullWithRedirect(clientID, clientSecret, DefaultRedirectURI)
}

// LoginFullWithRedirect is LoginWithRedirect returning the full token response.
func LoginFullWithRedirect(clientID, clientSecret, redirectURI string) (*TokenResponse, error) {
	code, err := awaitAuthorizationCode(clientID, redirectURI)
	if err != nil {
		return nil, err
	}
	return ExchangeCodeFull(clientID, clientSecret, redirectURI, code)
}

// AuthorizeURL returns the SoundCloud page a user opens to grant access.
func AuthorizeURL(clientID, redirectURI string) string {
	q := url.Values{}
	q.Set("client_id", clientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	return "https://secure.soundcloud.com/connect?" + q.Encode()
}

// awaitAuthorizationCode prints the authorize URL and serves redirectURI until
// the browser comes back with a code, an error, or loginTimeout passes.
//
// It uses its own ServeMux rather than http.DefaultServeMux: registering the
// same pattern on the global mux twice panics, which made a second login in
// one process crash it, and it would leak the route into any server the
// caller runs.
func awaitAuthorizationCode(clientID, redirectURI string) (string, error) {
	u, err := url.Parse(redirectURI)
	if err != nil {
		return "", fmt.Errorf("parse redirect URI: %w", err)
	}
	if u.Scheme != "http" || u.Host == "" {
		return "", fmt.Errorf("redirect URI must be an http URL with a host, got %q", redirectURI)
	}
	path := u.Path
	if path == "" {
		path = "/"
	}
	addr := u.Host
	if u.Port() == "" {
		addr += ":80"
	}

	// Buffered so a handler never blocks once the first result is taken; any
	// later callback is dropped rather than leaking its goroutine.
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)
	send := func(ch chan error, err error) {
		select {
		case ch <- err:
		default:
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			send(errCh, fmt.Errorf("no code in callback"))
			http.Error(w, "No code found", http.StatusBadRequest)
			return
		}
		select {
		case codeCh <- code:
		default:
		}
		if _, err := w.Write([]byte("Authentication successful! You can close this window.")); err != nil {
			fmt.Printf("failed to write response: %v\n", err)
		}
	})

	server := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			send(errCh, err)
		}
	}()
	defer func() {
		if err := server.Shutdown(context.Background()); err != nil {
			fmt.Printf("Error shutting down server: %v\n", err)
		}
	}()

	fmt.Println("Please open this URL to authenticate:")
	fmt.Println(AuthorizeURL(clientID, redirectURI))

	select {
	case code := <-codeCh:
		return code, nil
	case err := <-errCh:
		return "", err
	case <-time.After(loginTimeout):
		return "", fmt.Errorf("timeout waiting for login")
	}
}

func ExchangeCode(clientID, clientSecret, redirectURI, code string) (string, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)
	data.Set("redirect_uri", redirectURI)
	data.Set("code", code)

	return tokenRequest(data, clientID, clientSecret)
}

// ExchangeCodeFull exchanges an authorization code for the full token response.
func ExchangeCodeFull(clientID, clientSecret, redirectURI, code string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)
	data.Set("redirect_uri", redirectURI)
	data.Set("code", code)

	return fullTokenRequest(data, clientID, clientSecret)
}

// TokenResponse holds the full OAuth2 token response from SoundCloud.
type TokenResponse struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int // seconds; 0 means unknown
}

// maxTokenErrorFieldLen caps how much of a parsed OAuth error field is carried
// into the error string. The fields below are server-authored prose, so a cap
// is the only thing standing between a hostile or broken endpoint and an
// unbounded error message that gets logged, traced and persisted.
const maxTokenErrorFieldLen = 256

// maxTokenErrorBodyBytes caps how much of an error response is read for
// parsing. A valid OAuth error object is a few hundred bytes; anything past
// this is not going to parse into useful fields anyway.
const maxTokenErrorBodyBytes = 64 << 10

// TokenError is a non-2xx response from the OAuth token endpoint.
//
// It deliberately carries *parsed* fields and not the response body. The token
// endpoint's body is a bag of credentials: access_token and refresh_token on a
// success-shaped response, and on failure it frequently echoes back the request
// parameters it rejected — which for grant_type=refresh_token includes the
// refresh token itself and client_secret. Interpolating that body into an error
// string (which is what this client used to do) put those credentials into
// every place a caller's errors go: logs, traces exported to a third party,
// and anything persisted or shown to users.
//
// The diagnostic value of a token-endpoint failure is the status code plus the
// OAuth error / error_description fields (RFC 6749 §5.2), and SoundCloud's
// errors[].error_message where it sends one. Those are what this carries. The
// raw body is read only so the connection can be reused, and then dropped.
type TokenError struct {
	// StatusCode is the HTTP status of the token response.
	StatusCode int
	// Code is the OAuth2 `error` field (e.g. "invalid_grant").
	Code string
	// Description is the OAuth2 `error_description`, falling back to
	// SoundCloud's first errors[].error_message.
	Description string
}

func (e *TokenError) Error() string {
	switch {
	case e.Code != "" && e.Description != "":
		return fmt.Sprintf("oauth token request failed: status %d: %s: %s", e.StatusCode, e.Code, e.Description)
	case e.Code != "":
		return fmt.Sprintf("oauth token request failed: status %d: %s", e.StatusCode, e.Code)
	case e.Description != "":
		return fmt.Sprintf("oauth token request failed: status %d: %s", e.StatusCode, e.Description)
	default:
		// No parseable OAuth error fields. The status code is all there is —
		// and all there should be. Falling back to the raw body here is the
		// exact bug this type exists to prevent.
		return fmt.Sprintf("oauth token request failed: status %d (response body omitted: it may contain credentials)", e.StatusCode)
	}
}

// newTokenError parses an OAuth error response. body is consumed and never
// retained.
func newTokenError(statusCode int, body []byte) *TokenError {
	e := &TokenError{StatusCode: statusCode}

	var parsed struct {
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
		Errors           []struct {
			ErrorMessage string `json:"error_message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return e
	}

	e.Code = clampField(parsed.Error)
	e.Description = clampField(parsed.ErrorDescription)
	if e.Description == "" {
		for _, item := range parsed.Errors {
			if item.ErrorMessage != "" {
				e.Description = clampField(item.ErrorMessage)
				break
			}
		}
	}
	return e
}

func clampField(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > maxTokenErrorFieldLen {
		return s[:maxTokenErrorFieldLen] + "…"
	}
	return s
}

// RefreshToken exchanges a refresh_token for a new set of tokens.
func RefreshToken(refreshToken, clientID, clientSecret string) (*TokenResponse, error) {
	data := url.Values{}
	data.Set("grant_type", "refresh_token")
	data.Set("refresh_token", refreshToken)
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)
	return fullTokenRequest(data, clientID, clientSecret)
}

func tokenRequest(data url.Values, clientID, clientSecret string) (string, error) {
	resp, err := fullTokenRequest(data, clientID, clientSecret)
	if err != nil {
		return "", err
	}
	return resp.AccessToken, nil
}

// tokenEndpoint is the OAuth2 token endpoint. It is a var, not a const, only
// so tests can point it at an httptest server — nothing in production
// reassigns it.
var tokenEndpoint = "https://secure.soundcloud.com/oauth/token"

func fullTokenRequest(data url.Values, clientID, clientSecret string) (*TokenResponse, error) {
	req, err := http.NewRequest("POST", tokenEndpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json; charset=utf-8")

	authHeader := base64.StdEncoding.EncodeToString([]byte(clientID + ":" + clientSecret))
	req.Header.Set("Authorization", "Basic "+authHeader)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Any 2xx is a success, not just 200. A 201/202 carrying a token body used
	// to fall into the error branch below and get its credentials
	// interpolated into the error string.
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		// Read the body so the connection can be reused, hand it to the
		// parser, and let it go. It is never interpolated into a message.
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxTokenErrorBodyBytes))
		return nil, newTokenError(resp.StatusCode, body)
	}

	var result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &TokenResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresIn:    result.ExpiresIn,
	}, nil
}
