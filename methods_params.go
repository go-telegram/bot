package bot

import (
	"encoding/json"

	"github.com/go-telegram/bot/models"
)

type SetWebhookParams struct {
	URL                string           `json:"url"`
	Certificate        models.InputFile `json:"certificate,omitempty"`
	IPAddress          string           `json:"ip_address,omitempty"`
	MaxConnections     int              `json:"max_connections,omitempty"`
	AllowedUpdates     []string         `json:"allowed_updates,omitempty"`
	DropPendingUpdates bool             `json:"drop_pending_updates,omitempty"`
	SecretToken        string           `json:"secret_token,omitempty"`
}

type DeleteWebhookParams struct {
	DropPendingUpdates bool `json:"drop_pending_updates,omitempty"`
}

// SendMessageParams https://core.telegram.org/bots/api#sendmessage
type SendMessageParams struct {
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	ChatID                     any                                `json:"chat_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	Text                       string                             `json:"text"`
	ParseMode                  models.ParseMode                   `json:"parse_mode,omitempty"`
	Entities                   []models.MessageEntity             `json:"entities,omitempty"`
	LinkPreviewOptions         *models.LinkPreviewOptions         `json:"link_preview_options,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
}

// ForwardMessageParams https://core.telegram.org/bots/api#forwardmessage
type ForwardMessageParams struct {
	ChatID                  any                             `json:"chat_id"`
	MessageThreadID         int                             `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID   int                             `json:"direct_messages_topic_id,omitempty"`
	FromChatID              any                             `json:"from_chat_id"`
	VideoStartTimestamp     int                             `json:"video_start_timestamp,omitempty"`
	DisableNotification     bool                            `json:"disable_notification,omitempty"`
	ProtectContent          bool                            `json:"protect_content,omitempty"`
	SuggestedPostParameters *models.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	MessageEffectID         string                          `json:"message_effect_id,omitempty"`
	MessageID               int                             `json:"message_id"`
}

// ForwardMessagesParams https://core.telegram.org/bots/api#forwardmessages
type ForwardMessagesParams struct {
	ChatID                any   `json:"chat_id"`
	MessageThreadID       int   `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID int   `json:"direct_messages_topic_id,omitempty"`
	FromChatID            any   `json:"from_chat_id"`
	MessageIDs            []int `json:"message_ids"`
	DisableNotification   bool  `json:"disable_notification,omitempty"`
	ProtectContent        bool  `json:"protect_content,omitempty"`
}

// CopyMessageParams https://core.telegram.org/bots/api#copymessage
type CopyMessageParams struct {
	ChatID                  any                             `json:"chat_id"`
	MessageThreadID         int                             `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID   int                             `json:"direct_messages_topic_id,omitempty"`
	FromChatID              any                             `json:"from_chat_id"`
	MessageID               int                             `json:"message_id"`
	VideoStartTimestamp     int                             `json:"video_start_timestamp,omitempty"`
	Caption                 string                          `json:"caption,omitempty"`
	ParseMode               models.ParseMode                `json:"parse_mode,omitempty"`
	CaptionEntities         []models.MessageEntity          `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia   bool                            `json:"show_caption_above_media,omitempty"`
	DisableNotification     bool                            `json:"disable_notification,omitempty"`
	ProtectContent          bool                            `json:"protect_content,omitempty"`
	AllowPaidBroadcast      bool                            `json:"allow_paid_broadcast,omitempty"`
	SuggestedPostParameters *models.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	MessageEffectID         string                          `json:"message_effect_id,omitempty"`
	ReplyParameters         *models.ReplyParameters         `json:"reply_parameters,omitempty"`
	ReplyMarkup             models.ReplyMarkup              `json:"reply_markup,omitempty"`
}

// CopyMessagesParams https://core.telegram.org/bots/api#copymessages
type CopyMessagesParams struct {
	ChatID                any   `json:"chat_id"`
	MessageThreadID       int   `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID int   `json:"direct_messages_topic_id,omitempty"`
	FromChatID            any   `json:"from_chat_id"`
	MessageIDs            []int `json:"message_ids"`
	DisableNotification   bool  `json:"disable_notification,omitempty"`
	ProtectContent        bool  `json:"protect_content,omitempty"`
	RemoveCaption         bool  `json:"remove_caption,omitempty"`
}

// SendPhotoParams https://core.telegram.org/bots/api#sendphoto
type SendPhotoParams struct {
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	ChatID                     any                                `json:"chat_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	Photo                      models.InputFile                   `json:"photo"`
	Caption                    string                             `json:"caption,omitempty"`
	ParseMode                  models.ParseMode                   `json:"parse_mode,omitempty"`
	CaptionEntities            []models.MessageEntity             `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia      bool                               `json:"show_caption_above_media,omitempty"`
	HasSpoiler                 bool                               `json:"has_spoiler,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
}

// SendAudioParams https://core.telegram.org/bots/api#sendaudio
type SendAudioParams struct {
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	ChatID                     any                                `json:"chat_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	Audio                      models.InputFile                   `json:"audio"`
	Caption                    string                             `json:"caption,omitempty"`
	ParseMode                  models.ParseMode                   `json:"parse_mode,omitempty"`
	CaptionEntities            []models.MessageEntity             `json:"caption_entities,omitempty"`
	Duration                   int                                `json:"duration,omitempty"`
	Performer                  string                             `json:"performer,omitempty"`
	Title                      string                             `json:"title,omitempty"`
	Thumbnail                  models.InputFile                   `json:"thumbnail,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
}

