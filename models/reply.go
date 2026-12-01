package models

import (
	"encoding/json"
)

// TextQuote https://core.telegram.org/bots/api#textquote
type TextQuote struct {
	Text      string          `json:"text"`
	Entities  []MessageEntity `json:"entities,omitempty"`
	RichTexts []RichText      `json:"rich_texts,omitempty"`
	Position  int             `json:"position"`
	IsManual  bool            `json:"is_manual,omitempty"`
}

// ExternalReplyInfo https://core.telegram.org/bots/api#externalreplyinfo
type ExternalReplyInfo struct {
	Origin             MessageOrigin       `json:"origin"`
	Chat               *Chat               `json:"chat,omitempty"`
	LinkPreviewOptions *LinkPreviewOptions `json:"link_preview_options,omitempty"`
	Animation          *Animation          `json:"animation,omitempty"`
	Audio              *Audio              `json:"audio,omitempty"`
	Document           *Document           `json:"document,omitempty"`
	PaidMedia          *PaidMediaInfo      `json:"paid_media,omitempty"`
	Sticker            *Sticker            `json:"sticker,omitempty"`
	Story              *Story              `json:"story,omitempty"`
	Video              *Video              `json:"video,omitempty"`
	VideoNote          *VideoNote          `json:"video_note,omitempty"`
	Voice              *Voice              `json:"voice,omitempty"`
	Widget             *Widget             `json:"widget,omitempty"`
	Checklist          *Checklist          `json:"checklist,omitempty"`
	Contact            *Contact            `json:"contact,omitempty"`
	Dice               *Dice               `json:"dice,omitempty"`
	Game               *Game               `json:"game,omitempty"`
	Giveaway           *Giveaway           `json:"giveaway,omitempty"`
	GiveawayWinners    *GiveawayWinners    `json:"giveaway_winners,omitempty"`
	Invoice            *Invoice            `json:"invoice,omitempty"`
	Location           *Location           `json:"location,omitempty"`
	Poll               *Poll               `json:"poll,omitempty"`
	Venue              *Venue              `json:"venue,omitempty"`
	LivePhoto          *LivePhoto          `json:"live_photo,omitempty"`
	Photo              []PhotoSize         `json:"photo,omitempty"`
	MessageID          int                 `json:"message_id,omitempty"`
	HasMediaSpoiler    bool                `json:"has_media_spoiler,omitempty"`
}

// ReplyParameters https://core.telegram.org/bots/api#replyparameters
type ReplyParameters struct {
	ChatID                   any             `json:"chat_id,omitempty"`
	Quote                    string          `json:"quote,omitempty"`
	QuoteParseMode           ParseMode       `json:"quote_parse_mode,omitempty"`
	PollOptionID             string          `json:"poll_option_id,omitempty"`
	QuoteEntities            []MessageEntity `json:"quote_entities,omitempty"`
	QuoteRichTexts           []RichText      `json:"quote_rich_texts,omitempty"`
	MessageID                int             `json:"message_id,omitempty"`
	EphemeralMessageID       int             `json:"ephemeral_message_id,omitempty"`
	QuotePosition            int             `json:"quote_position,omitempty"`
	ChecklistTaskID          int             `json:"checklist_task_id,omitempty"`
	AllowSendingWithoutReply bool            `json:"allow_sending_without_reply,omitempty"`
}

// MessageOriginType https://core.telegram.org/bots/api#messageorigin
type MessageOriginType string

const (
	MessageOriginTypeUser       MessageOriginType = "user"
	MessageOriginTypeHiddenUser MessageOriginType = "hidden_user"
	MessageOriginTypeChat       MessageOriginType = "chat"
	MessageOriginTypeChannel    MessageOriginType = "channel"
)

// MessageOrigin https://core.telegram.org/bots/api#messageorigin
type MessageOrigin struct {
	MessageOriginUser       *MessageOriginUser
	MessageOriginHiddenUser *MessageOriginHiddenUser
	MessageOriginChat       *MessageOriginChat
	MessageOriginChannel    *MessageOriginChannel
	Type                    MessageOriginType
}

func (mo *MessageOrigin) UnmarshalJSON(data []byte) error {
	v := struct {
		Type MessageOriginType `json:"type"`
	}{}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	if v.Type == "" {
		return missingDiscriminator("MessageOrigin")
	}

	mo.Type = v.Type

	switch v.Type {
	case MessageOriginTypeUser:
		mo.MessageOriginUser = &MessageOriginUser{}
		return json.Unmarshal(data, mo.MessageOriginUser)
	case MessageOriginTypeHiddenUser:
		mo.MessageOriginHiddenUser = &MessageOriginHiddenUser{}
		return json.Unmarshal(data, mo.MessageOriginHiddenUser)
	case MessageOriginTypeChat:
		mo.MessageOriginChat = &MessageOriginChat{}
		return json.Unmarshal(data, mo.MessageOriginChat)
	case MessageOriginTypeChannel:
		mo.MessageOriginChannel = &MessageOriginChannel{}
		return json.Unmarshal(data, mo.MessageOriginChannel)
	}

	return nil
}

func (mo *MessageOrigin) MarshalJSON() ([]byte, error) {
	switch mo.Type {
	case MessageOriginTypeUser:
		mo.MessageOriginUser.Type = MessageOriginTypeUser
		return json.Marshal(mo.MessageOriginUser)
	case MessageOriginTypeHiddenUser:
		mo.MessageOriginHiddenUser.Type = MessageOriginTypeHiddenUser
		return json.Marshal(mo.MessageOriginHiddenUser)
	case MessageOriginTypeChat:
		mo.MessageOriginChat.Type = MessageOriginTypeChat
		return json.Marshal(mo.MessageOriginChat)
	case MessageOriginTypeChannel:
		mo.MessageOriginChannel.Type = MessageOriginTypeChannel
		return json.Marshal(mo.MessageOriginChannel)
	}

	return marshalUnknownVariant("MessageOrigin", "type", mo.Type)
}

// MessageOriginUser https://core.telegram.org/bots/api#messageoriginuser
type MessageOriginUser struct {
	Type       MessageOriginType `json:"type"` // always “user”
	SenderUser User              `json:"sender_user"`
	Date       int               `json:"date"`
}

// MessageOriginHiddenUser https://core.telegram.org/bots/api#messageoriginhiddenuser
type MessageOriginHiddenUser struct {
	Type           MessageOriginType `json:"type"` // always “hidden_user”
	SenderUserName string            `json:"sender_user_name"`
	Date           int               `json:"date"`
}

// MessageOriginChat https://core.telegram.org/bots/api#messageoriginchat
type MessageOriginChat struct {
	AuthorSignature *string           `json:"author_signature,omitempty"`
	Type            MessageOriginType `json:"type"` // always “chat”
	SenderChat      Chat              `json:"sender_chat"`
	Date            int               `json:"date"`
}

// MessageOriginChannel https://core.telegram.org/bots/api#messageoriginchannel
type MessageOriginChannel struct {
	AuthorSignature *string           `json:"author_signature,omitempty"`
	Type            MessageOriginType `json:"type"` // always “channel”
	Chat            Chat              `json:"chat"`
	Date            int               `json:"date"`
	MessageID       int               `json:"message_id"`
}
