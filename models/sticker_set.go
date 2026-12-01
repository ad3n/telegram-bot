package models

// StickerSet https://core.telegram.org/bots/api#stickerset
type StickerSet struct {
	Thumbnail   *PhotoSize `json:"thumbnail,omitempty"`
	Name        string     `json:"name"`
	Title       string     `json:"title"`
	StickerType string     `json:"sticker_type"`
	Stickers    []Sticker  `json:"stickers"`
}