// SendDocumentParams https://core.telegram.org/bots/api#senddocument
type SendDocumentParams struct {
	BusinessConnectionID        string                             `json:"business_connection_id,omitempty"`
	ChatID                      any                                `json:"chat_id,omitempty"`
	MessageThreadID             int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID       int                                `json:"direct_messages_topic_id,omitempty"`
	EphemeralMessageParameters  *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	Document                    models.InputFile                   `json:"document"`
	Thumbnail                   models.InputFile                   `json:"thumbnail,omitempty"`
	Caption                     string                             `json:"caption,omitempty"`
	ParseMode                   models.ParseMode                   `json:"parse_mode,omitempty"`
	CaptionEntities             []models.MessageEntity             `json:"caption_entities,omitempty"`
	DisableContentTypeDetection bool                               `json:"disable_content_type_detection,omitempty"`
	DisableNotification         bool                               `json:"disable_notification,omitempty"`
	ProtectContent              bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast          bool                               `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID             string                             `json:"message_effect_id,omitempty"`
	SuggestedPostParameters     *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters             *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	ReplyMarkup                 models.ReplyMarkup                 `json:"reply_markup,omitempty"`
}

// SendVideoParams https://core.telegram.org/bots/api#sendvideo
type SendVideoParams struct {
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	ChatID                     any                                `json:"chat_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	Video                      models.InputFile                   `json:"video"`
	Duration                   int                                `json:"duration,omitempty"`
	Width                      int                                `json:"width,omitempty"`
	Height                     int                                `json:"height,omitempty"`
	Thumbnail                  models.InputFile                   `json:"thumbnail,omitempty"`
	Cover                      models.InputFile                   `json:"cover,omitempty"`
	StartTimestamp             int                                `json:"start_timestamp,omitempty"`
	Caption                    string                             `json:"caption,omitempty"`
	ParseMode                  models.ParseMode                   `json:"parse_mode,omitempty"`
	CaptionEntities            []models.MessageEntity             `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia      bool                               `json:"show_caption_above_media,omitempty"`
	HasSpoiler                 bool                               `json:"has_spoiler,omitempty"`
	SupportsStreaming          bool                               `json:"supports_streaming,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
}

