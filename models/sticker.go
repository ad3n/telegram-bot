package models

import "io"

// MaskPosition https://core.telegram.org/bots/api#maskposition
type MaskPosition struct {
	Point  string  `json:"point"`
	XShift float64 `json:"x_shift"`
	YShift float64 `json:"y_shift"`
	Scale  float64 `json:"scale"`
}

// Sticker https://core.telegram.org/bots/api#sticker
type Sticker struct {
	Thumbnail        *PhotoSize    `json:"thumbnail,omitempty"`
	PremiumAnimation *File         `json:"premium_animation,omitempty"`
	MaskPosition     *MaskPosition `json:"mask_position,omitempty"`
	FileID           string        `json:"file_id"`
	FileUniqueID     string        `json:"file_unique_id"`
	Type             string        `json:"type"`
	Emoji            string        `json:"emoji,omitempty"`
	SetName          string        `json:"set_name,omitempty"`
	CustomEmojiID    string        `json:"custom_emoji_id"`
	Width            int           `json:"width"`
	Height           int           `json:"height"`
	FileSize         int           `json:"file_size,omitempty"`
	IsAnimated       bool          `json:"is_animated"`
	IsVideo          bool          `json:"is_video"`
	NeedsRepainting  bool          `json:"needs_repainting,omitempty"`
}

// InputSticker https://core.telegram.org/bots/api#inputsticker
type InputSticker struct {
	StickerAttachment io.Reader     `json:"-"`
	MaskPosition      *MaskPosition `json:"mask_position,omitempty"`
	Sticker           string        `json:"sticker"`
	Format            string        `json:"format"`
	EmojiList         []string      `json:"emoji_list"`
	Keywords          []string      `json:"keywords,omitempty"`
}
