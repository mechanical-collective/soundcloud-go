---
title: auth package
---

# `auth`

```go
import "github.com/mechanical-collective/soundcloud-go/pkg/client/auth"
```

For when to use which, see [Authentication](../authentication.md).

## Interactive

| Function | Returns |
|---|---|
| `Login(clientID, clientSecret)` | access token |
| `LoginFull(clientID, clientSecret)` | `*TokenResponse` |
| `LoginWithRedirect(clientID, clientSecret, redirectURI)` | access token |
| `LoginFullWithRedirect(clientID, clientSecret, redirectURI)` | `*TokenResponse` |

These print the authorize URL to stdout, serve the redirect URI locally, and
give up after two minutes. `DefaultRedirectURI` is `http://localhost:8080/callback`.

## Authorization code, for web apps

| Function | Returns |
|---|---|
| `AuthorizeURL(clientID, redirectURI)` | the URL to send the user to |
| `ExchangeCode(clientID, clientSecret, redirectURI, code)` | access token |
| `ExchangeCodeFull(clientID, clientSecret, redirectURI, code)` | `*TokenResponse` |

## Other grants

| Function | Returns |
|---|---|
| `ClientCredentialsToken(clientID, clientSecret)` | access token |
| `RefreshToken(refreshToken, clientID, clientSecret)` | `*TokenResponse` |
| `PasswordCredentialsToken(username, password, clientID, clientSecret)` | access token |
| `PasswordCredentialsFull(username, password, clientID, clientSecret)` | `*TokenResponse` |

## Types

```go
type TokenResponse struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int // seconds; 0 means unknown
}
```

`TokenError` is described under [Errors](./errors.md#token-errors).

:::caution[No timeout]
These functions take no `context.Context` and use an `http.Client` with no
timeout, so a token endpoint that stops responding blocks them indefinitely.
In a server, call them from a goroutine you can abandon, or bound them
another way.
:::
