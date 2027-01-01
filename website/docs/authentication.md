---
sidebar_position: 3
title: Authentication
---

# Authentication

Every request carries two credentials:

- `Authorization: OAuth <access token>`
- `Client-ID: <client id>`

`clientset.NewForConfig(token, clientID)` sets both. Getting the token is what
`pkg/client/auth` is for.

```go
import "github.com/mechanical-collective/soundcloud-go/pkg/client/auth"
```

## Which flow to use

| You are building | Use |
|---|---|
| A CLI or script run by the account owner | `auth.Login` / `auth.LoginFull` (interactive, local callback) |
| A web app where users connect their SoundCloud | `auth.AuthorizeURL` + `auth.ExchangeCodeFull` |
| Something that only reads public data | `auth.ClientCredentialsToken` |
| Something long-running | any of the above once, then `auth.RefreshToken` |

## Interactive login (CLIs)

```go
token, err := auth.Login(clientID, clientSecret)
```

`Login`:

1. prints the SoundCloud authorize URL,
2. serves `http://localhost:8080/callback` until the browser comes back (at most two minutes),
3. exchanges the returned code for an access token.

`LoginFull` does the same and returns a `*auth.TokenResponse`, which also
carries the **refresh token** and `ExpiresIn` (seconds). Use it whenever the
program will outlive the access token.

The callback server uses its own `http.ServeMux`, so calling `Login` more than
once in a process is safe. It does not add a route to `http.DefaultServeMux`.

### A different redirect URI

The redirect URI must match one registered on your SoundCloud app exactly.
To use anything other than `auth.DefaultRedirectURI`:

```go
resp, err := auth.LoginFullWithRedirect(clientID, clientSecret, "http://127.0.0.1:9876/oauth")
```

The URI must be plain `http` with a host. The library listens on that host and
port and serves that path.

## Web apps

A web app has its own callback route, so it doesn't need the local server.
Send the user to the authorize URL, then exchange the code your route receives:

```go
// 1. Redirect the user here.
http.Redirect(w, r, auth.AuthorizeURL(clientID, redirectURI), http.StatusFound)

// 2. In your callback handler:
code := r.URL.Query().Get("code")
resp, err := auth.ExchangeCodeFull(clientID, clientSecret, redirectURI, code)
// store resp.AccessToken, resp.RefreshToken, and the expiry
```

:::caution
`AuthorizeURL` does not add a `state` parameter. For a web app, append your own
and check it in the callback, or the flow is open to login CSRF. PKCE isn't
supported yet either.
:::

## Client credentials

For an app acting as itself rather than on behalf of a user:

```go
token, err := auth.ClientCredentialsToken(clientID, clientSecret)
```

A client-credentials token has no user, so anything under `Me()` and any write
will be refused.

## Refreshing

```go
resp, err := auth.RefreshToken(stored.RefreshToken, clientID, clientSecret)
```

SoundCloud may rotate the refresh token on every refresh. Always store the
`RefreshToken` from the response, not the one you sent.
[Keep a token fresh](./examples/keep-a-token-fresh.mdx) is a complete program
that does this.

## When a token request fails

Every function in `auth` returns a `*auth.TokenError` for a non-2xx response:

```go
var tokenErr *auth.TokenError
if errors.As(err, &tokenErr) && tokenErr.Code == "invalid_grant" {
	// the refresh token was revoked or already used: sign in again
}
```

It carries `StatusCode`, the OAuth `Code` (`error`) and `Description`
(`error_description`). It **never** carries the response body. The token
endpoint echoes credentials back in its body, including your client secret
and the refresh token on a failed refresh, so the body is dropped before the
error is built. This means you can log the error as-is.

## Password grant

`auth.PasswordCredentialsToken` and `auth.PasswordCredentialsFull` exist for
apps SoundCloud has approved for that grant. Most apps aren't, so prefer the
authorization-code flow.

## Keeping tokens safe

Access and refresh tokens are credentials. Store them like passwords: file
mode `0600` or a secret manager. Keep them out of logs and version control.
