package models

// Game https://core.telegram.org/bots/api#game
type Game struct {
	Animation    *Animation      `json:"animation,omitempty"`
	Title        string          `json:"title"`
	Description  string          `json:"description"`
	Text         string          `json:"text,omitempty"`
	Photo        []PhotoSize     `json:"photo"`
	TextEntities []MessageEntity `json:"text_entities,omitempty"`
}

// GameHighScore https://core.telegram.org/bots/api#gamehighscore
type GameHighScore struct {
	User     User `json:"user"`
	Position int  `json:"position"`
	Score    int  `json:"score"`
}
