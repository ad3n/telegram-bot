package bot

import (
	"encoding/json"

	"github.com/ad3n/telegram-bot/models"
)

type SetWebhookParams struct {
	Certificate        models.InputFile `json:"certificate,omitempty"`
	URL                string           `json:"url"`
	IPAddress          string           `json:"ip_address,omitempty"`
	SecretToken        string           `json:"secret_token,omitempty"`
	AllowedUpdates     []string         `json:"allowed_updates,omitempty"`
	MaxConnections     int              `json:"max_connections,omitempty"`
	DropPendingUpdates bool             `json:"drop_pending_updates,omitempty"`
}

type DeleteWebhookParams struct {
	DropPendingUpdates bool `json:"drop_pending_updates,omitempty"`
}

// SendMessageParams https://core.telegram.org/bots/api#sendmessage
type SendMessageParams struct {
	ChatID                     any                                `json:"chat_id,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	LinkPreviewOptions         *models.LinkPreviewOptions         `json:"link_preview_options,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	Text                       string                             `json:"text"`
	ParseMode                  models.ParseMode                   `json:"parse_mode,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	Entities                   []models.MessageEntity             `json:"entities,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
}

// ForwardMessageParams https://core.telegram.org/bots/api#forwardmessage
type ForwardMessageParams struct {
	ChatID                  any                             `json:"chat_id"`
	FromChatID              any                             `json:"from_chat_id"`
	SuggestedPostParameters *models.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	MessageEffectID         string                          `json:"message_effect_id,omitempty"`
	MessageThreadID         int                             `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID   int                             `json:"direct_messages_topic_id,omitempty"`
	VideoStartTimestamp     int                             `json:"video_start_timestamp,omitempty"`
	MessageID               int                             `json:"message_id"`
	DisableNotification     bool                            `json:"disable_notification,omitempty"`
	ProtectContent          bool                            `json:"protect_content,omitempty"`
}

// ForwardMessagesParams https://core.telegram.org/bots/api#forwardmessages
type ForwardMessagesParams struct {
	ChatID                any   `json:"chat_id"`
	FromChatID            any   `json:"from_chat_id"`
	MessageIDs            []int `json:"message_ids"`
	MessageThreadID       int   `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID int   `json:"direct_messages_topic_id,omitempty"`
	DisableNotification   bool  `json:"disable_notification,omitempty"`
	ProtectContent        bool  `json:"protect_content,omitempty"`
}

// CopyMessageParams https://core.telegram.org/bots/api#copymessage
type CopyMessageParams struct {
	ChatID                  any                             `json:"chat_id"`
	FromChatID              any                             `json:"from_chat_id"`
	ReplyMarkup             models.ReplyMarkup              `json:"reply_markup,omitempty"`
	SuggestedPostParameters *models.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	ReplyParameters         *models.ReplyParameters         `json:"reply_parameters,omitempty"`
	Caption                 string                          `json:"caption,omitempty"`
	ParseMode               models.ParseMode                `json:"parse_mode,omitempty"`
	MessageEffectID         string                          `json:"message_effect_id,omitempty"`
	CaptionEntities         []models.MessageEntity          `json:"caption_entities,omitempty"`
	MessageThreadID         int                             `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID   int                             `json:"direct_messages_topic_id,omitempty"`
	MessageID               int                             `json:"message_id"`
	VideoStartTimestamp     int                             `json:"video_start_timestamp,omitempty"`
	ShowCaptionAboveMedia   bool                            `json:"show_caption_above_media,omitempty"`
	DisableNotification     bool                            `json:"disable_notification,omitempty"`
	ProtectContent          bool                            `json:"protect_content,omitempty"`
	AllowPaidBroadcast      bool                            `json:"allow_paid_broadcast,omitempty"`
}

// CopyMessagesParams https://core.telegram.org/bots/api#copymessages
type CopyMessagesParams struct {
	ChatID                any   `json:"chat_id"`
	FromChatID            any   `json:"from_chat_id"`
	MessageIDs            []int `json:"message_ids"`
	MessageThreadID       int   `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID int   `json:"direct_messages_topic_id,omitempty"`
	DisableNotification   bool  `json:"disable_notification,omitempty"`
	ProtectContent        bool  `json:"protect_content,omitempty"`
	RemoveCaption         bool  `json:"remove_caption,omitempty"`
}

// SendPhotoParams https://core.telegram.org/bots/api#sendphoto
type SendPhotoParams struct {
	ChatID                     any                                `json:"chat_id,omitempty"`
	Photo                      models.InputFile                   `json:"photo"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	Caption                    string                             `json:"caption,omitempty"`
	ParseMode                  models.ParseMode                   `json:"parse_mode,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	CaptionEntities            []models.MessageEntity             `json:"caption_entities,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	ShowCaptionAboveMedia      bool                               `json:"show_caption_above_media,omitempty"`
	HasSpoiler                 bool                               `json:"has_spoiler,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
}

// SendAudioParams https://core.telegram.org/bots/api#sendaudio
type SendAudioParams struct {
	ChatID                     any                                `json:"chat_id,omitempty"`
	Audio                      models.InputFile                   `json:"audio"`
	Thumbnail                  models.InputFile                   `json:"thumbnail,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	Caption                    string                             `json:"caption,omitempty"`
	ParseMode                  models.ParseMode                   `json:"parse_mode,omitempty"`
	Performer                  string                             `json:"performer,omitempty"`
	Title                      string                             `json:"title,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	CaptionEntities            []models.MessageEntity             `json:"caption_entities,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	Duration                   int                                `json:"duration,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
}

// SendDocumentParams https://core.telegram.org/bots/api#senddocument
type SendDocumentParams struct {
	ChatID                      any                                `json:"chat_id,omitempty"`
	Document                    models.InputFile                   `json:"document"`
	Thumbnail                   models.InputFile                   `json:"thumbnail,omitempty"`
	ReplyMarkup                 models.ReplyMarkup                 `json:"reply_markup,omitempty"`
	EphemeralMessageParameters  *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	SuggestedPostParameters     *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters             *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	BusinessConnectionID        string                             `json:"business_connection_id,omitempty"`
	Caption                     string                             `json:"caption,omitempty"`
	ParseMode                   models.ParseMode                   `json:"parse_mode,omitempty"`
	MessageEffectID             string                             `json:"message_effect_id,omitempty"`
	CaptionEntities             []models.MessageEntity             `json:"caption_entities,omitempty"`
	MessageThreadID             int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID       int                                `json:"direct_messages_topic_id,omitempty"`
	DisableContentTypeDetection bool                               `json:"disable_content_type_detection,omitempty"`
	DisableNotification         bool                               `json:"disable_notification,omitempty"`
	ProtectContent              bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast          bool                               `json:"allow_paid_broadcast,omitempty"`
}

// SendVideoParams https://core.telegram.org/bots/api#sendvideo
type SendVideoParams struct {
	ChatID                     any                                `json:"chat_id,omitempty"`
	Video                      models.InputFile                   `json:"video"`
	Thumbnail                  models.InputFile                   `json:"thumbnail,omitempty"`
	Cover                      models.InputFile                   `json:"cover,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	Caption                    string                             `json:"caption,omitempty"`
	ParseMode                  models.ParseMode                   `json:"parse_mode,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	CaptionEntities            []models.MessageEntity             `json:"caption_entities,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	Duration                   int                                `json:"duration,omitempty"`
	Width                      int                                `json:"width,omitempty"`
	Height                     int                                `json:"height,omitempty"`
	StartTimestamp             int                                `json:"start_timestamp,omitempty"`
	ShowCaptionAboveMedia      bool                               `json:"show_caption_above_media,omitempty"`
	HasSpoiler                 bool                               `json:"has_spoiler,omitempty"`
	SupportsStreaming          bool                               `json:"supports_streaming,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
}

// SendAnimationParams https://core.telegram.org/bots/api#sendanimation
type SendAnimationParams struct {
	ChatID                     any                                `json:"chat_id,omitempty"`
	Animation                  models.InputFile                   `json:"animation"`
	Thumbnail                  models.InputFile                   `json:"thumbnail,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	Caption                    string                             `json:"caption,omitempty"`
	ParseMode                  models.ParseMode                   `json:"parse_mode,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	CaptionEntities            []models.MessageEntity             `json:"caption_entities,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	Duration                   int                                `json:"duration,omitempty"`
	Width                      int                                `json:"width,omitempty"`
	Height                     int                                `json:"height,omitempty"`
	ShowCaptionAboveMedia      bool                               `json:"show_caption_above_media,omitempty"`
	HasSpoiler                 bool                               `json:"has_spoiler,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
}

// SendVoiceParams https://core.telegram.org/bots/api#sendvoice
type SendVoiceParams struct {
	ChatID                     any                                `json:"chat_id,omitempty"`
	Voice                      models.InputFile                   `json:"voice"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	Caption                    string                             `json:"caption,omitempty"`
	ParseMode                  models.ParseMode                   `json:"parse_mode,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	CaptionEntities            []models.MessageEntity             `json:"caption_entities,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	Duration                   int                                `json:"duration,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
}

