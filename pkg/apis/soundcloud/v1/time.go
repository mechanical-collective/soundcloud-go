package v1

import (
	"strings"
	"time"
)

const SoundCloudLayout = "2006/01/02 15:04:05 -0700"

// SoundCloudTime is a wrapper around time.Time that supports the SoundCloud API date format.
type SoundCloudTime struct {
	time.Time
}

func (t *SoundCloudTime) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	if s == "null" || s == "" {
		t.Time = time.Time{}
		return nil
	}
	// Try parsing with the SoundCloud layout
	pt, err := time.Parse(SoundCloudLayout, s)
	if err != nil {
		// Fallback to RFC3339 if that fails (some fields might be standard)
		pt, err = time.Parse(time.RFC3339, s)
		if err != nil {
			return err
		}
	}
	t.Time = pt
	return nil
}

func (t SoundCloudTime) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + t.Format(SoundCloudLayout) + `"`), nil
}