// SendAnimationParams https://core.telegram.org/bots/api#sendanimation
type SendAnimationParams struct {
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	ChatID                     any                                `json:"chat_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	Animation                  models.InputFile                   `json:"animation"`
	Duration                   int                                `json:"duration,omitempty"`
	Width                      int                                `json:"width,omitempty"`
	Height                     int                                `json:"height,omitempty"`
	Thumbnail                  models.InputFile                   `json:"thumbnail,omitempty"`
	Caption                    string                             `json:"caption,omitempty"`
	ParseMode                  models.ParseMode                   `json:"parse_mode,omitempty"`
	CaptionEntities            []models.MessageEntity             `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia      bool                               `json:"show_caption_above_media,omitempty"`
	HasSpoiler                 bool                               `json:"has_spoiler,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
}

// SendVoiceParams https://core.telegram.org/bots/api#sendvoice
type SendVoiceParams struct {
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	ChatID                     any                                `json:"chat_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	Voice                      models.InputFile                   `json:"voice"`
	Caption                    string                             `json:"caption,omitempty"`
	ParseMode                  models.ParseMode                   `json:"parse_mode,omitempty"`
	CaptionEntities            []models.MessageEntity             `json:"caption_entities,omitempty"`
	Duration                   int                                `json:"duration,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
}

// SendVideoNoteParams https://core.telegram.org/bots/api#sendvideonote
type SendVideoNoteParams struct {
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	ChatID                     any                                `json:"chat_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	VideoNote                  models.InputFile                   `json:"video_note"`
	Duration                   int                                `json:"duration,omitempty"`
	Length                     int                                `json:"length,omitempty"`
	Thumbnail                  models.InputFile                   `json:"thumbnail,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
}

// SendWidgetParams https://core.telegram.org/bots/api#sendwidget
type SendWidgetParams struct {
	ChatID                any                     `json:"chat_id"`
	MessageThreadID       int                     `json:"message_thread_id,omitempty"`
	HTML                  string                  `json:"html"`
	Width                 int                     `json:"width,omitempty"`
	Height                int                     `json:"height,omitempty"`
	PublicData            string                  `json:"public_data,omitempty"`
	ChatData              string                  `json:"chat_data,omitempty"`
	Caption               string                  `json:"caption,omitempty"`
	ParseMode             models.ParseMode        `json:"parse_mode,omitempty"`
	CaptionEntities       []models.MessageEntity  `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool                    `json:"show_caption_above_media,omitempty"`
	AllowQueries          bool                    `json:"allow_queries,omitempty"`
	IsShared              bool                    `json:"is_shared,omitempty"`
	DisableNotification   bool                    `json:"disable_notification,omitempty"`
	ProtectContent        bool                    `json:"protect_content,omitempty"`
	AllowPaidBroadcast    bool                    `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID       string                  `json:"message_effect_id,omitempty"`
	ReplyParameters       *models.ReplyParameters `json:"reply_parameters,omitempty"`
	ReplyMarkup           models.ReplyMarkup      `json:"reply_markup,omitempty"`
}

// SendSharedWidgetParams https://core.telegram.org/bots/api#sendsharedwidget
type SendSharedWidgetParams struct {
	ChatID                any                     `json:"chat_id"`
	MessageThreadID       int                     `json:"message_thread_id,omitempty"`
	WidgetID              string                  `json:"widget_id"`
	ChatData              string                  `json:"chat_data,omitempty"`
	Caption               string                  `json:"caption,omitempty"`
	ParseMode             models.ParseMode        `json:"parse_mode,omitempty"`
	CaptionEntities       []models.MessageEntity  `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool                    `json:"show_caption_above_media,omitempty"`
	DisableNotification   bool                    `json:"disable_notification,omitempty"`
	ProtectContent        bool                    `json:"protect_content,omitempty"`
	AllowPaidBroadcast    bool                    `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID       string                  `json:"message_effect_id,omitempty"`
	ReplyParameters       *models.ReplyParameters `json:"reply_parameters,omitempty"`
	ReplyMarkup           models.ReplyMarkup      `json:"reply_markup,omitempty"`
}

// SendPaidMediaParams https://core.telegram.org/bots/api#sendpaidmedia
type SendPaidMediaParams struct {
	BusinessConnectionID    string                          `json:"business_connection_id,omitempty"`
	ChatID                  any                             `json:"chat_id"`
	StarCount               int                             `json:"star_count"`
	MessageThreadID         int                             `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID   int                             `json:"direct_messages_topic_id,omitempty"`
	Media                   []models.InputPaidMedia         `json:"media"`
	Payload                 string                          `json:"payload,omitempty"`
	Caption                 string                          `json:"caption,omitempty"`
	ParseMode               models.ParseMode                `json:"parse_mode,omitempty"`
	CaptionEntities         []models.MessageEntity          `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia   bool                            `json:"show_caption_above_media,omitempty"`
	DisableNotification     bool                            `json:"disable_notification,omitempty"`
	ProtectContent          bool                            `json:"protect_content,omitempty"`
	AllowPaidBroadcast      bool                            `json:"allow_paid_broadcast,omitempty"`
	SuggestedPostParameters *models.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	ReplyParameters         *models.ReplyParameters         `json:"reply_parameters,omitempty"`
	ReplyMarkup             models.ReplyMarkup              `json:"reply_markup,omitempty"`
}

// SendMediaGroupParams https://core.telegram.org/bots/api#sendmediagroup
type SendMediaGroupParams struct {
	BusinessConnectionID  string                  `json:"business_connection_id,omitempty"`
	ChatID                any                     `json:"chat_id"`
	MessageThreadID       int                     `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID int                     `json:"direct_messages_topic_id,omitempty"`
	Media                 []models.InputMedia     `json:"media"`
	DisableNotification   bool                    `json:"disable_notification,omitempty"`
	ProtectContent        bool                    `json:"protect_content,omitempty"`
	AllowPaidBroadcast    bool                    `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID       string                  `json:"message_effect_id,omitempty"`
	ReplyParameters       *models.ReplyParameters `json:"reply_parameters,omitempty"`
}

// SendLocationParams https://core.telegram.org/bots/api#sendlocation
type SendLocationParams struct {
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	ChatID                     any                                `json:"chat_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	Latitude                   float64                            `json:"latitude"`
	Longitude                  float64                            `json:"longitude"`
	HorizontalAccuracy         float64                            `json:"horizontal_accuracy,omitempty"`
	LivePeriod                 int                                `json:"live_period,omitempty"`
	Heading                    int                                `json:"heading,omitempty"`
	ProximityAlertRadius       int                                `json:"proximity_alert_radius,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
}

type EditMessageLiveLocationParams struct {
	BusinessConnectionID string             `json:"business_connection_id,omitempty"`
	ChatID               any                `json:"chat_id,omitempty"`
	MessageID            int                `json:"message_id,omitempty"`
	InlineMessageID      string             `json:"inline_message_id,omitempty"`
	Latitude             float64            `json:"latitude"`
	Longitude            float64            `json:"longitude"`
	LivePeriod           int                `json:"live_period,omitempty"`
	HorizontalAccuracy   float64            `json:"horizontal_accuracy,omitempty"`
	Heading              int                `json:"heading,omitempty"`
	ProximityAlertRadius int                `json:"proximity_alert_radius,omitempty"`
	ReplyMarkup          models.ReplyMarkup `json:"reply_markup,omitempty"`
}

type StopMessageLiveLocationParams struct {
	BusinessConnectionID string             `json:"business_connection_id,omitempty"`
	ChatID               any                `json:"chat_id,omitempty"`
	MessageID            int                `json:"message_id,omitempty"`
	InlineMessageID      string             `json:"inline_message_id,omitempty"`
	ReplyMarkup          models.ReplyMarkup `json:"reply_markup,omitempty"`
}

// SendVenueParams https://core.telegram.org/bots/api#sendvenue
type SendVenueParams struct {
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	ChatID                     any                                `json:"chat_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	Latitude                   float64                            `json:"latitude"`
	Longitude                  float64                            `json:"longitude"`
	Title                      string                             `json:"title"`
	Address                    string                             `json:"address"`
	FoursquareID               string                             `json:"foursquare_id,omitempty"`
	FoursquareType             string                             `json:"foursquare_type,omitempty"`
	GooglePlaceID              string                             `json:"google_place_id,omitempty"`
	GooglePlaceType            string                             `json:"google_place_type,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
}

// SendContactParams https://core.telegram.org/bots/api#sendcontact
type SendContactParams struct {
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	ChatID                     any                                `json:"chat_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	PhoneNumber                string                             `json:"phone_number"`
	FirstName                  string                             `json:"first_name"`
	LastName                   string                             `json:"last_name,omitempty"`
	VCard                      string                             `json:"vcard,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
}

// SendPollParams https://core.telegram.org/bots/api#sendpoll
type SendPollParams struct {
	BusinessConnectionID   string                   `json:"business_connection_id,omitempty"`
	ChatID                 any                      `json:"chat_id"`
	MessageThreadID        int                      `json:"message_thread_id,omitempty"`
	Question               string                   `json:"question"`
	QuestionParseMode      models.ParseMode         `json:"question_parse_mode,omitempty"`
	QuestionEntities       []models.MessageEntity   `json:"question_entities,omitempty"`
	Options                []models.InputPollOption `json:"options"`
	IsAnonymous            *bool                    `json:"is_anonymous,omitempty"`
	Type                   string                   `json:"type,omitempty"`
	AllowsMultipleAnswers  bool                     `json:"allows_multiple_answers,omitempty"`
	CorrectOptionIDs       []int                    `json:"correct_option_ids,omitempty"`
	Explanation            string                   `json:"explanation,omitempty"`
	ExplanationParseMode   string                   `json:"explanation_parse_mode,omitempty"`
	ExplanationEntities    []models.MessageEntity   `json:"explanation_entities,omitempty"`
	Description            string                   `json:"description,omitempty"`
	DescriptionParseMode   models.ParseMode         `json:"description_parse_mode,omitempty"`
	DescriptionEntities    []models.MessageEntity   `json:"description_entities,omitempty"`
	Media                  models.InputMedia        `json:"media,omitempty"`
	ExplanationMedia       models.InputMedia        `json:"explanation_media,omitempty"`
	MembersOnly            bool                     `json:"members_only,omitempty"`
	CountryCodes           []string                 `json:"country_codes,omitempty"`
	AllowsRevoting         bool                     `json:"allows_revoting,omitempty"`
	ShuffleOptions         bool                     `json:"shuffle_options,omitempty"`
	AllowAddingOptions     bool                     `json:"allow_adding_options,omitempty"`
	HideResultsUntilCloses bool                     `json:"hide_results_until_closes,omitempty"`
	OpenPeriod             int                      `json:"open_period,omitempty"`
	CloseDate              int                      `json:"close_date,omitempty"`
	IsClosed               bool                     `json:"is_closed,omitempty"`
	DisableNotification    bool                     `json:"disable_notification,omitempty"`
	ProtectContent         bool                     `json:"protect_content,omitempty"`
	AllowPaidBroadcast     bool                     `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID        string                   `json:"message_effect_id,omitempty"`
	ReplyParameters        *models.ReplyParameters  `json:"reply_parameters,omitempty"`
	ReplyMarkup            models.ReplyMarkup       `json:"reply_markup,omitempty"`
}