// SendVideoNoteParams https://core.telegram.org/bots/api#sendvideonote
type SendVideoNoteParams struct {
	ChatID                     any                                `json:"chat_id,omitempty"`
	VideoNote                  models.InputFile                   `json:"video_note"`
	Thumbnail                  models.InputFile                   `json:"thumbnail,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	Duration                   int                                `json:"duration,omitempty"`
	Length                     int                                `json:"length,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
}

// SendWidgetParams https://core.telegram.org/bots/api#sendwidget
type SendWidgetParams struct {
	ChatID                any                     `json:"chat_id"`
	ReplyMarkup           models.ReplyMarkup      `json:"reply_markup,omitempty"`
	ReplyParameters       *models.ReplyParameters `json:"reply_parameters,omitempty"`
	HTML                  string                  `json:"html"`
	PublicData            string                  `json:"public_data,omitempty"`
	ChatData              string                  `json:"chat_data,omitempty"`
	Caption               string                  `json:"caption,omitempty"`
	ParseMode             models.ParseMode        `json:"parse_mode,omitempty"`
	MessageEffectID       string                  `json:"message_effect_id,omitempty"`
	CaptionEntities       []models.MessageEntity  `json:"caption_entities,omitempty"`
	MessageThreadID       int                     `json:"message_thread_id,omitempty"`
	Width                 int                     `json:"width,omitempty"`
	Height                int                     `json:"height,omitempty"`
	ShowCaptionAboveMedia bool                    `json:"show_caption_above_media,omitempty"`
	AllowQueries          bool                    `json:"allow_queries,omitempty"`
	IsShared              bool                    `json:"is_shared,omitempty"`
	DisableNotification   bool                    `json:"disable_notification,omitempty"`
	ProtectContent        bool                    `json:"protect_content,omitempty"`
	AllowPaidBroadcast    bool                    `json:"allow_paid_broadcast,omitempty"`
}

// SendSharedWidgetParams https://core.telegram.org/bots/api#sendsharedwidget
type SendSharedWidgetParams struct {
	ChatID                any                     `json:"chat_id"`
	ReplyMarkup           models.ReplyMarkup      `json:"reply_markup,omitempty"`
	ReplyParameters       *models.ReplyParameters `json:"reply_parameters,omitempty"`
	WidgetID              string                  `json:"widget_id"`
	ChatData              string                  `json:"chat_data,omitempty"`
	Caption               string                  `json:"caption,omitempty"`
	ParseMode             models.ParseMode        `json:"parse_mode,omitempty"`
	MessageEffectID       string                  `json:"message_effect_id,omitempty"`
	CaptionEntities       []models.MessageEntity  `json:"caption_entities,omitempty"`
	MessageThreadID       int                     `json:"message_thread_id,omitempty"`
	ShowCaptionAboveMedia bool                    `json:"show_caption_above_media,omitempty"`
	DisableNotification   bool                    `json:"disable_notification,omitempty"`
	ProtectContent        bool                    `json:"protect_content,omitempty"`
	AllowPaidBroadcast    bool                    `json:"allow_paid_broadcast,omitempty"`
}

// SendPaidMediaParams https://core.telegram.org/bots/api#sendpaidmedia
type SendPaidMediaParams struct {
	ChatID                  any                             `json:"chat_id"`
	ReplyMarkup             models.ReplyMarkup              `json:"reply_markup,omitempty"`
	SuggestedPostParameters *models.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	ReplyParameters         *models.ReplyParameters         `json:"reply_parameters,omitempty"`
	BusinessConnectionID    string                          `json:"business_connection_id,omitempty"`
	Payload                 string                          `json:"payload,omitempty"`
	Caption                 string                          `json:"caption,omitempty"`
	ParseMode               models.ParseMode                `json:"parse_mode,omitempty"`
	Media                   []models.InputPaidMedia         `json:"media"`
	CaptionEntities         []models.MessageEntity          `json:"caption_entities,omitempty"`
	StarCount               int                             `json:"star_count"`
	MessageThreadID         int                             `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID   int                             `json:"direct_messages_topic_id,omitempty"`
	ShowCaptionAboveMedia   bool                            `json:"show_caption_above_media,omitempty"`
	DisableNotification     bool                            `json:"disable_notification,omitempty"`
	ProtectContent          bool                            `json:"protect_content,omitempty"`
	AllowPaidBroadcast      bool                            `json:"allow_paid_broadcast,omitempty"`
}

// SendMediaGroupParams https://core.telegram.org/bots/api#sendmediagroup
type SendMediaGroupParams struct {
	ChatID                any                     `json:"chat_id"`
	ReplyParameters       *models.ReplyParameters `json:"reply_parameters,omitempty"`
	BusinessConnectionID  string                  `json:"business_connection_id,omitempty"`
	MessageEffectID       string                  `json:"message_effect_id,omitempty"`
	Media                 []models.InputMedia     `json:"media"`
	MessageThreadID       int                     `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID int                     `json:"direct_messages_topic_id,omitempty"`
	DisableNotification   bool                    `json:"disable_notification,omitempty"`
	ProtectContent        bool                    `json:"protect_content,omitempty"`
	AllowPaidBroadcast    bool                    `json:"allow_paid_broadcast,omitempty"`
}

// SendLocationParams https://core.telegram.org/bots/api#sendlocation
type SendLocationParams struct {
	ChatID                     any                                `json:"chat_id,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	Latitude                   float64                            `json:"latitude"`
	Longitude                  float64                            `json:"longitude"`
	HorizontalAccuracy         float64                            `json:"horizontal_accuracy,omitempty"`
	LivePeriod                 int                                `json:"live_period,omitempty"`
	Heading                    int                                `json:"heading,omitempty"`
	ProximityAlertRadius       int                                `json:"proximity_alert_radius,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
}

type EditMessageLiveLocationParams struct {
	ChatID               any                `json:"chat_id,omitempty"`
	ReplyMarkup          models.ReplyMarkup `json:"reply_markup,omitempty"`
	BusinessConnectionID string             `json:"business_connection_id,omitempty"`
	InlineMessageID      string             `json:"inline_message_id,omitempty"`
	MessageID            int                `json:"message_id,omitempty"`
	Latitude             float64            `json:"latitude"`
	Longitude            float64            `json:"longitude"`
	LivePeriod           int                `json:"live_period,omitempty"`
	HorizontalAccuracy   float64            `json:"horizontal_accuracy,omitempty"`
	Heading              int                `json:"heading,omitempty"`
	ProximityAlertRadius int                `json:"proximity_alert_radius,omitempty"`
}

type StopMessageLiveLocationParams struct {
	ChatID               any                `json:"chat_id,omitempty"`
	ReplyMarkup          models.ReplyMarkup `json:"reply_markup,omitempty"`
	BusinessConnectionID string             `json:"business_connection_id,omitempty"`
	InlineMessageID      string             `json:"inline_message_id,omitempty"`
	MessageID            int                `json:"message_id,omitempty"`
}

