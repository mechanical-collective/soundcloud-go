package rest

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// A SoundCloud validation body is the operator's main diagnostic, so it must
// survive intact.
func TestResultInto_KeepsASmallErrorBody(t *testing.T) {
	body := `{"errors":[{"error_message":"Title has already been taken"}],"code":422}`
	r := Result{
		body:       io.NopCloser(strings.NewReader(body)),
		statusCode: http.StatusUnprocessableEntity,
	}

	err := r.Into(&struct{}{})
	if err == nil {
		t.Fatal("expected an error for a 422")
	}
	if !strings.Contains(err.Error(), "Title has already been taken") {
		t.Errorf("the validation body was lost: %s", err.Error())
	}
	if !strings.Contains(err.Error(), "status 422") {
		t.Errorf("the status code was lost: %s", err.Error())
	}
}

// An unbounded body — an HTML error page from a proxy, a request echo — must
// not go into an error string that ends up in a caller's logs, traces and
// storage.
func TestResultInto_ClampsAHugeErrorBody(t *testing.T) {
	huge := strings.Repeat("A", maxErrorBodyBytes*4)
	r := Result{
		body:       io.NopCloser(strings.NewReader(huge)),
		statusCode: http.StatusBadGateway,
	}

	err := r.Into(&struct{}{})
	if err == nil {
		t.Fatal("expected an error for a 502")
	}
	msg := err.Error()

	if len(msg) > maxErrorBodyBytes+200 {
		t.Errorf("error string is %d bytes, want it clamped near %d", len(msg), maxErrorBodyBytes)
	}
	if !strings.Contains(msg, "(truncated)") {
		t.Errorf("expected a truncation marker: %.120s", msg)
	}
	// The reported length is the true length, so a truncated message still
	// says how much there was.
	if !strings.Contains(msg, "body 16384 bytes") {
		t.Errorf("expected the true body length in the message: %.120s", msg)
	}
}