// SendChecklistParams https://core.telegram.org/bots/api#sendchecklist
type SendChecklistParams struct {
	BusinessConnectionID string                  `json:"business_connection_id,omitempty"`
	ChatID               any                     `json:"chat_id"`
	Checklist            models.InputChecklist   `json:"checklist"`
	DisableNotification  bool                    `json:"disable_notification,omitempty"`
	ProtectContent       bool                    `json:"protect_content,omitempty"`
	MessageEffectID      string                  `json:"message_effect_id,omitempty"`
	ReplyParameters      *models.ReplyParameters `json:"reply_parameters,omitempty"`
	ReplyMarkup          models.ReplyMarkup      `json:"reply_markup,omitempty"`
}

// SendDiceParams https://core.telegram.org/bots/api#senddice
type SendDiceParams struct {
	BusinessConnectionID    string                          `json:"business_connection_id,omitempty"`
	ChatID                  any                             `json:"chat_id"`
	MessageThreadID         int                             `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID   int                             `json:"direct_messages_topic_id,omitempty"`
	Emoji                   string                          `json:"emoji,omitempty"`
	DisableNotification     bool                            `json:"disable_notification,omitempty"`
	ProtectContent          bool                            `json:"protect_content,omitempty"`
	AllowPaidBroadcast      bool                            `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID         string                          `json:"message_effect_id,omitempty"`
	SuggestedPostParameters *models.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	ReplyParameters         *models.ReplyParameters         `json:"reply_parameters,omitempty"`
	ReplyMarkup             models.ReplyMarkup              `json:"reply_markup,omitempty"`
}

type SendChatActionParams struct {
	BusinessConnectionID string            `json:"business_connection_id,omitempty"`
	ChatID               any               `json:"chat_id"`
	MessageThreadID      int               `json:"message_thread_id,omitempty"`
	Action               models.ChatAction `json:"action"`
}

// SetMessageReactionParams https://core.telegram.org/bots/api#setmessagereaction
type SetMessageReactionParams struct {
	ChatID    any                   `json:"chat_id"`
	MessageID int                   `json:"message_id"`
	Reaction  []models.ReactionType `json:"reaction,omitempty"`
	IsBig     *bool                 `json:"is_big,omitempty"`
}

type GetUserProfilePhotosParams struct {
	UserID int64 `json:"user_id"`
	Offset int   `json:"offset,omitempty"`
	Limit  int   `json:"limit,omitempty"`
}

// SetUserEmojiStatusParams https://core.telegram.org/bots/api#setuseremojistatus
type SetUserEmojiStatusParams struct {
	UserID                    int64  `json:"user_id"`
	EmojiStatusCustomEmojiID  string `json:"emoji_status_custom_emoji_id,omitempty"`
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
	UserID                        int64                   `json:"user_id"`
	Permissions                   *models.ChatPermissions `json:"permissions,omitempty"`
	UseIndependentChatPermissions bool                    `json:"use_independent_chat_permissions,omitempty"`
	UntilDate                     int                     `json:"until_date,omitempty"`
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
	UserID      int64  `json:"user_id"`
	CustomTitle string `json:"custom_title"`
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
	IconColor         int    `json:"icon_color,omitempty"`
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
}

type EditForumTopicParams struct {
	ChatID            any    `json:"chat_id"`
	MessageThreadID   int    `json:"message_thread_id"`
	Name              string `json:"name,omitempty"`
	IconCustomEmojiID string `json:"icon_custom_emoji_id,omitempty"`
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
	ShowAlert       bool   `json:"show_alert,omitempty"`
	URL             string `json:"url,omitempty"`
	CacheTime       int    `json:"cache_time,omitempty"`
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
	Commands     []models.BotCommand    `json:"commands"`
	Scope        models.BotCommandScope `json:"scope,omitempty"`
	LanguageCode string                 `json:"language_code,omitempty"`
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
	BusinessConnectionID string                     `json:"business_connection_id,omitempty"`
	ChatID               any                        `json:"chat_id,omitempty"`
	MessageID            int                        `json:"message_id,omitempty"`
	InlineMessageID      string                     `json:"inline_message_id,omitempty"`
	Text                 string                     `json:"text"`
	ParseMode            models.ParseMode           `json:"parse_mode,omitempty"`
	Entities             []models.MessageEntity     `json:"entities,omitempty"`
	LinkPreviewOptions   *models.LinkPreviewOptions `json:"link_preview_options,omitempty"`
	RichMessage          *models.InputRichMessage   `json:"rich_message,omitempty"`
	ReplyMarkup          models.ReplyMarkup         `json:"reply_markup,omitempty"`
}