// SendVenueParams https://core.telegram.org/bots/api#sendvenue
type SendVenueParams struct {
	ChatID                     any                                `json:"chat_id,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	Title                      string                             `json:"title"`
	Address                    string                             `json:"address"`
	FoursquareID               string                             `json:"foursquare_id,omitempty"`
	FoursquareType             string                             `json:"foursquare_type,omitempty"`
	GooglePlaceID              string                             `json:"google_place_id,omitempty"`
	GooglePlaceType            string                             `json:"google_place_type,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	Latitude                   float64                            `json:"latitude"`
	Longitude                  float64                            `json:"longitude"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
}

// SendContactParams https://core.telegram.org/bots/api#sendcontact
type SendContactParams struct {
	ChatID                     any                                `json:"chat_id,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	PhoneNumber                string                             `json:"phone_number"`
	FirstName                  string                             `json:"first_name"`
	LastName                   string                             `json:"last_name,omitempty"`
	VCard                      string                             `json:"vcard,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
}

// SendPollParams https://core.telegram.org/bots/api#sendpoll
type SendPollParams struct {
	ChatID                 any                      `json:"chat_id"`
	Media                  models.InputMedia        `json:"media,omitempty"`
	ExplanationMedia       models.InputMedia        `json:"explanation_media,omitempty"`
	ReplyMarkup            models.ReplyMarkup       `json:"reply_markup,omitempty"`
	IsAnonymous            *bool                    `json:"is_anonymous,omitempty"`
	ReplyParameters        *models.ReplyParameters  `json:"reply_parameters,omitempty"`
	BusinessConnectionID   string                   `json:"business_connection_id,omitempty"`
	Question               string                   `json:"question"`
	QuestionParseMode      models.ParseMode         `json:"question_parse_mode,omitempty"`
	Type                   string                   `json:"type,omitempty"`
	Explanation            string                   `json:"explanation,omitempty"`
	ExplanationParseMode   string                   `json:"explanation_parse_mode,omitempty"`
	Description            string                   `json:"description,omitempty"`
	DescriptionParseMode   models.ParseMode         `json:"description_parse_mode,omitempty"`
	MessageEffectID        string                   `json:"message_effect_id,omitempty"`
	QuestionEntities       []models.MessageEntity   `json:"question_entities,omitempty"`
	Options                []models.InputPollOption `json:"options"`
	CorrectOptionIDs       []int                    `json:"correct_option_ids,omitempty"`
	ExplanationEntities    []models.MessageEntity   `json:"explanation_entities,omitempty"`
	DescriptionEntities    []models.MessageEntity   `json:"description_entities,omitempty"`
	CountryCodes           []string                 `json:"country_codes,omitempty"`
	MessageThreadID        int                      `json:"message_thread_id,omitempty"`
	OpenPeriod             int                      `json:"open_period,omitempty"`
	CloseDate              int                      `json:"close_date,omitempty"`
	AllowsMultipleAnswers  bool                     `json:"allows_multiple_answers,omitempty"`
	MembersOnly            bool                     `json:"members_only,omitempty"`
	AllowsRevoting         bool                     `json:"allows_revoting,omitempty"`
	ShuffleOptions         bool                     `json:"shuffle_options,omitempty"`
	AllowAddingOptions     bool                     `json:"allow_adding_options,omitempty"`
	HideResultsUntilCloses bool                     `json:"hide_results_until_closes,omitempty"`
	IsClosed               bool                     `json:"is_closed,omitempty"`
	DisableNotification    bool                     `json:"disable_notification,omitempty"`
	ProtectContent         bool                     `json:"protect_content,omitempty"`
	AllowPaidBroadcast     bool                     `json:"allow_paid_broadcast,omitempty"`
}

// SendChecklistParams https://core.telegram.org/bots/api#sendchecklist
type SendChecklistParams struct {
	ChatID               any                     `json:"chat_id"`
	ReplyMarkup          models.ReplyMarkup      `json:"reply_markup,omitempty"`
	ReplyParameters      *models.ReplyParameters `json:"reply_parameters,omitempty"`
	BusinessConnectionID string                  `json:"business_connection_id,omitempty"`
	MessageEffectID      string                  `json:"message_effect_id,omitempty"`
	Checklist            models.InputChecklist   `json:"checklist"`
	DisableNotification  bool                    `json:"disable_notification,omitempty"`
	ProtectContent       bool                    `json:"protect_content,omitempty"`
}

// SendDiceParams https://core.telegram.org/bots/api#senddice
type SendDiceParams struct {
	ChatID                  any                             `json:"chat_id"`
	ReplyMarkup             models.ReplyMarkup              `json:"reply_markup,omitempty"`
	SuggestedPostParameters *models.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	ReplyParameters         *models.ReplyParameters         `json:"reply_parameters,omitempty"`
	BusinessConnectionID    string                          `json:"business_connection_id,omitempty"`
	Emoji                   string                          `json:"emoji,omitempty"`
	MessageEffectID         string                          `json:"message_effect_id,omitempty"`
	MessageThreadID         int                             `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID   int                             `json:"direct_messages_topic_id,omitempty"`
	DisableNotification     bool                            `json:"disable_notification,omitempty"`
	ProtectContent          bool                            `json:"protect_content,omitempty"`
	AllowPaidBroadcast      bool                            `json:"allow_paid_broadcast,omitempty"`
}

type SendChatActionParams struct {
	ChatID               any               `json:"chat_id"`
	BusinessConnectionID string            `json:"business_connection_id,omitempty"`
	Action               models.ChatAction `json:"action"`
	MessageThreadID      int               `json:"message_thread_id,omitempty"`
}

// SetMessageReactionParams https://core.telegram.org/bots/api#setmessagereaction
type SetMessageReactionParams struct {
	ChatID    any                   `json:"chat_id"`
	IsBig     *bool                 `json:"is_big,omitempty"`
	Reaction  []models.ReactionType `json:"reaction,omitempty"`
	MessageID int                   `json:"message_id"`
}

type GetUserProfilePhotosParams struct {
	UserID int64 `json:"user_id"`
	Offset int   `json:"offset,omitempty"`
	Limit  int   `json:"limit,omitempty"`
}

// SetUserEmojiStatusParams https://core.telegram.org/bots/api#setuseremojistatus
type SetUserEmojiStatusParams struct {
	EmojiStatusCustomEmojiID  string `json:"emoji_status_custom_emoji_id,omitempty"`
	UserID                    int64  `json:"user_id"`
	EmojiStatusExpirationDate int    `json:"emoji_status_expiration_date,omitempty"`
}

type GetFileParams struct {
	FileID string `json:"file_id"`
}

type BanChatMemberParams struct {
	ChatID         any   `json:"chat_id"`
	UserID         int64 `json:"user_id"`
	UntilDate      int   `json:"until_date,omitempty"`
	RevokeMessages bool  `json:"revoke_messages,omitempty"`
}

type UnbanChatMemberParams struct {
	ChatID       any   `json:"chat_id"`
	UserID       int64 `json:"user_id"`
	OnlyIfBanned bool  `json:"only_if_banned,omitempty"`
}

type RestrictChatMemberParams struct {
	ChatID                        any                     `json:"chat_id"`
	Permissions                   *models.ChatPermissions `json:"permissions,omitempty"`
	UserID                        int64                   `json:"user_id"`
	UntilDate                     int                     `json:"until_date,omitempty"`
	UseIndependentChatPermissions bool                    `json:"use_independent_chat_permissions,omitempty"`
}

type PromoteChatMemberParams struct {
	ChatID                  any   `json:"chat_id" rules:"required,chat_id"`
	UserID                  int64 `json:"user_id" rules:"required"`
	IsAnonymous             bool  `json:"is_anonymous,omitempty"`
	CanManageChat           bool  `json:"can_manage_chat,omitempty"`
	CanDeleteMessages       bool  `json:"can_delete_messages,omitempty"`
	CanManageVideoChats     bool  `json:"can_manage_video_chats,omitempty"`
	CanRestrictMembers      bool  `json:"can_restrict_members,omitempty"`
	CanPromoteMembers       bool  `json:"can_promote_members,omitempty"`
	CanChangeInfo           bool  `json:"can_change_info,omitempty"`
	CanInviteUsers          bool  `json:"can_invite_users,omitempty"`
	CanPostMessages         bool  `json:"can_post_messages,omitempty"`
	CanEditMessages         bool  `json:"can_edit_messages,omitempty"`
	CanPinMessages          bool  `json:"can_pin_messages,omitempty"`
	CanPostStories          bool  `json:"can_post_stories,omitempty"`
	CanEditStories          bool  `json:"can_edit_stories,omitempty"`
	CanDeleteStories        bool  `json:"can_delete_stories,omitempty"`
	CanManageTopics         bool  `json:"can_manage_topics,omitempty"`
	CanManageDirectMessages bool  `json:"can_manage_direct_messages,omitempty"`
	CanManageTags           bool  `json:"can_manage_tags,omitempty"`
	CanSendWelcomeMessages  bool  `json:"can_send_welcome_messages,omitempty"`
}

type SetChatAdministratorCustomTitleParams struct {
	ChatID      any    `json:"chat_id"`
	CustomTitle string `json:"custom_title"`
	UserID      int64  `json:"user_id"`
}

type BanChatSenderChatParams struct {
	ChatID       any   `json:"chat_id"`
	SenderChatID int64 `json:"sender_chat_id"`
}

type UnbanChatSenderChatParams struct {
	ChatID       any   `json:"chat_id"`
	SenderChatID int64 `json:"sender_chat_id"`
}

