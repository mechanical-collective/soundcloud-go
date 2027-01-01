package v1

import (
	"encoding/json"
	"io"
)

// User represents a SoundCloud user.
type User struct {
	ID                   int64          `json:"id,omitempty"`
	URN                  string         `json:"urn,omitempty"`
	Username             string         `json:"username,omitempty"`
	FullName             string         `json:"full_name,omitempty"`
	FirstName            string         `json:"first_name,omitempty"`
	LastName             string         `json:"last_name,omitempty"`
	AvatarURL            string         `json:"avatar_url,omitempty"`
	City                 string         `json:"city,omitempty"`
	Country              string         `json:"country,omitempty"`
	Description          string         `json:"description,omitempty"`
	DiscogsName          string         `json:"discogs_name,omitempty"`
	FollowersCount       int            `json:"followers_count,omitempty"`
	FollowingsCount      int            `json:"followings_count,omitempty"`
	Kind                 string         `json:"kind,omitempty"`
	LastModified         SoundCloudTime `json:"last_modified,omitempty"`
	CreatedAt            SoundCloudTime `json:"created_at,omitempty"`
	Permalink            string         `json:"permalink,omitempty"`
	PermalinkURL         string         `json:"permalink_url,omitempty"`
	Plan                 string         `json:"plan,omitempty"`
	PlaylistCount        int            `json:"playlist_count,omitempty"`
	PublicFavoritesCount int            `json:"public_favorites_count,omitempty"`
	RepostsCount         int            `json:"reposts_count,omitempty"`
	TrackCount           int            `json:"track_count,omitempty"`
	URI                  string         `json:"uri,omitempty"`
	Website              string         `json:"website,omitempty"`
	WebsiteTitle         string         `json:"website_title,omitempty"`
}

// Quota holds SoundCloud upload quota information for the authenticated user.
type Quota struct {
	UnlimitedUploadQuota bool `json:"unlimited_upload_quota,omitempty"`
	UploadSecondsUsed    int  `json:"upload_seconds_used,omitempty"`
	UploadSecondsLeft    int  `json:"upload_seconds_left,omitempty"`
}

// MeUser extends User with fields only available for the authenticated user.
type MeUser struct {
	User
	CommentsCount         int    `json:"comments_count,omitempty"`
	LikesCount            int    `json:"likes_count,omitempty"`
	Locale                string `json:"locale,omitempty"`
	Online                bool   `json:"online,omitempty"`
	PrimaryEmailConfirmed bool   `json:"primary_email_confirmed,omitempty"`
	PrivatePlaylistsCount int    `json:"private_playlists_count,omitempty"`
	PrivateTracksCount    int    `json:"private_tracks_count,omitempty"`
	Quota                 *Quota `json:"quota,omitempty"`
}

// WebProfile represents an external link on a user's SoundCloud profile.
type WebProfile struct {
	ID        int64          `json:"id,omitempty"`
	Kind      string         `json:"kind,omitempty"`
	Service   string         `json:"service,omitempty"`
	Title     string         `json:"title,omitempty"`
	URL       string         `json:"url,omitempty"`
	Username  string         `json:"username,omitempty"`
	CreatedAt SoundCloudTime `json:"created_at,omitempty"`
}

// WebProfileList is a list of WebProfiles.
type WebProfileList struct {
	Collection []WebProfile `json:"collection"`
}