type EditMessageCaptionParams struct {
	BusinessConnectionID  string                 `json:"business_connection_id,omitempty"`
	ChatID                any                    `json:"chat_id,omitempty"`
	MessageID             int                    `json:"message_id,omitempty"`
	InlineMessageID       string                 `json:"inline_message_id,omitempty"`
	Caption               string                 `json:"caption,omitempty"`
	ParseMode             models.ParseMode       `json:"parse_mode,omitempty"`
	CaptionEntities       []models.MessageEntity `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool                   `json:"show_caption_above_media,omitempty"`
	DisableWebPagePreview bool                   `json:"disable_web_page_preview,omitempty"`
	ReplyMarkup           models.ReplyMarkup     `json:"reply_markup,omitempty"`
}

type EditMessageMediaParams struct {
	BusinessConnectionID string             `json:"business_connection_id,omitempty"`
	ChatID               any                `json:"chat_id,omitempty"`
	MessageID            int                `json:"message_id,omitempty"`
	InlineMessageID      string             `json:"inline_message_id,omitempty"`
	Media                models.InputMedia  `json:"media"`
	ReplyMarkup          models.ReplyMarkup `json:"reply_markup,omitempty"`
}

// EditMessageChecklistParams https://core.telegram.org/bots/api#editmessagechecklist
type EditMessageChecklistParams struct {
	BusinessConnectionID string                `json:"business_connection_id,omitempty"`
	ChatID               int64                 `json:"chat_id,omitempty"`
	MessageID            int                   `json:"message_id,omitempty"`
	Checklist            models.InputChecklist `json:"checklist"`
	ReplyMarkup          models.ReplyMarkup    `json:"reply_markup,omitempty"`
}

type EditMessageReplyMarkupParams struct {
	BusinessConnectionID string             `json:"business_connection_id,omitempty"`
	ChatID               any                `json:"chat_id,omitempty"`
	MessageID            int                `json:"message_id,omitempty"`
	InlineMessageID      string             `json:"inline_message_id,omitempty"`
	ReplyMarkup          models.ReplyMarkup `json:"reply_markup,omitempty"`
}

// EditMessageWidgetDataParams https://core.telegram.org/bots/api#editmessagewidgetdata
type EditMessageWidgetDataParams struct {
	ChatID          any     `json:"chat_id,omitempty"`
	MessageID       int     `json:"message_id,omitempty"`
	InlineMessageID string  `json:"inline_message_id,omitempty"`
	PublicData      *string `json:"public_data,omitempty"`
	ChatData        *string `json:"chat_data,omitempty"`
}

// EditSharedWidgetDataParams https://core.telegram.org/bots/api#editsharedwidgetdata
type EditSharedWidgetDataParams struct {
	WidgetID   string `json:"widget_id"`
	PublicData string `json:"public_data"`
	CacheTime  int    `json:"cache_time,omitempty"`
}

type StopPollParams struct {
	BusinessConnectionID string             `json:"business_connection_id,omitempty"`
	ChatID               any                `json:"chat_id"`
	MessageID            int                `json:"message_id"`
	ReplyMarkup          models.ReplyMarkup `json:"reply_markup,omitempty"`
}

// ApproveSuggestedPostParams https://core.telegram.org/bots/api#approvesuggestedpost
type ApproveSuggestedPostParams struct {
	ChatID    int64 `json:"chat_id"`
	MessageID int   `json:"message_id"`
	SendDate  int   `json:"send_date,omitempty"`
}

// DeclineSuggestedPostParams https://core.telegram.org/bots/api#declinesuggestedpost
type DeclineSuggestedPostParams struct {
	ChatID    int64  `json:"chat_id"`
	MessageID int    `json:"message_id"`
	Comment   string `json:"comment,omitempty"`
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
	ReceiverUserID     int64                        `json:"receiver_user_id"`
	EphemeralMessageID int                          `json:"ephemeral_message_id"`
	Text               string                       `json:"text,omitempty"`
	ParseMode          models.ParseMode             `json:"parse_mode,omitempty"`
	Entities           []models.MessageEntity       `json:"entities,omitempty"`
	RichMessage        *models.InputRichMessage     `json:"rich_message,omitempty"`
	LinkPreviewOptions *models.LinkPreviewOptions   `json:"link_preview_options,omitempty"`
	ReplyMarkup        *models.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// EditEphemeralMessageMediaParams https://core.telegram.org/bots/api#editephemeralmessagemedia
type EditEphemeralMessageMediaParams struct {
	ChatID             any                          `json:"chat_id"`
	ReceiverUserID     int64                        `json:"receiver_user_id"`
	EphemeralMessageID int                          `json:"ephemeral_message_id"`
	Media              models.InputMedia            `json:"media"`
	ReplyMarkup        *models.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// EditEphemeralMessageCaptionParams https://core.telegram.org/bots/api#editephemeralmessagecaption
type EditEphemeralMessageCaptionParams struct {
	ChatID                any                          `json:"chat_id"`
	ReceiverUserID        int64                        `json:"receiver_user_id"`
	EphemeralMessageID    int                          `json:"ephemeral_message_id"`
	Caption               string                       `json:"caption,omitempty"`
	ParseMode             models.ParseMode             `json:"parse_mode,omitempty"`
	CaptionEntities       []models.MessageEntity       `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia bool                         `json:"show_caption_above_media,omitempty"`
	ReplyMarkup           *models.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// EditEphemeralMessageReplyMarkupParams https://core.telegram.org/bots/api#editephemeralmessagereplymarkup
type EditEphemeralMessageReplyMarkupParams struct {
	ChatID             any                          `json:"chat_id"`
	ReceiverUserID     int64                        `json:"receiver_user_id"`
	EphemeralMessageID int                          `json:"ephemeral_message_id"`
	ReplyMarkup        *models.InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// DeleteEphemeralMessageParams https://core.telegram.org/bots/api#deleteephemeralmessage
type DeleteEphemeralMessageParams struct {
	ChatID             any   `json:"chat_id"`
	ReceiverUserID     int64 `json:"receiver_user_id"`
	EphemeralMessageID int   `json:"ephemeral_message_id"`
}

// SendStickerParams https://core.telegram.org/bots/api#sendsticker
type SendStickerParams struct {
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	ChatID                     any                                `json:"chat_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	Sticker                    models.InputFile                   `json:"sticker"`
	Emoji                      string                             `json:"emoji,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
}

type GetStickerSetParams struct {
	Name string `json:"name"`
}

type GetCustomEmojiStickersParams struct {
	CustomEmojiIDs []string `json:"custom_emoji_ids"`
}

type UploadStickerFileParams struct {
	UserID        int64            `json:"user_id"`
	Sticker       models.InputFile `json:"sticker"`
	StickerFormat string           `json:"sticker_format"`
}

type CreateNewStickerSetParams struct {
	UserID          int64                 `json:"user_id"`
	Name            string                `json:"name"`
	Title           string                `json:"title"`
	Stickers        []models.InputSticker `json:"stickers"`
	StickerType     string                `json:"sticker_type,omitempty"`
	NeedsRepainting bool                  `json:"needs_repainting,omitempty"`
}

type AddStickerToSetParams struct {
	UserID  int64               `json:"user_id"`
	Name    string              `json:"name"`
	Sticker models.InputSticker `json:"sticker"`
}

type SetStickerPositionInSetParams struct {
	Sticker  string `json:"sticker"`
	Position int    `json:"position"`
}

type DeleteStickerFromSetParams struct {
	Sticker string `json:"sticker"`
}

type ReplaceStickerInSetParams struct {
	UserID     int64               `json:"user_id"`
	Name       string              `json:"name"`
	OldSticker string              `json:"old_sticker"`
	Sticker    models.InputSticker `json:"sticker"`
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
	Name      string           `json:"name"`
	UserID    int64            `json:"user_id"`
	Thumbnail models.InputFile `json:"thumbnail,omitempty"`
	Format    string           `json:"format"`
}

type SetCustomEmojiStickerSetThumbnailParams struct {
	Name          string `json:"name"`
	CustomEmojiID string `json:"custom_emoji_id,omitempty"`
}

type DeleteStickerSetParams struct {
	Name string `json:"name"`
}

type AnswerInlineQueryParams struct {
	InlineQueryID string                           `json:"inline_query_id"`
	Results       []models.InlineQueryResult       `json:"results"`
	CacheTime     int                              `json:"cache_time,omitempty"`
	IsPersonal    bool                             `json:"is_personal,omitempty"`
	NextOffset    string                           `json:"next_offset,omitempty"`
	Button        *models.InlineQueryResultsButton `json:"button,omitempty"`
	// DisableCache sends cache_time 0. A zero CacheTime is omitted, and Telegram
	// then caches results for 300 seconds. When set, the flag overrides CacheTime.
	DisableCache bool `json:"-"`
}

// MarshalJSON encodes the params as the struct does. DisableCache forces
// cache_time to 0, including when CacheTime is non-zero. The alias keeps this
// method from calling itself.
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
	WebAppQueryID string                   `json:"web_app_query_id"`
	Result        models.InlineQueryResult `json:"result"`
}

// SavePreparedInlineMessageParams https://core.telegram.org/bots/api#savepreparedinlinemessage
type SavePreparedInlineMessageParams struct {
	UserID            int64                    `json:"user_id"`
	Result            models.InlineQueryResult `json:"result"`
	AllowUserChats    bool                     `json:"allow_user_chats,omitempty"`
	AllowBotChats     bool                     `json:"allow_bot_chats,omitempty"`
	AllowGroupChats   bool                     `json:"allow_group_chats,omitempty"`
	AllowChannelChats bool                     `json:"allow_channel_chats,omitempty"`
}

// SendInvoiceParams https://core.telegram.org/bots/api#sendinvoice
type SendInvoiceParams struct {
	ChatID                    any                             `json:"chat_id"`
	MessageThreadID           int                             `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID     int                             `json:"direct_messages_topic_id,omitempty"`
	Title                     string                          `json:"title"`
	Description               string                          `json:"description"`
	Payload                   string                          `json:"payload"`
	ProviderToken             string                          `json:"provider_token,omitempty"`
	Currency                  string                          `json:"currency"`
	Prices                    []models.LabeledPrice           `json:"prices"`
	MaxTipAmount              int                             `json:"max_tip_amount,omitempty"`
	SuggestedTipAmounts       []int                           `json:"suggested_tip_amounts,omitempty"`
	StartParameter            string                          `json:"start_parameter,omitempty"`
	ProviderData              string                          `json:"provider_data,omitempty"`
	PhotoURL                  string                          `json:"photo_url,omitempty"`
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
	MessageEffectID           string                          `json:"message_effect_id,omitempty"`
	SuggestedPostParameters   *models.SuggestedPostParameters `json:"suggested_post_parameters,omitempty"`
	ReplyParameters           *models.ReplyParameters         `json:"reply_parameters,omitempty"`
	ReplyMarkup               models.ReplyMarkup              `json:"reply_markup,omitempty"`
}

type CreateInvoiceLinkParams struct {
	BusinessConnectionID      string                `json:"business_connection_id,omitempty"`
	Title                     string                `json:"title"`
	Description               string                `json:"description"`
	Payload                   string                `json:"payload"`
	ProviderToken             string                `json:"provider_token,omitempty"`
	Currency                  string                `json:"currency"`
	Prices                    []models.LabeledPrice `json:"prices"`
	SubscriptionPeriod        int                   `json:"subscription_period,omitempty"`
	MaxTipAmount              int                   `json:"max_tip_amount,omitempty"`
	SuggestedTipAmounts       []int                 `json:"suggested_tip_amounts,omitempty"`
	ProviderData              string                `json:"provider_data,omitempty"`
	PhotoURL                  string                `json:"photo_url,omitempty"`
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
	OK              bool                    `json:"ok"`
	ShippingOptions []models.ShippingOption `json:"shipping_options,omitempty"`
	ErrorMessage    string                  `json:"error_message,omitempty"`
}

type AnswerPreCheckoutQueryParams struct {
	PreCheckoutQueryID string `json:"pre_checkout_query_id"`
	OK                 bool   `json:"ok"`
	ErrorMessage       string `json:"error_message,omitempty"`
}

type GetStarTransactionsParams struct {
	Offset int `json:"offset,omitempty"`
	Limit  int `json:"limit,omitempty"`
}

type RefundStarPaymentParams struct {
	UserID                  int64  `json:"user_id"`
	TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
}

// EditUserStarSubscriptionParams https://core.telegram.org/bots/api#edituserstarsubscription
type EditUserStarSubscriptionParams struct {
	UserID                  int64  `json:"user_id"`
	TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
	IsCanceled              bool   `json:"is_canceled"`
}

type SetPassportDataErrorsParams struct {
	UserID int64                         `json:"user_id"`
	Errors []models.PassportElementError `json:"errors"`
}

// SendGameParams https://core.telegram.org/bots/api#sendgame
type SendGameParams struct {
	BusinessConnectionID string                  `json:"business_connection_id,omitempty"`
	ChatID               any                     `json:"chat_id"`
	MessageThreadID      int                     `json:"message_thread_id,omitempty"`
	GameShorName         string                  `json:"game_short_name"`
	DisableNotification  bool                    `json:"disable_notification,omitempty"`
	ProtectContent       bool                    `json:"protect_content,omitempty"`
	AllowPaidBroadcast   bool                    `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID      string                  `json:"message_effect_id,omitempty"`
	ReplyParameters      *models.ReplyParameters `json:"reply_parameters,omitempty"`
	ReplyMarkup          models.ReplyMarkup      `json:"reply_markup,omitempty"`
}

type SetGameScoreParams struct {
	UserID             int64  `json:"user_id"`
	Score              int    `json:"score"`
	Force              bool   `json:"force,omitempty"`
	DisableEditMessage bool   `json:"disable_edit_message,omitempty"`
	ChatID             any    `json:"chat_id,omitempty"`
	MessageID          int    `json:"message_id,omitempty"`
	InlineMessageID    string `json:"inline_message_id,omitempty"`
}

type GetGameHighScoresParams struct {
	UserID          int64  `json:"user_id"`
	ChatID          any    `json:"chat_id,omitempty"`
	MessageID       int    `json:"message_id,omitempty"`
	InlineMessageID string `json:"inline_message_id,omitempty"`
}

// SendGiftParams https://core.telegram.org/bots/api#sendgift
type SendGiftParams struct {
	UserID        int64                  `json:"user_id"`
	ChatID        any                    `json:"chat_id,omitempty"`
	GiftID        string                 `json:"gift_id"`
	PayForUpgrade bool                   `json:"pay_for_upgrade,omitempty"`
	Text          string                 `json:"text,omitempty"`
	TextParseMode models.ParseMode       `json:"text_parse_mode,omitempty"`
	TextEntities  []models.MessageEntity `json:"text_entities,omitempty"`
}

// VerifyUserParams https://core.telegram.org/bots/api#verifyuser
type VerifyUserParams struct {
	UserID                     int64                  `json:"user_id"`
	CustomDescription          string                 `json:"custom_description,omitempty"`
	CustomDescriptionParseMode models.ParseMode       `json:"custom_description_parse_mode,omitempty"`
	CustomDescriptionEntities  []models.MessageEntity `json:"custom_description_entities,omitempty"`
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
	BusinessConnectionID string                   `json:"business_connection_id"`
	Photo                models.InputProfilePhoto `json:"photo"`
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
	ExcludeUnsaved              bool   `json:"exclude_unsaved,omitempty"`
	ExcludeSaved                bool   `json:"exclude_saved,omitempty"`
	ExcludeUnlimited            bool   `json:"exclude_unlimited,omitempty"`
	ExcludeLimitedUpgradable    bool   `json:"exclude_limited_upgradable,omitempty"`
	ExcludeLimitedNonUpgradable bool   `json:"exclude_limited_non_upgradable,omitempty"`
	ExcludeUnique               bool   `json:"exclude_unique,omitempty"`
	ExcludeFromBlockchain       bool   `json:"exclude_from_blockchain,omitempty"`
	SortByPrice                 bool   `json:"sort_by_price,omitempty"`
	Offset                      string `json:"offset,omitempty"`
	Limit                       int    `json:"limit,omitempty"`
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
	BusinessConnectionID string                   `json:"business_connection_id"`
	Content              models.InputStoryContent `json:"content"`
	ActivePeriod         int                      `json:"active_period"`
	Caption              string                   `json:"caption,omitempty"`
	ParseMode            models.ParseMode         `json:"parse_mode,omitempty"`
	CaptionEntities      []models.MessageEntity   `json:"caption_entities,omitempty"`
	Areas                []models.StoryArea       `json:"areas,omitempty"`
	PostToChatPage       bool                     `json:"post_to_chat_page,omitempty"`
	ProtectContent       bool                     `json:"protect_content,omitempty"`
}

// EditStoryParams https://core.telegram.org/bots/api#editstory
type EditStoryParams struct {
	BusinessConnectionID string                   `json:"business_connection_id"`
	StoryID              int                      `json:"story_id"`
	Content              models.InputStoryContent `json:"content"`
	Caption              string                   `json:"caption,omitempty"`
	ParseMode            models.ParseMode         `json:"parse_mode,omitempty"`
	CaptionEntities      []models.MessageEntity   `json:"caption_entities,omitempty"`
	Areas                []models.StoryArea       `json:"areas,omitempty"`
}

// DeleteStoryParams https://core.telegram.org/bots/api#deletestory
type DeleteStoryParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	StoryID              int    `json:"story_id"`
}