type SetChatPermissionsParams struct {
	ChatID                        any                    `json:"chat_id"`
	Permissions                   models.ChatPermissions `json:"permissions"`
	UseIndependentChatPermissions bool                   `json:"use_independent_chat_permissions,omitempty"`
}

type ExportChatInviteLinkParams struct {
	ChatID any `json:"chat_id"`
}

type CreateChatInviteLinkParams struct {
	ChatID             any    `json:"chat_id"`
	Name               string `json:"name,omitempty"`
	ExpireDate         int    `json:"expire_date,omitempty"`
	MemberLimit        int    `json:"member_limit,omitempty"`
	CreatesJoinRequest bool   `json:"creates_join_request,omitempty"`
}

type EditChatInviteLinkParams struct {
	ChatID             any    `json:"chat_id"`
	InviteLink         string `json:"invite_link"`
	Name               string `json:"name,omitempty"`
	ExpireDate         int    `json:"expire_date,omitempty"`
	MemberLimit        int    `json:"member_limit,omitempty"`
	CreatesJoinRequest bool   `json:"creates_join_request,omitempty"`
}

type CreateChatSubscriptionInviteLinkParams struct {
	ChatID             any    `json:"chat_id"`
	Name               string `json:"name,omitempty"`
	SubscriptionPeriod int    `json:"subscription_period"`
	SubscriptionPrice  int    `json:"subscription_price"`
}

type EditChatSubscriptionInviteLinkParams struct {
	ChatID     any    `json:"chat_id"`
	InviteLink string `json:"invite_link"`
	Name       string `json:"name,omitempty"`
}

type RevokeChatInviteLinkParams struct {
	ChatID     any    `json:"chat_id"`
	InviteLink string `json:"invite_link"`
}

type ApproveChatJoinRequestParams struct {
	ChatID any   `json:"chat_id"`
	UserID int64 `json:"user_id"`
}

type DeclineChatJoinRequestParams struct {
	ChatID any   `json:"chat_id"`
	UserID int64 `json:"user_id"`
}

type AnswerChatJoinRequestQueryParams struct {
	ChatJoinRequestQueryID string                            `json:"chat_join_request_query_id"`
	Result                 models.ChatJoinRequestQueryResult `json:"result"`
}

type SendChatJoinRequestWebAppParams struct {
	ChatJoinRequestQueryID string `json:"chat_join_request_query_id"`
	WebAppURL              string `json:"web_app_url"`
}

type SetChatPhotoParams struct {
	ChatID any              `json:"chat_id"`
	Photo  models.InputFile `json:"photo"`
}

type DeleteChatPhotoParams struct {
	ChatID any `json:"chat_id"`
}

type SetChatTitleParams struct {
	ChatID any    `json:"chat_id"`
	Title  string `json:"title"`
}

type SetChatDescriptionParams struct {
	ChatID      any    `json:"chat_id"`
	Description string `json:"description"`
}

type PinChatMessageParams struct {
	ChatID              any  `json:"chat_id"`
	MessageID           int  `json:"message_id"`
	DisableNotification bool `json:"disable_notification,omitempty"`
}

type UnpinChatMessageParams struct {
	ChatID    any `json:"chat_id"`
	MessageID int `json:"message_id,omitempty"`
}

type UnpinAllChatMessagesParams struct {
	ChatID any `json:"chat_id"`
}

type LeaveChatParams struct {
	ChatID any `json:"chat_id"`
}

type GetChatParams struct {
	ChatID any `json:"chat_id"`
}

type GetChatAdministratorsParams struct {
	ChatID     any   `json:"chat_id"`
	ReturnBots *bool `json:"return_bots,omitempty"`
}

type GetChatMemberCountParams struct {
	ChatID any `json:"chat_id"`
}

type GetChatMemberParams struct {
	ChatID any   `json:"chat_id"`
	UserID int64 `json:"user_id"`
}

type SetChatStickerSetParams struct {
	ChatID         any    `json:"chat_id"`
	StickerSetName string `json:"sticker_set_name"`
}

type CreateForumTopicParams struct {
	ChatID            any    `json:"chat_id"`
	Name              string `json:"name"`
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
	IconColor         int    `json:"icon_color,omitempty"`
}

type EditForumTopicParams struct {
	ChatID            any    `json:"chat_id"`
	Name              string `json:"name,omitempty"`
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
	MessageThreadID   int    `json:"message_thread_id"`
}

type CloseForumTopicParams struct {
	ChatID          any `json:"chat_id"`
	MessageThreadID int `json:"message_thread_id"`
}

type ReopenForumTopicParams struct {
	ChatID          any `json:"chat_id"`
	MessageThreadID int `json:"message_thread_id"`
}

type DeleteForumTopicParams struct {
	ChatID          any `json:"chat_id"`
	MessageThreadID int `json:"message_thread_id"`
}

type UnpinAllForumTopicMessagesParams struct {
	ChatID          any `json:"chat_id"`
	MessageThreadID int `json:"message_thread_id"`
}

type EditGeneralForumTopicParams struct {
	ChatID any    `json:"chat_id"`
	Name   string `json:"name"`
}

type CloseGeneralForumTopicParams struct {
	ChatID any `json:"chat_id"`
}

type ReopenGeneralForumTopicParams struct {
	ChatID any `json:"chat_id"`
}

type HideGeneralForumTopicParams struct {
	ChatID any `json:"chat_id"`
}

type UnhideGeneralForumTopicParams struct {
	ChatID any `json:"chat_id"`
}

type UnpinAllGeneralForumTopicMessagesParams struct {
	ChatID any `json:"chat_id"`
}

type DeleteChatStickerSetParams struct {
	ChatID         any    `json:"chat_id"`
	StickerSetName string `json:"sticker_set_name"`
}

type AnswerCallbackQueryParams struct {
	CallbackQueryID string `json:"callback_query_id"`
	Text            string `json:"text,omitempty"`
	URL             string `json:"url,omitempty"`
	CacheTime       int    `json:"cache_time,omitempty"`
	ShowAlert       bool   `json:"show_alert,omitempty"`
}

// AnswerWidgetQueryParams https://core.telegram.org/bots/api#answerwidgetquery
type AnswerWidgetQueryParams struct {
	WidgetQueryID string `json:"widget_query_id"`
	Data          string `json:"data,omitempty"`
}

// GetUserChatBoostsParams https://core.telegram.org/bots/api#getuserchatboosts
type GetUserChatBoostsParams struct {
	ChatID any `json:"chat_id"`
	UserID int `json:"user_id"`
}

// GetBusinessConnectionParams https://core.telegram.org/bots/api#getbusinessconnection
type GetBusinessConnectionParams struct {
	BusinessConnectionID any `json:"business_connection_id"`
}

// CallbackQueryMode is how the bot receives callback queries from buttons
// in messages it sent.
// https://core.telegram.org/bots/api#setmysettings
type CallbackQueryMode string

const (
	CallbackQueryModeDefault CallbackQueryMode = "default"
	CallbackQueryModeAuto    CallbackQueryMode = "auto"
	CallbackQueryModeInline  CallbackQueryMode = "inline"
)

// SetMySettingsParams https://core.telegram.org/bots/api#setmysettings
type SetMySettingsParams struct {
	SupportsInlineQueries          *bool             `json:"supports_inline_queries,omitempty"`
	InlineQueryPlaceholder         *string           `json:"inline_query_placeholder,omitempty"`
	NeedsInlineQueryLocation       *bool             `json:"needs_inline_query_location,omitempty"`
	InlineFeedbackShareDenominator *int              `json:"inline_feedback_share_denominator,omitempty"`
	CanJoinGroups                  *bool             `json:"can_join_groups,omitempty"`
	CanReadAllGroupMessages        *bool             `json:"can_read_all_group_messages,omitempty"`
	CanConnectToBusiness           *bool             `json:"can_connect_to_business,omitempty"`
	CanManageBots                  *bool             `json:"can_manage_bots,omitempty"`
	SupportsGuestQueries           *bool             `json:"supports_guest_queries,omitempty"`
	SupportsJoinRequestQueries     *bool             `json:"supports_join_request_queries,omitempty"`
	HasTopicsEnabled               *bool             `json:"has_topics_enabled,omitempty"`
	AllowsUsersToCreateTopics      *bool             `json:"allows_users_to_create_topics,omitempty"`
	HasTopicSidebar                *bool             `json:"has_topic_sidebar,omitempty"`
	CanCommunicateWithBots         *bool             `json:"can_communicate_with_bots,omitempty"`
	CallbackQueryMode              CallbackQueryMode `json:"callback_query_mode,omitempty"`
}

