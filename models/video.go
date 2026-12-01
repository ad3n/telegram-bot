package models

// VideoQuality https://core.telegram.org/bots/api#videoquality
type VideoQuality struct {
	FileID       string `json:"file_id"`
	FileUniqueID string `json:"file_unique_id"`
	Codec        string `json:"codec"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	FileSize     int64  `json:"file_size,omitempty"`
}

// Video https://core.telegram.org/bots/api#video
type Video struct {
	Thumbnail      *PhotoSize     `json:"thumbnail,omitempty"`
	FileID         string         `json:"file_id"`
	FileUniqueID   string         `json:"file_unique_id"`
	FileName       string         `json:"file_name,omitempty"`
	MimeType       string         `json:"mime_type,omitempty"`
	Cover          []PhotoSize    `json:"cover,omitempty"`
	Qualities      []VideoQuality `json:"qualities,omitempty"`
	Width          int            `json:"width"`
	Height         int            `json:"height"`
	Duration       int            `json:"duration"`
	StartTimestamp int            `json:"start_timestamp,omitempty"`
	FileSize       int64          `json:"file_size,omitempty"`
}
