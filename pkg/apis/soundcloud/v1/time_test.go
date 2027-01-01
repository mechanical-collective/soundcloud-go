package v1

import (
	"encoding/json"
	"testing"
	"time"
)

func TestSoundCloudTime_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		want    time.Time
		wantErr bool
	}{
		{
			name: "SoundCloud Format",
			json: `"2025/10/31 03:52:33 +0000"`,
			want: time.Date(2025, 10, 31, 3, 52, 33, 0, time.UTC),
		},
		{
			name: "RFC3339 Format",
			json: `"2025-10-31T03:52:33Z"`,
			want: time.Date(2025, 10, 31, 3, 52, 33, 0, time.UTC),
		},
		{
			name: "Null",
			json: `null`,
			want: time.Time{},
		},
		{
			name: "Empty String",
			json: `""`,
			want: time.Time{},
		},
		{
			name:    "Invalid Format",
			json:    `"invalid-date"`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got SoundCloudTime
			err := json.Unmarshal([]byte(tt.json), &got)
			if (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !got.Equal(tt.want) {
				t.Errorf("UnmarshalJSON() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSoundCloudTime_MarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		time    time.Time
		want    string
		wantErr bool
	}{
		{
			name: "Valid Time",
			time: time.Date(2025, 10, 31, 3, 52, 33, 0, time.UTC),
			want: `"2025/10/31 03:52:33 +0000"`,
		},
		{
			name: "Zero Time",
			time: time.Time{},
			want: `null`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			st := SoundCloudTime{Time: tt.time}
			got, err := st.MarshalJSON()
			if (err != nil) != tt.wantErr {
				t.Errorf("MarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if string(got) != tt.want {
				t.Errorf("MarshalJSON() got = %s, want %s", got, tt.want)
			}
		})
	}
}