// GiftPremiumSubscriptionParams https://core.telegram.org/bots/api#giftpremiumsubscription
type GiftPremiumSubscriptionParams struct {
	UserID        int64                  `json:"user_id"`
	MonthCount    int                    `json:"month_count"`
	StarCount     int                    `json:"star_count"`
	Text          string                 `json:"text,omitempty"`
	TextParseMode string                 `json:"text_parse_mode,omitempty"`
	TextEntities  []models.MessageEntity `json:"text_entities,omitempty"`
}

// GetUserGiftsParams https://core.telegram.org/bots/api#getusergifts
type GetUserGiftsParams struct {
	UserID                      int64  `json:"user_id"`
	ExcludeUnlimited            bool   `json:"exclude_unlimited,omitempty"`
	ExcludeLimitedUpgradable    bool   `json:"exclude_limited_upgradable,omitempty"`
	ExcludeLimitedNonUpgradable bool   `json:"exclude_limited_non_upgradable,omitempty"`
	ExcludeFromBlockchain       bool   `json:"exclude_from_blockchain,omitempty"`
	ExcludeUnique               bool   `json:"exclude_unique,omitempty"`
	SortByPrice                 bool   `json:"sort_by_price,omitempty"`
	Offset                      string `json:"offset,omitempty"`
	Limit                       int    `json:"limit,omitempty"`
}