type SetMyCommandsParams struct {
	Scope        models.BotCommandScope `json:"scope,omitempty"`
	LanguageCode string                 `json:"language_code,omitempty"`
	Commands     []models.BotCommand    `json:"commands"`
}

type DeleteMyCommandsParams struct {
	Scope        models.BotCommandScope `json:"scope,omitempty"`
	LanguageCode string                 `json:"language_code,omitempty"`
}

type GetMyCommandsParams struct {
	Scope        models.BotCommandScope `json:"scope,omitempty"`
	LanguageCode string                 `json:"language_code,omitempty"`
}

type SetMyNameParams struct {
	Name         string `json:"name,omitempty"`
	LanguageCode string `json:"language_code,omitempty"`
}

type GetMyNameParams struct {
	LanguageCode string `json:"language_code,omitempty"`
}

type SetMyDescriptionParams struct {
	Description  string `json:"description,omitempty"`
	LanguageCode string `json:"language_code,omitempty"`
}

type GetMyDescriptionParams struct {
	LanguageCode string `json:"language_code,omitempty"`
}

type SetMyShortDescriptionParams struct {
	ShortDescription string `json:"short_description,omitempty"`
	LanguageCode     string `json:"language_code,omitempty"`
}

type GetMyShortDescriptionParams struct {
	LanguageCode string `json:"language_code,omitempty"`
}

type SetChatMenuButtonParams struct {
	ChatID     any                    `json:"chat_id,omitempty"`
	MenuButton models.InputMenuButton `json:"menu_button"`
}

type GetChatMenuButtonParams struct {
	ChatID any `json:"chat_id"`
}

type SetMyDefaultAdministratorRightsParams struct {
	Rights      *models.ChatAdministratorRights `json:"rights,omitempty"`
	ForChannels bool                            `json:"for_channels,omitempty"`
}

type GetMyDefaultAdministratorRightsParams struct {
	ForChannels bool `json:"for_channels,omitempty"`
}

// EditMessageTextParams https://core.telegram.org/bots/api#editmessagetext
type EditMessageTextParams struct {
	ChatID               any                        `json:"chat_id,omitempty"`
	ReplyMarkup          models.ReplyMarkup         `json:"reply_markup,omitempty"`
	LinkPreviewOptions   *models.LinkPreviewOptions `json:"link_preview_options,omitempty"`
	RichMessage          *models.InputRichMessage   `json:"rich_message,omitempty"`
	BusinessConnectionID string                     `json:"business_connection_id,omitempty"`
	InlineMessageID      string                     `json:"inline_message_id,omitempty"`
	Text                 string                     `json:"text"`
	ParseMode            models.ParseMode           `json:"parse_mode,omitempty"`
	Entities             []models.MessageEntity     `json:"entities,omitempty"`
	MessageID            int                        `json:"message_id,omitempty"`
}

type EditMessageCaptionParams struct {
	ChatID                any                    `json:"chat_id,omitempty"`
	ReplyMarkup           models.ReplyMarkup     `json:"reply_markup,omitempty"`
	BusinessConnectionID  string                 `json:"business_connection_id,omitempty"`
	InlineMessageID       string                 `json:"inline_message_id,omitempty"`
	Caption               string                 `json:"caption,omitempty"`
	ParseMode             models.ParseMode       `json:"parse_mode,omitempty"`
	CaptionEntities       []models.MessageEntity `json:"caption_entities,omitempty"`
	MessageID             int                    `json:"message_id,omitempty"`
	ShowCaptionAboveMedia bool                   `json:"show_caption_above_media,omitempty"`
	DisableWebPagePreview bool                   `json:"disable_web_page_preview,omitempty"`
}

type EditMessageMediaParams struct {
	ChatID               any                `json:"chat_id,omitempty"`
	Media                models.InputMedia  `json:"media"`
	ReplyMarkup          models.ReplyMarkup `json:"reply_markup,omitempty"`
	BusinessConnectionID string             `json:"business_connection_id,omitempty"`
	InlineMessageID      string             `json:"inline_message_id,omitempty"`
	MessageID            int                `json:"message_id,omitempty"`
}

// EditMessageChecklistParams https://core.telegram.org/bots/api#editmessagechecklist
type EditMessageChecklistParams struct {
	ReplyMarkup          models.ReplyMarkup    `json:"reply_markup,omitempty"`
	BusinessConnectionID string                `json:"business_connection_id,omitempty"`
	Checklist            models.InputChecklist `json:"checklist"`
	ChatID               int64                 `json:"chat_id,omitempty"`
	MessageID            int                   `json:"message_id,omitempty"`
}

type EditMessageReplyMarkupParams struct {
	ChatID               any                `json:"chat_id,omitempty"`
	ReplyMarkup          models.ReplyMarkup `json:"reply_markup,omitempty"`
	BusinessConnectionID string             `json:"business_connection_id,omitempty"`
	InlineMessageID      string             `json:"inline_message_id,omitempty"`
	MessageID            int                `json:"message_id,omitempty"`
}

// EditMessageWidgetDataParams https://core.telegram.org/bots/api#editmessagewidgetdata
type EditMessageWidgetDataParams struct {
	ChatID          any     `json:"chat_id,omitempty"`
	PublicData      *string `json:"public_data,omitempty"`
	ChatData        *string `json:"chat_data,omitempty"`
	InlineMessageID string  `json:"inline_message_id,omitempty"`
	MessageID       int     `json:"message_id,omitempty"`
}

// EditSharedWidgetDataParams https://core.telegram.org/bots/api#editsharedwidgetdata
type EditSharedWidgetDataParams struct {
	WidgetID   string `json:"widget_id"`
	PublicData string `json:"public_data"`
	CacheTime  int    `json:"cache_time,omitempty"`
}

type StopPollParams struct {
	ChatID               any                `json:"chat_id"`
	ReplyMarkup          models.ReplyMarkup `json:"reply_markup,omitempty"`
	BusinessConnectionID string             `json:"business_connection_id,omitempty"`
	MessageID            int                `json:"message_id"`
}

// ApproveSuggestedPostParams https://core.telegram.org/bots/api#approvesuggestedpost
type ApproveSuggestedPostParams struct {
	ChatID    int64 `json:"chat_id"`
	MessageID int   `json:"message_id"`
	SendDate  int   `json:"send_date,omitempty"`
}

// DeclineSuggestedPostParams https://core.telegram.org/bots/api#declinesuggestedpost
type DeclineSuggestedPostParams struct {
	Comment   string `json:"comment,omitempty"`
	ChatID    int64  `json:"chat_id"`
	MessageID int    `json:"message_id"`
}

// DeleteMessageParams https://core.telegram.org/bots/api#deletemessage
type DeleteMessageParams struct {
	ChatID    any `json:"chat_id"`
	MessageID int `json:"message_id"`
}

// DeleteMessagesParams https://core.telegram.org/bots/api#deletemessages
type DeleteMessagesParams struct {
	ChatID     any   `json:"chat_id"`
	MessageIDs []int `json:"message_ids"`
}

// EditEphemeralMessageTextParams https://core.telegram.org/bots/api#editephemeralmessagetext
type EditEphemeralMessageTextParams struct {
	ChatID             any                          `json:"chat_id"`
	RichMessage        *models.InputRichMessage     `json:"rich_message,omitempty"`
	LinkPreviewOptions *models.LinkPreviewOptions   `json:"link_preview_options,omitempty"`
	ReplyMarkup        *models.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	Text               string                       `json:"text,omitempty"`
	ParseMode          models.ParseMode             `json:"parse_mode,omitempty"`
	Entities           []models.MessageEntity       `json:"entities,omitempty"`
	ReceiverUserID     int64                        `json:"receiver_user_id"`
	EphemeralMessageID int                          `json:"ephemeral_message_id"`
}

// EditEphemeralMessageMediaParams https://core.telegram.org/bots/api#editephemeralmessagemedia
type EditEphemeralMessageMediaParams struct {
	ChatID             any                          `json:"chat_id"`
	Media              models.InputMedia            `json:"media"`
	ReplyMarkup        *models.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ReceiverUserID     int64                        `json:"receiver_user_id"`
	EphemeralMessageID int                          `json:"ephemeral_message_id"`
}