// Track represents a SoundCloud track.
type Track struct {
	ID                    int64          `json:"id,omitempty"`
	URN                   string         `json:"urn,omitempty"`
	Kind                  string         `json:"kind,omitempty"`
	Title                 string         `json:"title,omitempty"`
	Duration              int            `json:"duration,omitempty"` // in milliseconds
	Genre                 string         `json:"genre,omitempty"`
	ArtworkURL            string         `json:"artwork_url,omitempty"`
	CreatedAt             SoundCloudTime `json:"created_at,omitempty"`
	Description           string         `json:"description,omitempty"`
	Downloadable          *bool          `json:"downloadable,omitempty"` // pointer so "leave alone" (nil) stays distinct from "set false"
	DownloadCount         int            `json:"download_count,omitempty"`
	DownloadURL           string         `json:"download_url,omitempty"`
	Streamable            bool           `json:"streamable,omitempty"`
	StreamURL             string         `json:"stream_url,omitempty"`
	PlaybackCount         int            `json:"playback_count,omitempty"`
	FavoritingsCount      int            `json:"favoritings_count,omitempty"`
	CommentCount          int            `json:"comment_count,omitempty"`
	Commentable           bool           `json:"commentable,omitempty"`
	User                  *User          `json:"user,omitempty"`
	LabelName             string         `json:"label_name,omitempty"`
	License               string         `json:"license,omitempty"`
	Permalink             string         `json:"permalink,omitempty"`
	PermalinkURL          string         `json:"permalink_url,omitempty"`
	Sharing               string         `json:"sharing,omitempty"` // public, private
	TagList               string         `json:"tag_list,omitempty"`
	URI                   string         `json:"uri,omitempty"`
	WaveformURL           string         `json:"waveform_url,omitempty"`
	Access                string         `json:"access,omitempty"` // playable, preview, blocked
	BPM                   float64        `json:"bpm,omitempty"`
	EmbeddableBy          string         `json:"embeddable_by,omitempty"`
	ISRC                  string         `json:"isrc,omitempty"`
	KeySignature          string         `json:"key_signature,omitempty"`
	MetadataArtist        string         `json:"metadata_artist,omitempty"`
	PurchaseTitle         string         `json:"purchase_title,omitempty"`
	PurchaseURL           string         `json:"purchase_url,omitempty"`
	Release               string         `json:"release,omitempty"`
	ReleaseDay            int            `json:"release_day,omitempty"`
	ReleaseMonth          int            `json:"release_month,omitempty"`
	ReleaseYear           int            `json:"release_year,omitempty"`
	RepostsCount          int            `json:"reposts_count,omitempty"`
	RevealComments        bool           `json:"reveal_comments,omitempty"`
	RevealStats           bool           `json:"reveal_stats,omitempty"`
	SecretURI             string         `json:"secret_uri,omitempty"`
	UserFavorite          bool           `json:"user_favorite,omitempty"`
	UserPlaybackCount     int            `json:"user_playback_count,omitempty"`
	AvailableCountryCodes string         `json:"available_country_codes,omitempty"`
}

// Streams holds the available streaming URLs for a track.
type Streams struct {
	HLSAAC160URL     string `json:"hls_aac_160_url,omitempty"`
	HTTPMP3128URL    string `json:"http_mp3_128_url,omitempty"`
	HLSMP3128URL     string `json:"hls_mp3_128_url,omitempty"`
	PreviewMP3128URL string `json:"preview_mp3_128_url,omitempty"`
}

// Playlist represents a SoundCloud playlist.
type Playlist struct {
	ID            int64          `json:"id,omitempty"`
	URN           string         `json:"urn,omitempty"`
	Kind          string         `json:"kind,omitempty"`
	Title         string         `json:"title,omitempty"`
	Duration      int            `json:"duration,omitempty"`
	Genre         string         `json:"genre,omitempty"`
	ArtworkURL    string         `json:"artwork_url,omitempty"`
	CreatedAt     SoundCloudTime `json:"created_at,omitempty"`
	LastModified  SoundCloudTime `json:"last_modified,omitempty"`
	Description   string         `json:"description,omitempty"`
	Downloadable  bool           `json:"downloadable,omitempty"`
	EAN           string         `json:"ean,omitempty"`
	EmbeddableBy  string         `json:"embeddable_by,omitempty"`
	LabelID       int64          `json:"label_id,omitempty"`
	LabelName     string         `json:"label_name,omitempty"`
	License       string         `json:"license,omitempty"`
	Permalink     string         `json:"permalink,omitempty"`
	PermalinkURL  string         `json:"permalink_url,omitempty"`
	PlaylistType  string         `json:"playlist_type,omitempty"`
	PurchaseTitle string         `json:"purchase_title,omitempty"`
	PurchaseURL   string         `json:"purchase_url,omitempty"`
	Release       string         `json:"release,omitempty"`
	// ReleaseDate is write-only (formatted yyyy-mm-dd). SoundCloud's playlist
	// write API accepts playlist[release_date] as the canonical release-date
	// field; the response carries the same date split into the three integer
	// fields below. Setting Release{Day,Month,Year} on a write payload has no
	// effect — the API silently drops them.
	ReleaseDate  string  `json:"release_date,omitempty"`
	ReleaseDay   int     `json:"release_day,omitempty"`
	ReleaseMonth int     `json:"release_month,omitempty"`
	ReleaseYear  int     `json:"release_year,omitempty"`
	Sharing      string  `json:"sharing,omitempty"`
	Streamable   bool    `json:"streamable,omitempty"`
	TagList      string  `json:"tag_list,omitempty"`
	Tags         string  `json:"tags,omitempty"`
	TrackCount   int     `json:"track_count,omitempty"`
	Tracks       []Track `json:"tracks,omitempty"`
	TracksURI    string  `json:"tracks_uri,omitempty"`
	Type         string  `json:"type,omitempty"`
	URI          string  `json:"uri,omitempty"`
	User         *User   `json:"user,omitempty"`
	UserURN      string  `json:"user_urn,omitempty"`
	Label        *User   `json:"label,omitempty"`
	LikesCount   int     `json:"likes_count,omitempty"`
}

