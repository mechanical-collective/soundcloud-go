---
title: Errors
---

# Errors

## API errors

A non-2xx response from the API becomes an error of the form:

```text
request failed with status 422 (body 137 bytes): {"errors":[{"error_message":"..."}]}
```

The body is kept because it's the useful part: a `422`'s `errors[]` names
the field SoundCloud rejected. It is **capped at 4 KiB** in the message, so an
HTML error page from a proxy can't produce an unbounded error string. The
reported byte count is always the real length.

Calls that return no value (`Delete`, likes, reposts, follow) report only the
status: `request failed with status 404`.

:::note
These are plain errors, so the status isn't available as a field and you
can't check for a 404 with `errors.As`. If you need to branch on the status,
match on the message for now.
:::

## Token errors

Anything in `pkg/client/auth` returns a `*auth.TokenError` for a failed token
request:

```go
type TokenError struct {
	StatusCode  int    // HTTP status
	Code        string // OAuth "error", e.g. "invalid_grant"
	Description string // OAuth "error_description", or SoundCloud's errors[].error_message
}
```

Unlike API errors, a `TokenError` **never includes the response body**. The
token endpoint returns access and refresh tokens on success, and on failure it
echoes back the request it rejected, client secret and refresh token included.
Only the parsed fields above are kept, each capped at 256 characters. You can
log a `TokenError` or send it to a tracing backend without leaking credentials.

```go
var tokenErr *auth.TokenError
if errors.As(err, &tokenErr) {
	switch tokenErr.Code {
	case "invalid_grant":
		// refresh token revoked or already used: sign in again
	case "invalid_client":
		// wrong client ID or secret
	}
}
```

## Transport errors

Network failures, context cancellation and timeouts are returned exactly as
`net/http` produced them, so `errors.Is(err, context.DeadlineExceeded)` works
as usual.