// EditEphemeralMessageCaptionParams https://core.telegram.org/bots/api#editephemeralmessagecaption
type EditEphemeralMessageCaptionParams struct {
	ChatID                any                          `json:"chat_id"`
	ReplyMarkup           *models.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	Caption               string                       `json:"caption,omitempty"`
	ParseMode             models.ParseMode             `json:"parse_mode,omitempty"`
	CaptionEntities       []models.MessageEntity       `json:"caption_entities,omitempty"`
	ReceiverUserID        int64                        `json:"receiver_user_id"`
	EphemeralMessageID    int                          `json:"ephemeral_message_id"`
	ShowCaptionAboveMedia bool                         `json:"show_caption_above_media,omitempty"`
}

// EditEphemeralMessageReplyMarkupParams https://core.telegram.org/bots/api#editephemeralmessagereplymarkup
type EditEphemeralMessageReplyMarkupParams struct {
	ChatID             any                          `json:"chat_id"`
	ReplyMarkup        *models.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ReceiverUserID     int64                        `json:"receiver_user_id"`
	EphemeralMessageID int                          `json:"ephemeral_message_id"`
}

// DeleteEphemeralMessageParams https://core.telegram.org/bots/api#deleteephemeralmessage
type DeleteEphemeralMessageParams struct {
	ChatID             any   `json:"chat_id"`
	ReceiverUserID     int64 `json:"receiver_user_id"`
	EphemeralMessageID int   `json:"ephemeral_message_id"`
}

// SendStickerParams https://core.telegram.org/bots/api#sendsticker
type SendStickerParams struct {
	ChatID                     any                                `json:"chat_id,omitempty"`
	Sticker                    models.InputFile                   `json:"sticker"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	Emoji                      string                             `json:"emoji,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
}

type GetStickerSetParams struct {
	Name string `json:"name"`
}

type GetCustomEmojiStickersParams struct {
	CustomEmojiIDs []string `json:"custom_emoji_ids"`
}

type UploadStickerFileParams struct {
	Sticker       models.InputFile `json:"sticker"`
	StickerFormat string           `json:"sticker_format"`
	UserID        int64            `json:"user_id"`
}

type CreateNewStickerSetParams struct {
	Name            string                `json:"name"`
	Title           string                `json:"title"`
	StickerType     string                `json:"sticker_type,omitempty"`
	Stickers        []models.InputSticker `json:"stickers"`
	UserID          int64                 `json:"user_id"`
	NeedsRepainting bool                  `json:"needs_repainting,omitempty"`
}

type AddStickerToSetParams struct {
	Sticker models.InputSticker `json:"sticker"`
	Name    string              `json:"name"`
	UserID  int64               `json:"user_id"`
}

type SetStickerPositionInSetParams struct {
	Sticker  string `json:"sticker"`
	Position int    `json:"position"`
}

type DeleteStickerFromSetParams struct {
	Sticker string `json:"sticker"`
}

type ReplaceStickerInSetParams struct {
	Sticker    models.InputSticker `json:"sticker"`
	Name       string              `json:"name"`
	OldSticker string              `json:"old_sticker"`
	UserID     int64               `json:"user_id"`
}

type SetStickerEmojiListParams struct {
	Sticker   string   `json:"sticker"`
	EmojiList []string `json:"emoji_list"`
}

type SetStickerKeywordsParams struct {
	Sticker  string   `json:"sticker"`
	Keywords []string `json:"keywords"`
}

type SetStickerMaskPositionParams struct {
	Sticker      string              `json:"sticker"`
	MaskPosition models.MaskPosition `json:"mask_position"`
}

type SetStickerSetTitleParams struct {
	Name  string `json:"name"`
	Title string `json:"title"`
}

type SetStickerSetThumbnailParams struct {
	Thumbnail models.InputFile `json:"thumbnail,omitempty"`
	Name      string           `json:"name"`
	Format    string           `json:"format"`
	UserID    int64            `json:"user_id"`
}

type SetCustomEmojiStickerSetThumbnailParams struct {
	Name          string `json:"name"`
	CustomEmojiID string `json:"custom_emoji_id,omitempty"`
}

type DeleteStickerSetParams struct {
	Name string `json:"name"`
}

type AnswerInlineQueryParams struct {
	Button        *models.InlineQueryResultsButton `json:"button,omitempty"`
	InlineQueryID string                           `json:"inline_query_id"`
	NextOffset    string                           `json:"next_offset,omitempty"`
	Results       []models.InlineQueryResult       `json:"results"`
	CacheTime     int                              `json:"cache_time,omitempty"`
	IsPersonal    bool                             `json:"is_personal,omitempty"`
	DisableCache  bool                             `json:"-"`
}

func (p AnswerInlineQueryParams) MarshalJSON() ([]byte, error) {
	type alias AnswerInlineQueryParams
	data, err := json.Marshal(alias(p))
	if err != nil || !p.DisableCache {
		return data, err
	}

	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		return nil, err
	}

	obj["cache_time"] = json.RawMessage("0")
	return json.Marshal(obj)
}

type AnswerWebAppQueryParams struct {
	Result        models.InlineQueryResult `json:"result"`
	WebAppQueryID string                   `json:"web_app_query_id"`
}

// SavePreparedInlineMessageParams https://core.telegram.org/bots/api#savepreparedinlinemessage
type SavePreparedInlineMessageParams struct {
	Result            models.InlineQueryResult `json:"result"`
	UserID            int64                    `json:"user_id"`
	AllowUserChats    bool                     `json:"allow_user_chats,omitempty"`
	AllowBotChats     bool                     `json:"allow_bot_chats,omitempty"`
	AllowGroupChats   bool                     `json:"allow_group_chats,omitempty"`
	AllowChannelChats bool                     `json:"allow_channel_chats,omitempty"`
}

