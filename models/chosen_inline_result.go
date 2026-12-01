package models

// ChosenInlineResult https://core.telegram.org/bots/api#choseninlineresult
type ChosenInlineResult struct {
	Location        *Location `json:"location,omitempty"`
	ResultID        string    `json:"result_id"`
	InlineMessageID string    `json:"inline_message_id,omitempty"`
	Query           string    `json:"query"`
	From            User      `json:"from"`
}