// GetChatGiftsParams https://core.telegram.org/bots/api#getchatgifts
type GetChatGiftsParams struct {
	ChatID                      any    `json:"chat_id"`
	ExcludeUnsaved              bool   `json:"exclude_unsaved,omitempty"`
	ExcludeSaved                bool   `json:"exclude_saved,omitempty"`
	ExcludeUnlimited            bool   `json:"exclude_unlimited,omitempty"`
	ExcludeLimitedUpgradable    bool   `json:"exclude_limited_upgradable,omitempty"`
	ExcludeLimitedNonUpgradable bool   `json:"exclude_limited_non_upgradable,omitempty"`
	ExcludeFromBlockchain       bool   `json:"exclude_from_blockchain,omitempty"`
	ExcludeUnique               bool   `json:"exclude_unique,omitempty"`
	SortByPrice                 bool   `json:"sort_by_price,omitempty"`
	Offset                      string `json:"offset,omitempty"`
	Limit                       int    `json:"limit,omitempty"`
}

// SendMessageDraftParams https://core.telegram.org/bots/api#sendmessagedraft
type SendMessageDraftParams struct {
	BusinessConnectionID string                 `json:"business_connection_id,omitempty"`
	ChatID               any                    `json:"chat_id"`
	MessageThreadID      int                    `json:"message_thread_id,omitempty"`
	DraftID              string                 `json:"draft_id"`
	Text                 string                 `json:"text"`
	ParseMode            models.ParseMode       `json:"parse_mode,omitempty"`
	Entities             []models.MessageEntity `json:"entities,omitempty"`
	CanStop              bool                   `json:"can_stop,omitempty"`
	KeepOnStop           bool                   `json:"keep_on_stop,omitempty"`
}

