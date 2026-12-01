package models

// ForumTopic https://core.telegram.org/bots/api#forumtopic
type ForumTopic struct {
	Name              string `json:"name"`
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
	MessageThreadID   int    `json:"message_thread_id"`
	IconColor         int    `json:"icon_color,omitempty"`
	IsNameImplicit    bool   `json:"is_name_implicit,omitempty"`
}

// ForumTopicCreated https://core.telegram.org/bots/api#forumtopiccreated
type ForumTopicCreated struct {
	Name              string `json:"name"`
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
	IconColor         int    `json:"icon_color"`
	IsNameImplicit    bool   `json:"is_name_implicit,omitempty"`
}

// ForumTopicClosed https://core.telegram.org/bots/api#forumtopicclosed
type ForumTopicClosed struct {
}

// ForumTopicEdited https://core.telegram.org/bots/api#forumtopicedited
type ForumTopicEdited struct {
	Name              string `json:"name,omitempty"`
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
}

// ForumTopicReopened https://core.telegram.org/bots/api#forumtopicreopened
type ForumTopicReopened struct {
}

// GeneralForumTopicHidden https://core.telegram.org/bots/api#generalforumtopichidden
type GeneralForumTopicHidden struct {
}

// GeneralForumTopicUnhidden https://core.telegram.org/bots/api#generalforumtopicunhidden
type GeneralForumTopicUnhidden struct {
}

// UserShared https://core.telegram.org/bots/api#usershared
type UserShared struct {
	RequestID int   `json:"request_id"`
	UserID    int64 `json:"user_id"`
}

// SharedUser https://core.telegram.org/bots/api#shareduser
type SharedUser struct {
	FirstName string      `json:"first_name,omitempty"`
	LastName  string      `json:"last_name,omitempty"`
	Username  string      `json:"username,omitempty"`
	Photo     []PhotoSize `json:"photo,omitempty"`
	UserID    int64       `json:"user_id"`
}

// UsersShared https://core.telegram.org/bots/api#usersshared
type UsersShared struct {
	Users     []SharedUser `json:"users"`
	RequestID int          `json:"request_id"`
}

// ChatShared https://core.telegram.org/bots/api#chatshared
type ChatShared struct {
	Title     string      `json:"title,omitempty"`
	Username  string      `json:"username,omitempty"`
	Photo     []PhotoSize `json:"photo,omitempty"`
	RequestID int         `json:"request_id"`
	ChatID    int64       `json:"chat_id"`
}

// WriteAccessAllowed https://core.telegram.org/bots/api#writeaccessallowed
//
// Inviter is the owner of the bot when that owner invited the user to the private chat.
type WriteAccessAllowed struct {
	Inviter            *User  `json:"inviter,omitempty"`
	WebAppName         string `json:"web_app_name,omitempty"`
	FromRequest        bool   `json:"from_request,omitempty"`
	FromAttachmentMenu bool   `json:"from_attachment_menu,omitempty"`
}