// SendInvoiceParams https://core.telegram.org/bots/api#sendinvoice
type SendInvoiceParams struct {
	ChatID                    any                             `json:"chat_id"`
	ReplyMarkup               models.ReplyMarkup              `json:"reply_markup,omitempty"`
	SuggestedPostParameters   *models.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	ReplyParameters           *models.ReplyParameters         `json:"reply_parameters,omitempty"`
	Title                     string                          `json:"title"`
	Description               string                          `json:"description"`
	Payload                   string                          `json:"payload"`
	ProviderToken             string                          `json:"provider_token,omitempty"`
	Currency                  string                          `json:"currency"`
	StartParameter            string                          `json:"start_parameter,omitempty"`
	ProviderData              string                          `json:"provider_data,omitempty"`
	PhotoURL                  string                          `json:"photo_url,omitempty"`
	MessageEffectID           string                          `json:"message_effect_id,omitempty"`
	Prices                    []models.LabeledPrice           `json:"prices"`
	SuggestedTipAmounts       []int                           `json:"suggested_tip_amounts,omitempty"`
	MessageThreadID           int                             `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID     int                             `json:"direct_messages_topic_id,omitempty"`
	MaxTipAmount              int                             `json:"max_tip_amount,omitempty"`
	PhotoSize                 int                             `json:"photo_size,omitempty"`
	PhotoWidth                int                             `json:"photo_width,omitempty"`
	PhotoHeight               int                             `json:"photo_height,omitempty"`
	NeedName                  bool                            `json:"need_name,omitempty"`
	NeedPhoneNumber           bool                            `json:"need_phone_number,omitempty"`
	NeedEmail                 bool                            `json:"need_email,omitempty"`
	NeedShippingAddress       bool                            `json:"need_shipping_address,omitempty"`
	SendPhoneNumberToProvider bool                            `json:"send_phone_number_to_provider,omitempty"`
	SendEmailToProvider       bool                            `json:"send_email_to_provider,omitempty"`
	IsFlexible                bool                            `json:"is_flexible,omitempty"`
	DisableNotification       bool                            `json:"disable_notification,omitempty"`
	ProtectContent            bool                            `json:"protect_content,omitempty"`
	AllowPaidBroadcast        bool                            `json:"allow_paid_broadcast,omitempty"`
}

type CreateInvoiceLinkParams struct {
	BusinessConnectionID      string                `json:"business_connection_id,omitempty"`
	Title                     string                `json:"title"`
	Description               string                `json:"description"`
	Payload                   string                `json:"payload"`
	ProviderToken             string                `json:"provider_token,omitempty"`
	Currency                  string                `json:"currency"`
	ProviderData              string                `json:"provider_data,omitempty"`
	PhotoURL                  string                `json:"photo_url,omitempty"`
	Prices                    []models.LabeledPrice `json:"prices"`
	SuggestedTipAmounts       []int                 `json:"suggested_tip_amounts,omitempty"`
	SubscriptionPeriod        int                   `json:"subscription_period,omitempty"`
	MaxTipAmount              int                   `json:"max_tip_amount,omitempty"`
	PhotoSize                 int                   `json:"photo_size,omitempty"`
	PhotoWidth                int                   `json:"photo_width,omitempty"`
	PhotoHeight               int                   `json:"photo_height,omitempty"`
	NeedName                  bool                  `json:"need_name,omitempty"`
	NeedPhoneNumber           bool                  `json:"need_phone_number,omitempty"`
	NeedEmail                 bool                  `json:"need_email,omitempty"`
	NeedShippingAddress       bool                  `json:"need_shipping_address,omitempty"`
	SendPhoneNumberToProvider bool                  `json:"send_phone_number_to_provider,omitempty"`
	SendEmailToProvider       bool                  `json:"send_email_to_provider,omitempty"`
	IsFlexible                bool                  `json:"is_flexible,omitempty"`
}

type AnswerShippingQueryParams struct {
	ShippingQueryID string                  `json:"shipping_query_id"`
	ErrorMessage    string                  `json:"error_message,omitempty"`
	ShippingOptions []models.ShippingOption `json:"shipping_options,omitempty"`
	OK              bool                    `json:"ok"`
}

type AnswerPreCheckoutQueryParams struct {
	PreCheckoutQueryID string `json:"pre_checkout_query_id"`
	ErrorMessage       string `json:"error_message,omitempty"`
	OK                 bool   `json:"ok"`
}

type GetStarTransactionsParams struct {
	Offset int `json:"offset,omitempty"`
	Limit  int `json:"limit,omitempty"`
}

type RefundStarPaymentParams struct {
	TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
	UserID                  int64  `json:"user_id"`
}

// EditUserStarSubscriptionParams https://core.telegram.org/bots/api#edituserstarsubscription
type EditUserStarSubscriptionParams struct {
	TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
	UserID                  int64  `json:"user_id"`
	IsCanceled              bool   `json:"is_canceled"`
}

type SetPassportDataErrorsParams struct {
	Errors []models.PassportElementError `json:"errors"`
	UserID int64                         `json:"user_id"`
}

// SendGameParams https://core.telegram.org/bots/api#sendgame
type SendGameParams struct {
	ChatID               any                     `json:"chat_id"`
	ReplyMarkup          models.ReplyMarkup      `json:"reply_markup,omitempty"`
	ReplyParameters      *models.ReplyParameters `json:"reply_parameters,omitempty"`
	BusinessConnectionID string                  `json:"business_connection_id,omitempty"`
	GameShorName         string                  `json:"game_short_name"`
	MessageEffectID      string                  `json:"message_effect_id,omitempty"`
	MessageThreadID      int                     `json:"message_thread_id,omitempty"`
	DisableNotification  bool                    `json:"disable_notification,omitempty"`
	ProtectContent       bool                    `json:"protect_content,omitempty"`
	AllowPaidBroadcast   bool                    `json:"allow_paid_broadcast,omitempty"`
}

type SetGameScoreParams struct {
	ChatID             any   `json:"chat_id,omitempty"`
	UserID             int64 `json:"user_id"`
	Score              int   `json:"score"`
	MessageID          int   `json:"message_id,omitempty"`
	InlineMessageID    int   `json:"inline_message_id,omitempty"`
	Force              bool  `json:"force,omitempty"`
	DisableEditMessage bool  `json:"disable_edit_message,omitempty"`
}

type GetGameHighScoresParams struct {
	ChatID          any   `json:"chat_id,omitempty"`
	UserID          int64 `json:"user_id"`
	MessageID       int   `json:"message_id,omitempty"`
	InlineMessageID int   `json:"inline_message_id,omitempty"`
}

// SendGiftParams https://core.telegram.org/bots/api#sendgift
type SendGiftParams struct {
	ChatID        any                    `json:"chat_id,omitempty"`
	GiftID        string                 `json:"gift_id"`
	Text          string                 `json:"text,omitempty"`
	TextParseMode models.ParseMode       `json:"text_parse_mode,omitempty"`
	TextEntities  []models.MessageEntity `json:"text_entities,omitempty"`
	UserID        int64                  `json:"user_id"`
	PayForUpgrade bool                   `json:"pay_for_upgrade,omitempty"`
}

// VerifyUserParams https://core.telegram.org/bots/api#verifyuser
type VerifyUserParams struct {
	CustomDescription          string                 `json:"custom_description,omitempty"`
	CustomDescriptionParseMode models.ParseMode       `json:"custom_description_parse_mode,omitempty"`
	CustomDescriptionEntities  []models.MessageEntity `json:"custom_description_entities,omitempty"`
	UserID                     int64                  `json:"user_id"`
}

// VerifyChatParams https://core.telegram.org/bots/api#verifychat
type VerifyChatParams struct {
	ChatID                     any                    `json:"chat_id"`
	CustomDescription          string                 `json:"custom_description,omitempty"`
	CustomDescriptionParseMode models.ParseMode       `json:"custom_description_parse_mode,omitempty"`
	CustomDescriptionEntities  []models.MessageEntity `json:"custom_description_entities,omitempty"`
}

// RemoveUserVerificationParams https://core.telegram.org/bots/api#removeuserverification
type RemoveUserVerificationParams struct {
	UserID int64 `json:"user_id"`
}

// RemoveChatVerificationParams https://core.telegram.org/bots/api#removechatverification
type RemoveChatVerificationParams struct {
	ChatID any `json:"chat_id"`
}

// ReadBusinessMessageParams https://core.telegram.org/bots/api#readbusinessmessage
type ReadBusinessMessageParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	ChatID               int64  `json:"chat_id"`
	MessageID            int    `json:"message_id"`
}

// DeleteBusinessMessagesParams https://core.telegram.org/bots/api#deletebusinessmessages
type DeleteBusinessMessagesParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	MessageIDs           []int  `json:"message_ids"`
}

// SetBusinessAccountNameParams https://core.telegram.org/bots/api#setbusinessaccountname
type SetBusinessAccountNameParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	FirstName            string `json:"first_name"`
	LastName             string `json:"last_name,omitempty"`
}

// SetBusinessAccountUsernameParams https://core.telegram.org/bots/api#setbusinessaccountusername
type SetBusinessAccountUsernameParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	Username             string `json:"username,omitempty"`
}

// SetBusinessAccountBioParams https://core.telegram.org/bots/api#setbusinessaccountbio
type SetBusinessAccountBioParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	Bio                  string `json:"bio,omitempty"`
}

// SetBusinessAccountProfilePhotoParams https://core.telegram.org/bots/api#setbusinessaccountprofilephoto
type SetBusinessAccountProfilePhotoParams struct {
	Photo                models.InputProfilePhoto `json:"photo"`
	BusinessConnectionID string                   `json:"business_connection_id"`
	IsPublic             bool                     `json:"is_public,omitempty"`
}

// RemoveBusinessAccountProfilePhotoParams https://core.telegram.org/bots/api#removebusinessaccountprofilephoto
type RemoveBusinessAccountProfilePhotoParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	IsPublic             bool   `json:"is_public,omitempty"`
}

// SetBusinessAccountGiftSettingsParams https://core.telegram.org/bots/api#setbusinessaccountgiftsettings
type SetBusinessAccountGiftSettingsParams struct {
	BusinessConnectionID string                   `json:"business_connection_id"`
	ShowGiftButton       bool                     `json:"show_gift_button"`
	AcceptedGiftTypes    models.AcceptedGiftTypes `json:"accepted_gift_types"`
}

// GetBusinessAccountStarBalanceParams https://core.telegram.org/bots/api#getbusinessaccountstarbalance
type GetBusinessAccountStarBalanceParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
}

// TransferBusinessAccountStarsParams https://core.telegram.org/bots/api#transferbusinessaccountstars
type TransferBusinessAccountStarsParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	StarCount            int    `json:"star_count"`
}

// GetBusinessAccountGiftsParams https://core.telegram.org/bots/api#getbusinessaccountgifts
type GetBusinessAccountGiftsParams struct {
	BusinessConnectionID        string `json:"business_connection_id"`
	Offset                      string `json:"offset,omitempty"`
	Limit                       int    `json:"limit,omitempty"`
	ExcludeUnsaved              bool   `json:"exclude_unsaved,omitempty"`
	ExcludeSaved                bool   `json:"exclude_saved,omitempty"`
	ExcludeUnlimited            bool   `json:"exclude_unlimited,omitempty"`
	ExcludeLimitedUpgradable    bool   `json:"exclude_limited_upgradable,omitempty"`
	ExcludeLimitedNonUpgradable bool   `json:"exclude_limited_non_upgradable,omitempty"`
	ExcludeUnique               bool   `json:"exclude_unique,omitempty"`
	ExcludeFromBlockchain       bool   `json:"exclude_from_blockchain,omitempty"`
	SortByPrice                 bool   `json:"sort_by_price,omitempty"`
}

// GetUniqueGiftParams https://core.telegram.org/bots/api#getuniquegift
type GetUniqueGiftParams struct {
	Name string `json:"name"`
}

// ConvertGiftToStarsParams https://core.telegram.org/bots/api#convertgifttostars
type ConvertGiftToStarsParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	OwnedGiftID          string `json:"owned_gift_id"`
}

// UpgradeGiftParams https://core.telegram.org/bots/api#upgradegift
type UpgradeGiftParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	OwnedGiftID          string `json:"owned_gift_id"`
	KeepOriginalDetails  bool   `json:"keep_original_details,omitempty"`
	StarCount            int    `json:"star_count,omitempty"`
}

// TransferGiftParams https://core.telegram.org/bots/api#transfergift
type TransferGiftParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	OwnedGiftID          string `json:"owned_gift_id"`
	NewOwnerChatID       int64  `json:"new_owner_chat_id"`
	StarCount            int    `json:"star_count"`
}

// DeleteBusinessAccountGiftParams https://core.telegram.org/bots/api#deletebusinessaccountgift
type DeleteBusinessAccountGiftParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	OwnedGiftID          string `json:"owned_gift_id"`
}

// PostStoryParams https://core.telegram.org/bots/api#poststory
type PostStoryParams struct {
	Content              models.InputStoryContent `json:"content"`
	BusinessConnectionID string                   `json:"business_connection_id"`
	Caption              string                   `json:"caption,omitempty"`
	ParseMode            models.ParseMode         `json:"parse_mode,omitempty"`
	CaptionEntities      []models.MessageEntity   `json:"caption_entities,omitempty"`
	Areas                []models.StoryArea       `json:"areas,omitempty"`
	ActivePeriod         int                      `json:"active_period"`
	PostToChatPage       bool                     `json:"post_to_chat_page,omitempty"`
	ProtectContent       bool                     `json:"protect_content,omitempty"`
}

// EditStoryParams https://core.telegram.org/bots/api#editstory
type EditStoryParams struct {
	Content              models.InputStoryContent `json:"content"`
	BusinessConnectionID string                   `json:"business_connection_id"`
	Caption              string                   `json:"caption,omitempty"`
	ParseMode            models.ParseMode         `json:"parse_mode,omitempty"`
	CaptionEntities      []models.MessageEntity   `json:"caption_entities,omitempty"`
	Areas                []models.StoryArea       `json:"areas,omitempty"`
	StoryID              int                      `json:"story_id"`
}

// DeleteStoryParams https://core.telegram.org/bots/api#deletestory
type DeleteStoryParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	StoryID              int    `json:"story_id"`
}

// GiftPremiumSubscriptionParams https://core.telegram.org/bots/api#giftpremiumsubscription
type GiftPremiumSubscriptionParams struct {
	Text          string                 `json:"text,omitempty"`
	TextParseMode string                 `json:"text_parse_mode,omitempty"`
	TextEntities  []models.MessageEntity `json:"text_entities,omitempty"`
	UserID        int64                  `json:"user_id"`
	MonthCount    int                    `json:"month_count"`
	StarCount     int                    `json:"star_count"`
}

// GetUserGiftsParams https://core.telegram.org/bots/api#getusergifts
type GetUserGiftsParams struct {
	Offset string `json:"offset,omitempty"`
	UserID int64  `json:"user_id"`
	Limit  int    `json:"limit,omitempty"`
}

// GetChatGiftsParams https://core.telegram.org/bots/api#getchatgifts
type GetChatGiftsParams struct {
	ChatID any    `json:"chat_id"`
	Offset string `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

// SendMessageDraftParams https://core.telegram.org/bots/api#sendmessagedraft
type SendMessageDraftParams struct {
	ChatID               any                    `json:"chat_id"`
	BusinessConnectionID string                 `json:"business_connection_id,omitempty"`
	DraftID              string                 `json:"draft_id"`
	Text                 string                 `json:"text"`
	ParseMode            models.ParseMode       `json:"parse_mode,omitempty"`
	Entities             []models.MessageEntity `json:"entities,omitempty"`
	MessageThreadID      int                    `json:"message_thread_id,omitempty"`
	CanStop              bool                   `json:"can_stop,omitempty"`
	KeepOnStop           bool                   `json:"keep_on_stop,omitempty"`
}

// SendRichMessageParams https://core.telegram.org/bots/api#sendrichmessage
type SendRichMessageParams struct {
	ChatID                     any                                `json:"chat_id,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	RichMessage                models.InputRichMessage            `json:"rich_message"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
}

// SendRichMessageDraftParams https://core.telegram.org/bots/api#sendrichmessagedraft
type SendRichMessageDraftParams struct {
	ChatID          any                     `json:"chat_id"`
	RichMessage     models.InputRichMessage `json:"rich_message"`
	MessageThreadID int                     `json:"message_thread_id,omitempty"`
	DraftID         int                     `json:"draft_id"`
	CanStop         bool                    `json:"can_stop,omitempty"`
	KeepOnStop      bool                    `json:"keep_on_stop,omitempty"`
}

// RepostStoryParams https://core.telegram.org/bots/api#repoststory
type RepostStoryParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	FromChatID           int64  `json:"from_chat_id"`
	FromStoryID          int    `json:"from_story_id"`
	ActivePeriod         int    `json:"active_period"`
	PostToChatPage       bool   `json:"post_to_chat_page,omitempty"`
	ProtectContent       bool   `json:"protect_content,omitempty"`
}