// Comment represents a SoundCloud comment.
type Comment struct {
	ID        int64          `json:"id,omitempty"`
	URN       string         `json:"urn,omitempty"`
	Kind      string         `json:"kind,omitempty"`
	Body      string         `json:"body,omitempty"`
	CreatedAt SoundCloudTime `json:"created_at,omitempty"`
	Timestamp int            `json:"timestamp,omitempty"` // milliseconds from start of track
	TrackID   int64          `json:"track_id,omitempty"`
	TrackURN  string         `json:"track_urn,omitempty"`
	UserID    int64          `json:"user_id,omitempty"`
	UserURN   string         `json:"user_urn,omitempty"`
	URI       string         `json:"uri,omitempty"`
	User      *User          `json:"user,omitempty"`
}

// Activity represents a single item in a SoundCloud activity feed.
// Origin may be a Track or Playlist; use json.Unmarshal to decode.
type Activity struct {
	Type   string          `json:"type"`
	Origin json.RawMessage `json:"origin,omitempty"`
}

// ActivityList is the response from activity/feed endpoints.
type ActivityList struct {
	Collection []Activity `json:"collection"`
	NextHref   string     `json:"next_href,omitempty"`
	FutureHref string     `json:"future_href,omitempty"`
}

// FileUpdate carries an optional file to be uploaded as part of a track update.
// Pass nil to skip updating that file.
type FileUpdate struct {
	Filename string
	Reader   io.Reader
}

// ListOptions contains parameters for list/search queries.
// Not all fields apply to every endpoint; see the SoundCloud API docs.
type ListOptions struct {
	Q                  string `json:"q,omitempty"`
	Limit              int    `json:"limit,omitempty"`
	Offset             int    `json:"offset,omitempty"`
	LinkedPartitioning bool   `json:"linked_partitioning,omitempty"`
	// Track search filters
	Access        []string `json:"access,omitempty"` // playable, preview, blocked
	Genres        string   `json:"genres,omitempty"` // comma-separated
	Tags          string   `json:"tags,omitempty"`   // comma-separated
	BPMFrom       float64  `json:"bpm_from,omitempty"`
	BPMTo         float64  `json:"bpm_to,omitempty"`
	DurationFrom  int      `json:"duration_from,omitempty"` // ms
	DurationTo    int      `json:"duration_to,omitempty"`   // ms
	CreatedAtFrom string   `json:"created_at_from,omitempty"`
	CreatedAtTo   string   `json:"created_at_to,omitempty"`
}

// UserList is a list of Users.
type UserList struct {
	Collection []User `json:"collection"`
	NextHref   string `json:"next_href,omitempty"`
}

// TrackList is a list of Tracks.
type TrackList struct {
	Collection []Track `json:"collection"`
	NextHref   string  `json:"next_href,omitempty"`
}

// PlaylistList is a list of Playlists.
type PlaylistList struct {
	Collection []Playlist `json:"collection"`
	NextHref   string     `json:"next_href,omitempty"`
}

// CommentList is a list of Comments.
type CommentList struct {
	Collection []Comment `json:"collection"`
	NextHref   string    `json:"next_href,omitempty"`
}