// SendRichMessageParams https://core.telegram.org/bots/api#sendrichmessage
type SendRichMessageParams struct {
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	ChatID                     any                                `json:"chat_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	RichMessage                models.InputRichMessage            `json:"rich_message"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
}

// SendRichMessageDraftParams https://core.telegram.org/bots/api#sendrichmessagedraft
type SendRichMessageDraftParams struct {
	ChatID          any                     `json:"chat_id"`
	MessageThreadID int                     `json:"message_thread_id,omitempty"`
	DraftID         int                     `json:"draft_id"`
	RichMessage     models.InputRichMessage `json:"rich_message"`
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
	UserID int64  `json:"user_id" rules:"required"`
	Tag    string `json:"tag,omitempty"`
}

type GetManagedBotTokenParams struct {
	UserID int64 `json:"user_id"`
}

type ReplaceManagedBotTokenParams struct {
	UserID int64 `json:"user_id"`
}

type SavePreparedKeyboardButtonParams struct {
	UserID int64                 `json:"user_id"`
	Button models.KeyboardButton `json:"button"`
}

type AnswerGuestQueryParams struct {
	GuestQueryID string                   `json:"guest_query_id"`
	Result       models.InlineQueryResult `json:"result"`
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
	BusinessConnectionID       string                             `json:"business_connection_id,omitempty"`
	ChatID                     any                                `json:"chat_id,omitempty"`
	MessageThreadID            int                                `json:"message_thread_id,omitempty"`
	DirectMessagesTopicID      int                                `json:"direct_messages_topic_id,omitempty"`
	EphemeralMessageParameters *models.EphemeralMessageParameters `json:"ephemeral_message_parameters,omitempty"`
	LivePhoto                  models.InputFile                   `json:"live_photo"`
	Photo                      models.InputFile                   `json:"photo"`
	Caption                    string                             `json:"caption,omitempty"`
	ParseMode                  models.ParseMode                   `json:"parse_mode,omitempty"`
	CaptionEntities            []models.MessageEntity             `json:"caption_entities,omitempty"`
	ShowCaptionAboveMedia      bool                               `json:"show_caption_above_media,omitempty"`
	HasSpoiler                 bool                               `json:"has_spoiler,omitempty"`
	DisableNotification        bool                               `json:"disable_notification,omitempty"`
	ProtectContent             bool                               `json:"protect_content,omitempty"`
	AllowPaidBroadcast         bool                               `json:"allow_paid_broadcast,omitempty"`
	MessageEffectID            string                             `json:"message_effect_id,omitempty"`
	SuggestedPostParameters    *models.SuggestedPostParameters    `json:"suggested_post_parameters,omitempty"`
	ReplyParameters            *models.ReplyParameters            `json:"reply_parameters,omitempty"`
	ReplyMarkup                models.ReplyMarkup                 `json:"reply_markup,omitempty"`
}

type GetManagedBotAccessSettingsParams struct {
	UserID int64 `json:"user_id"`
}

type SetManagedBotAccessSettingsParams struct {
	UserID             int64   `json:"user_id"`
	IsAccessRestricted bool    `json:"is_access_restricted"`
	AddedUserIDs       []int64 `json:"added_user_ids,omitempty"`
}

type GetUserPersonalChatMessagesParams struct {
	UserID int64 `json:"user_id"`
	Limit  int   `json:"limit"`
}
