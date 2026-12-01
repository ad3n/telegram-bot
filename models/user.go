package models

// UserProfilePhotos https://core.telegram.org/bots/api#userprofilephotos
type UserProfilePhotos struct {
	Photos     [][]PhotoSize `json:"photos"`
	TotalCount int           `json:"total_count"`
}

// User https://core.telegram.org/bots/api#user
type User struct {
	FirstName             string `json:"first_name,omitempty"`
	LastName              string `json:"last_name,omitempty"`
	Username              string `json:"username,omitempty"`
	LanguageCode          string `json:"language_code,omitempty"`
	ID                    int64  `json:"id"`
	IsBot                 bool   `json:"is_bot"`
	IsPremium             bool   `json:"is_premium,omitempty"`
	AddedToAttachmentMenu bool   `json:"added_to_attachment_menu,omitempty"`

	// Deprecated: Use BotFullInfo.CanJoinGroups.
	CanJoinGroups bool `json:"can_join_groups,omitempty"`
	// Deprecated: Use BotFullInfo.CanReadAllGroupMessages.
	CanReadAllGroupMessages bool `json:"can_read_all_group_messages,omitempty"`
	// Deprecated: Use BotFullInfo.SupportsInlineQueries.
	SupportInlineQueries bool `json:"supports_inline_queries,omitempty"`
	// Deprecated: Use BotFullInfo.CanConnectToBusiness.
	CanConnectToBusiness bool `json:"can_connect_to_business,omitempty"`
	// Deprecated: Use BotFullInfo.HasTopicsEnabled.
	HasTopicsEnabled bool `json:"has_topics_enabled,omitempty"`
	// Deprecated: Use BotFullInfo.AllowsUsersToCreateTopics.
	AllowsUsersToCreateTopics bool `json:"allows_users_to_create_topics,omitempty"`
	// Deprecated: Use BotFullInfo.CanManageBots.
	CanManageBots bool `json:"can_manage_bots,omitempty"`
	// Deprecated: Use BotFullInfo.SupportsJoinRequestQueries.
	SupportsJoinRequestQueries bool `json:"supports_join_request_queries,omitempty"`
	// Deprecated: Use BotFullInfo.SupportsGuestQueries.
	SupportsGuestQueries bool `json:"supports_guest_queries,omitempty"`
}

// BotFullInfo https://core.telegram.org/bots/api#botfullinfo
type BotFullInfo struct {
	FirstName                  string   `json:"first_name"`
	Username                   string   `json:"username,omitempty"`
	InlineQueryPlaceholder     string   `json:"inline_query_placeholder,omitempty"`
	ActiveUsernames            []string `json:"active_usernames,omitempty"`
	ID                         int64    `json:"id"`
	IsBot                      bool     `json:"is_bot"`
	CanJoinGroups              bool     `json:"can_join_groups"`
	CanReadAllGroupMessages    bool     `json:"can_read_all_group_messages"`
	SupportsGuestQueries       bool     `json:"supports_guest_queries"`
	SupportsInlineQueries      bool     `json:"supports_inline_queries"`
	NeedsInlineQueryLocation   bool     `json:"needs_inline_query_location"`
	CanConnectToBusiness       bool     `json:"can_connect_to_business"`
	HasMainWebApp              bool     `json:"has_main_web_app"`
	HasTopicsEnabled           bool     `json:"has_topics_enabled"`
	AllowsUsersToCreateTopics  bool     `json:"allows_users_to_create_topics"`
	HasTopicSidebar            bool     `json:"has_topic_sidebar"`
	CanManageBots              bool     `json:"can_manage_bots"`
	SupportsJoinRequestQueries bool     `json:"supports_join_request_queries"`
}

// UserProfileAudios https://core.telegram.org/bots/api#userprofileaudios
type UserProfileAudios struct {
	Audios     []Audio `json:"audios"`
	TotalCount int     `json:"total_count"`
}