// SetMyProfilePhotoParams https://core.telegram.org/bots/api#setmyprofilephoto
type SetMyProfilePhotoParams struct {
	Photo models.InputProfilePhoto `json:"photo"`
}

// GetUserProfileAudiosParams https://core.telegram.org/bots/api#getuserprofileaudios
type GetUserProfileAudiosParams struct {
	UserID int64 `json:"user_id"`
	Offset int   `json:"offset,omitempty"`
	Limit  int   `json:"limit,omitempty"`
}

// SetChatMemberTagParams https://core.telegram.org/bots/api#setchatmembertag
type SetChatMemberTagParams struct {
	ChatID any    `json:"chat_id" rules:"required,chat_id"`
	Tag    string `json:"tag,omitempty"`
	UserID int64  `json:"user_id" rules:"required"`
}

type GetManagedBotTokenParams struct {
	UserID int64 `json:"user_id"`
}

type ReplaceManagedBotTokenParams struct {
	UserID int64 `json:"user_id"`
}

type SavePreparedKeyboardButtonParams struct {
	Button models.KeyboardButton `json:"button"`
	UserID int64                 `json:"user_id"`
}

type AnswerGuestQueryParams struct {
	Result       models.InlineQueryResult `json:"result"`
	GuestQueryID string                   `json:"guest_query_id"`
}

type DeleteAllMessageReactionsParams struct {
	ChatID      any   `json:"chat_id"`
	UserID      int64 `json:"user_id,omitempty"`
	ActorChatID int64 `json:"actor_chat_id,omitempty"`
}

type DeleteMessageReactionParams struct {
	ChatID      any   `json:"chat_id"`
	MessageID   int   `json:"message_id"`
	UserID      int64 `json:"user_id,omitempty"`
	ActorChatID int64 `json:"actor_chat_id,omitempty"`
}

type SendLivePhotoParams struct {
	ChatID                     any                                `json:"chat_id,omitempty"`
	LivePhoto                  models.InputFile                   `json:"live_photo"`
	Photo                      models.InputFile                   `json:"photo"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	Caption                    string                             `json:"caption,omitempty"`
	ParseMode                  models.ParseMode                   `json:"parse_mode,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	CaptionEntities            []models.MessageEntity             `json:"caption_entities,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	ShowCaptionAboveMedia      bool                               `json:"show_caption_above_media,omitempty"`
	HasSpoiler                 bool                               `json:"has_spoiler,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
}

type GetManagedBotAccessSettingsParams struct {
	UserID int64 `json:"user_id"`
}

type SetManagedBotAccessSettingsParams struct {
	AddedUserIDs       []int64 `json:"added_user_ids,omitempty"`
	UserID             int64   `json:"user_id"`
	IsAccessRestricted bool    `json:"is_access_restricted"`
}

type GetUserPersonalChatMessagesParams struct {
	UserID int64 `json:"user_id"`
	Limit  int   `json:"limit"`
}
