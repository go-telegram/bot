# Changelog

## Unreleased

- Fix `DeleteChatStickerSet` to omit `sticker_set_name` from requests; the
  deprecated `DeleteChatStickerSetParams.StickerSetName` field is now ignored
  (#353).

## v1.32.0 (2026-12-14)

- Use `WithShutdownGrace(d)` with a positive duration to give running handlers
  up to `d` to finish after shutdown starts. `Start` and `StartWebhook` keep
  handler contexts alive during that period. By default, they cancel handler
  contexts immediately and wait for all running handlers to return (#326, #329).
- Fix `AddStickerToSet` and `ReplaceStickerInSet` so they upload the file from
  `StickerAttachment` when `InputSticker.Sticker` uses `attach://` (#333, #334).

## v1.31.1 (2026-12-02)

- Fix JSON encoding of interactive story areas: `StoryAreaType` now sends the
  selected variant's fields in the format expected by the Bot API (#331).

## v1.31.0 (2026-11-26)

### Breaking changes

See the [Bot API 10.5 migration guide](README.md#migrating-to-bot-api-105) for examples.

- `GetMe` returns `*models.BotFullInfo` instead of `*models.User`. The deprecated
  `GetMeLegacy` returns `*models.User` and populates its nine legacy bot settings (#324, #328).
- Expandable rich-message quotations use `Blocks` instead of `Text`. The deprecated
  `Text` field is not populated on read. Sending nonzero `Text` without blocks returns
  `Text is deprecated; use Blocks` before any HTTP request. When both are set, only
  `Blocks` is sent, including any nested file uploads (#324, #328).

### Bot API 10.5

- `BotFullInfo` exposes active usernames, the inline query placeholder, whether inline
  queries need a location, topic sidebar status, and whether the bot has a main Web App (#324).
- Command handlers recognize commands addressed to any active username returned by `GetMe` (#327).
- `SetMySettings` updates only the settings you supply. Use `bot.False()` to send an
  explicit `false`, a pointer to zero to disable inline feedback, or a pointer to an
  empty string to restore the default inline query placeholder (#324).
- Depending on `callback_query_mode`, callback queries from the bot's own messages can
  carry `inline_message_id` instead of `message`. `WriteAccessAllowed.Inviter` identifies
  the bot owner who invited the user into the private chat (#324).

### Other changes

- Validate and parse Mini App init data with `ValidateWebAppInitData` (bot token)
  or `ValidateWebAppInitDataSignature` (Ed25519 public key) (#325).
- Add support for join request queries (#323).
- Fix command matching after non-ASCII text and for commands addressed to the bot
  by username (#321, #320).

## v1.30.0 (2026-11-19)

- Preserve update delivery during shutdown (#317). Polling resumes at the first
  undispatched update; later updates may be delivered again. `WebhookHandler`
  returns HTTP 200 once a worker takes the update, or 503 if no worker takes it
  before shutdown, so Telegram can retry.
- `Start` and `StartWebhook` now wait for running handlers to return. Handlers
  should respect context cancellation; a handler that never returns will block
  shutdown. With `WithNotAsyncHandlers`, webhook requests wait for a free worker (#317).
- Set `AnswerInlineQueryParams.DisableCache` to send an explicit `cache_time: 0`.
  It overrides `CacheTime`; without the flag, a zero `CacheTime` is still omitted (#318).
- Fix: `EscapeMarkdown` escapes literal backslashes in plain text for MarkdownV2 (#319).

## v1.29.0 (2026-11-17)

- Add support for replying to updates directly in webhook responses (#305).
- Fix: `GetMyDefaultAdministratorRights` calls the getter endpoint instead of changing the default administrator rights (#316).
- Fix: `MessageGenerationStopped.DraftID` accepts a quoted integer (#313).
- Fix: `ValidateWebappRequest` no longer decodes values a second time, so `+` and `%` in Mini App init data do not break the signature. The passed `url.Values` are left unchanged (#311).
- Add an example for sending videos (#238).

## v1.28.0 (2026-11-09)

- Add `Update.EffectiveUser()` and `Update.EffectiveChat()` helpers for resolving
  the user and chat associated with an update. They return pointers into the
  original update, or nil when unavailable, and support widget queries (#307, #310).
- Add `HandlerTypeInlineQuery` for matching inline query text and
  `RegisterHandlerInlineQuery` for handling all inline queries, including empty
  queries (#294).
- Fix: command matching skips invalid entity offsets and lengths instead of
  panicking on out-of-bounds string slices (#304).
- Fix: `Bot.ID()` returns zero when the numeric token prefix overflows `int64`
  (#303).
- Support Bot API 10.4 (November 9, 2026 update):
  - Widgets: new `Widget` (on `Message` and `ExternalReplyInfo`); `WidgetQuery` and `SharedWidgetQuery` on `Update` (and the matching allowed-update constants); the `WidgetQueryType` union (`data`, `sign_data`, `sent_transaction`) with `WidgetQueryWallet`; methods `sendWidget`, `sendSharedWidget`, `answerWidgetQuery`, `editMessageWidgetData` and `editSharedWidgetData`; `InputWidgetMessageContent` and `InputSharedWidgetMessageContent` for inline results.
  - `editMessageWidgetData` takes `public_data` and `chat_data` as `*string`: a nil pointer leaves the value unchanged and a pointer to `""` clears it. `editSharedWidgetData` always sends `public_data`, including an empty string, which clears the shared value.
  - Ephemeral callback replies: `EphemeralMessageParameters.receiver_user_id` is omitted when zero, and `chat_id` is omitted when nil on the 14 send methods that accept `ephemeral_message_parameters` (`sendMessage`, `sendPhoto`, `sendLivePhoto`, `sendAudio`, `sendDocument`, `sendVideo`, `sendAnimation`, `sendVoice`, `sendVideoNote`, `sendLocation`, `sendVenue`, `sendContact`, `sendSticker`, `sendRichMessage`). Callers that set those fields are unchanged.
  - Quotes: `rich_texts` on `TextQuote` and `quote_rich_texts` on `ReplyParameters`. `MessageEntity` types `bank_card_number` and `ton_address`. `RichTextTonAddress` on the `RichText` union.
  - TON wallet: `TonWalletCard` (on `ChatFullInfo` and inside a data widget query), `TonWalletCardSticker`, `TonNft`, `TonNftAttribute`, and `TonWalletTransfer` on `Message`. Amounts and NFT indexes are strings. `StoryAreaPosition` is now `AreaPosition`; the old name remains an alias.
  - Chat share themes: `ChatShareTheme` and `EmojiType` unions, `ChatShareThemeBackdrop`, `ChatShareThemeBackdrops`, and `getChatShareThemeBackdrops`.
  - Gifts and verification: `getUniqueGift`, `deleteBusinessAccountGift`, and `custom_description_parse_mode` / `custom_description_entities` on `verifyUser` and `verifyChat`. `PaidMessagesWaived` on `Message`.
- Add `HandlerTypeWidgetQueryData` and `HandlerTypeSharedWidgetQueryData` for
  matching widget query data. `WidgetQuery.ChatType` uses the string-based
  `WidgetQueryChatType` type with constants for the supported chat types (#310).
- Write `*string` multipart fields verbatim, preserving quotes, backslashes,
  newlines and HTML-sensitive characters. Optional nil pointers are omitted;
  pointers to empty strings produce an explicit empty field (#310).
- Split CI into separate lint, test and coverage-publishing jobs (#226).
- No client change for the rest of the release: widget messages still cannot be copied, `can_send_other_messages` now also covers widgets, Premium secondary usernames are suggested through the existing `suggested_username` field, and private-chat topic links are ordinary URLs.

## v1.27.0 (2026-09-11)

- Fix: a request can be retried by HTTP/2 after the server sends GOAWAY. `rawRequest`
  streamed the multipart body through an `io.Pipe`, which `net/http` cannot replay,
  so `Request.GetBody` was never set and `http2.Transport` failed every POST in
  flight on a draining connection with `cannot retry err ... after Request.Body was
  written`. Telegram drains connections routinely, and a bot on such a connection
  kept receiving updates while every `sendMessage` / `editMessageText` /
  `answerCallbackQuery` failed until the connection was dropped. The body is now
  built into a buffer up front and handed over as a `*bytes.Reader`, so `net/http`
  sets `ContentLength` and `GetBody` and the transport retries transparently. The
  trade-off is that an upload is held in memory for the duration of the request
  instead of being streamed (#275).
- Fix: a method without fields (`getMe`, `logOut`, `close`, or a params struct whose
  fields are all omitted) is sent without a body and without a multipart
  `Content-Type`. The pipe-based request always declared a multipart body, empty or
  not, which local `telegram-bot-api --local` servers reject with a bare `400`, so
  `bot.New` against a local server failed with `unexpected end of JSON input`
  (#285, #224).
- Fix: `buildRequestForm` counts custom-marshaled fields (`BotCommandScope`,
  `InlineQueryResult`) and `InputMedia` fields. They were written to the form but
  not counted, so a request consisting only of such a field would have been sent
  as empty.

## v1.26.0 (2026-09-11)

- Fix: an unknown polymorphic discriminator no longer stalls long polling. Fourteen
  models (`ChatMember`, `ReactionType`, `ChatBoostSource`, `OwnedGift`, `MenuButton`,
  `MessageOrigin`, `StoryAreaType`, `TransactionPartner`, `RevenueWithdrawalState`,
  `BackgroundType`, `BackgroundFill`, `RichBlock`, `RichText`, `PaidMedia`) returned
  `unsupported <Type> type` from `UnmarshalJSON` when the `type` / `status` / `source`
  value was not in their switch. `getUpdates` decoded the whole batch with one
  `json.Unmarshal`, so a single update carrying a value added by a Bot API release
  failed the entire call, the offset never advanced, and the same batch was requested
  and rejected forever. The wrapper now keeps the raw value in `Type` (`Source` for
  `ChatBoostSource`), leaves every variant pointer nil and returns no error, so a
  consumer switching on `Type` reaches its default branch instead of never seeing the
  update. The webhook path gets the same tolerance through the models.
- Fix: the nine unions with a `MarshalJSON` (`ChatMember`, `ReactionType`,
  `ChatBoostSource`, `MenuButton`, `MessageOrigin`, `BackgroundType`, `BackgroundFill`,
  `RichBlock`, `RichText`) encode an unknown discriminator as the bare
  `{"type":"<Type>"}` (`status` / `source` where applicable) instead of returning
  `unsupported <Type> type`, so an update that is logged, persisted or queued as JSON
  still encodes on the day Telegram ships a new variant. Only the discriminator
  survives: no variant was populated, so the other fields of the unknown object are
  not kept and are not written back. The remaining five unions have no custom encoder
  and are unchanged.
- Fix: a tagged object without a discriminator (`{}`, or a `ChatMember` without
  `status`) is rejected by `UnmarshalJSON` in all fourteen unions. It is a malformed
  value rather than a variant from a future release, and `MarshalJSON` rejects an
  empty `Type` on the way back out, so accepting it would produce values that decode
  but cannot be encoded again. For `RichText` an empty `Type` is also its plain-string
  form, so `{"text":"hi"}` would otherwise have decoded to an empty string.
- Fix: `ReactionType.MarshalJSON` handles `paid`. The variant has been decodable since
  Bot API 7.6 but had no marshal case, so a paid reaction read from an update could not
  be encoded back, e.g. into `setMessageReaction`. All three `ReactionType` variants now
  go through the shared `marshalVariant`, so a `Type` set without its variant pointer
  returns an error instead of panicking inside `encoding/json`.
- Fix: `getUpdates` decodes each update on its own. An update that still fails to
  decode is reported through the errors handler with its `update_id` and its raw
  payload, the offset moves past it, and the rest of the batch is delivered. When the
  last update of a batch has no readable `update_id` (an unparsable id, a `null`
  element, an object without the field) the offset cannot move and the same batch comes
  back, so the poll backs off (100ms..5s, one step per request) as it does on a failed
  request, instead of re-requesting it in a tight loop. Such an element is reported
  and never delivered, and no longer resets the offset to zero.

## v1.25.0 (2026-09-01)

- Fix: attachments nested in a rich message are uploaded. `buildRequestForm` had
  no case for `InputRichMessage`, so the field fell through to a plain
  `json.Marshal` and the `attach://` references in `InputRichMessage.Media` and
  in the media `InputRichBlock*` blocks were serialized without their file parts,
  leaving Telegram nothing to resolve them against (#298).
- Fix: the thumbnail of an `InputMedia` is uploaded. `InputFileUpload` nested in
  an `InputMediaVideo`, `InputMediaAnimation`, `InputMediaAudio`,
  `InputMediaDocument` or `InputPaidMediaVideo` was encoded as `"@<filename>"`,
  which is not a Bot API reference, and no file part was written, so the
  thumbnail was silently dropped by Telegram. It is now marshalled as
  `attach://<filename>` and uploaded under that name. `InputFileUpload.MarshalJSON`
  emits the same reference everywhere; at the top level of a request the field is
  still sent as its own form part, so that path is unchanged.
- Fix: a typed nil `InputFile` or `InputMedia` no longer panics while the form is
  built. A typed nil in a top level `InputFile` field, in `InputMedia` /
  `InputPaidMedia` (single or slice) or in `InputRichMessage.Media` is reported as
  an error, and a typed nil thumbnail nested in an `InputMedia` is omitted from
  the encoded media instead of being sent as a `null` the Bot API rejects.
- Fix: a nested `InputFileUpload` with an empty `Filename` is rejected. `Filename`
  is the `attach://` reference and the part name, so an empty one produced
  `"thumbnail":"attach://"` and an opaque `Bad Request` from Telegram.
- Fix: `InputFileUpload.MarshalJSON` and `InputFileString.MarshalJSON` escape
  their value instead of concatenating it into a JSON string. A `Filename` or a
  `file_id` containing a quote or a backslash produced invalid JSON, failing the
  request after the file parts had already been streamed.
- [BREAKING] Fix: two different files sharing a part name are rejected with an
  error instead of both being written. The name of a part is what an `attach://`
  reference resolves against, so a duplicate — most easily two thumbnails with
  the same `Filename` — silently made Telegram resolve both references to the
  first file. One file referenced from several entries under a single name still
  works: the part is written once and reused. A file part and a form field of the
  same name are the same ambiguity and are rejected too. A request that built
  before can now fail early, most visibly when an `attach://` name matches the
  name of a form field, e.g. `attach://media` in `sendMediaGroup`,
  `editMessageMedia` or `sendPaidMedia`.

## v1.24.0 (2026-08-26)

- Support Bot API 10.3 (August 24, 2026 update):
  - Rich Messages: new `RichMessageButton`; `RichTextButton` (via the `RichText`
    union); `RichBlockButtons`, `RichBlockExpandableBlockQuotation`,
    `RichBlockDocument` and their `InputRichBlock*` counterparts (via the
    `RichBlock` / `InputRichBlock` unions); `is_compact` on `RichBlockTable` and
    `InputRichBlockTable`; `tg://document?id=` links for `InputRichMessageMedia`.
  - Ephemeral Messages: new `EphemeralMessageParameters` (with
    `replace_callback_query_message`), sent as `ephemeral_message_parameters` by
    the 13 send methods and `sendRichMessage`; `rich_message` on
    `editEphemeralMessageText` (and `text` made optional);
    `show_caption_above_media` on `editEphemeralMessageCaption`; upload of new
    files in `editEphemeralMessageMedia`; `can_send_welcome_messages` on
    `ChatAdministratorRights`, `ChatMemberAdministrator` and `promoteChatMember`.
  - Reply markup: new `DisabledButton` with the `disabled` field on
    `InlineKeyboardButton`; `force_reply` on `InlineKeyboardMarkup` and
    `ReplyKeyboardMarkup`.
  - General: `can_stop` and `keep_on_stop` on `sendMessageDraft` and
    `sendRichMessageDraft`; new `MessageGenerationStopped` with the
    `stopped_message_generation` field on `Update` (and the matching
    allowed-update constant); new `CommunityChatJoined` with
    `community_chat_joined` on `Message`; `text`, `entities` and `is_private` on
    `UniqueGiftInfo`.
- Fix: `attach://` with a nil reader returns an error instead of panicking.
  `addFormFieldInputMediaItem` and `addFormFieldInputStickerSlice` copied the
  reader without checking it, and since the form is built in a goroutine with no
  recover, a missing `MediaAttachment` or `StickerAttachment` took the process
  down instead of failing the call (#296).
- Fix: `can_post_stories`, `can_edit_stories` and `can_delete_stories` are no
  longer marked `omitempty` on `ChatAdministratorRights` and
  `ChatMemberAdministrator`. They are required fields in the Bot API, so they
  are now always sent, matching the rest of the required rights in those types.
  The parameters of the same name on `promoteChatMember` are optional and are
  unchanged.
- Fix: the `getUpdates` loop honours `retry_after` on a 429 instead of its own
  backoff, which starts at 100ms, doubles and caps at 5s. When Telegram asked
  for a longer wait, the bot retried early and earned further 429s (#289).
- [BREAKING] Fix: `Message.ReplyToStore` was tagged `reply_to_store`, a typo of
  the Bot API field `reply_to_story`, so it was never unmarshalled. The field is
  renamed to `ReplyToStory` (#287).
- [BREAKING] Fix: `BusinessBotRights.CanDeleteOutgoingMessages` was tagged
  `can_delete_outgoing_messages`, which does not exist in the Bot API. The right
  was dropped on unmarshal and emitted under a key Telegram ignores. The field is
  renamed to `CanDeleteSentMessages` with the correct
  `can_delete_sent_messages` tag (#286).
- [BREAKING] `ReceiverUserID` and `CallbackQueryID` are removed from the send
  method params (`SendMessageParams`, `SendPhotoParams`, ...); Bot API 10.3
  replaced them with `EphemeralMessageParameters`.

## v1.23.0 (2026-08-03)

- Support Bot API 10.2 (July 14, 2026 update):
  - Rich Messages: new `InputRichMessageMedia`, `InputMediaVoiceNote`, the 21
    `InputRichBlock*` block types (via the `InputRichBlock` tagged union) and
    `InputRichBlockListItem`; added `blocks` and `media` fields to
    `InputRichMessage`.
  - Ephemeral Messages: new methods `editEphemeralMessageText`,
    `editEphemeralMessageMedia`, `editEphemeralMessageCaption`,
    `editEphemeralMessageReplyMarkup`, `deleteEphemeralMessage`; added
    `receiver_user_id` and `callback_query_id` params to the 13 send methods;
    `is_ephemeral` on `BotCommand`; `receiver_user` and `ephemeral_message_id`
    on `Message`; `ephemeral_message_id` on `ReplyParameters` (and `message_id`
    made optional).
  - Communities: new `Community`, `CommunityChatAdded`, `CommunityChatRemoved`;
    `community_chat_added` / `community_chat_removed` on `Message`; `community`
    on `ChatFullInfo`.
  - General: new `BotSubscriptionUpdated` with the `subscription` field on
    `Update` (and `subscription` allowed-update constant).
- Fix: `InputMedia` values now implement `json.Marshaler`, so the required `type`
  discriminator is kept when they are encoded through a plain `json.Marshal`
  (e.g. nested inside a rich message). Previously `type` was only emitted by
  `MarshalInputMedia`, which nested values never reached.
- Fix: `MarshalJSON` on the `InputRichBlock`, `RichBlock` and `RichText` tagged
  unions returns an error instead of panicking when `Type` is set without its
  matching variant pointer, and reports an unknown `Type` as unsupported rather
  than as a missing variant. (Since v1.26.0 an unknown `Type` is not an error on
  either side.)
- Fix: marshaling those unions no longer writes the discriminator back into the
  caller's variant. The `type` field is stamped on a copy, so encoding has no
  side effects and the same value can be encoded from several goroutines.
- Fix: `EditMessageCaptionParams.ShowCaptionAboveMedia` was sent under the field
  name `k` instead of `show_caption_above_media`, so it never took effect.

## v1.22.0 (2026-06-30)

- Support Bot API 10.1 (June 11, 2026 update) — Rich Messages:
  - Methods: `sendRichMessage`, `sendRichMessageDraft`, and a `rich_message`
    parameter on `editMessageText`.
  - Send types: `InputRichMessage` (carries `<tg-thinking>` for reasoning),
    `InputRichMessageContent`.
  - Receive types: `RichMessage` (+ `rich_message` field on `Message`), the
    `RichBlock` union (21 blocks incl. `RichBlockThinking`) and the polymorphic
    `RichText` union (string | array | 25 tagged variants), plus `RichBlockCaption`,
    `RichBlockListItem`, `RichBlockTableCell`.

## v1.21.0 (2026-05-22)

- Support Bot API 9.6 & 10.0, multipart fixes — closes #279 #280, fixes #273 #274 #271 #277 (#281)

## v1.20.0 (2026-03-19)

- resolve issues #242, #245, #261, #262 
- support Bot API 9.5 (#263) 

## v1.19.0 (2026-02-12)

- support API 9.4 (February 9, 2026 update)
  - Bot Profile Management:
    - Added `setMyProfilePhoto` and `removeMyProfilePhoto` methods
  - Forum Topics in Private Chats:
    - Added `allows_users_to_create_topics` field to User
    - Added `is_name_implicit` field to ForumTopic and ForumTopicCreated
  - Colored Buttons:
    - Added `style` and `icon_custom_emoji_id` fields to KeyboardButton and InlineKeyboardButton
  - Video Quality:
    - Added VideoQuality type and `qualities` field to Video
  - Chat Owner Events:
    - Added ChatOwnerLeft and ChatOwnerChanged types
    - Added `chat_owner_left` and `chat_owner_changed` fields to Message
  - User Profile Audios:
    - Added UserProfileAudios type and `getUserProfileAudios` method
    - Added `first_profile_audio` field to ChatFullInfo
  - Gifts:
    - Added `rarity` field to UniqueGiftModel
    - Added `is_burned` field to UniqueGift
  - Miscellaneous:
    - Added `repostStory` method
    - Added UserRating type and `rating` field to ChatFullInfo
    - Added `completed_by_chat` field to ChecklistTask
    - Added `message_effect_id` to ForwardMessageParams and CopyMessageParams

## v1.18.0 (2026-01-23)

- support API 9.3 (December 31, 2025 update)
  - Topics in private chats:
    - Added `has_topics_enabled` field to User
  - Gifts:
    - Added `getUserGifts` and `getChatGifts` methods
    - Replaced `last_resale_star_count` with `last_resale_currency` and `last_resale_amount` in UniqueGiftInfo
    - Replaced `exclude_limited` with `exclude_limited_upgradable` and `exclude_limited_non_upgradable` in getBusinessAccountGifts
    - Added `gift_upgrade_sent` field to Message
    - Added `gift_id`, `is_from_blockchain`, `is_premium`, `colors` fields to UniqueGift
    - Added `personal_total_count`, `personal_remaining_count`, `is_premium`, `has_colors`, `background`, `unique_gift_variant_count` fields to Gift
    - Added `is_upgrade_separate`, `unique_gift_number` fields to GiftInfo and OwnedGiftRegular
    - Added `gifts_from_channels` field to AcceptedGiftTypes
    - Added GiftBackground and UniqueGiftColors types
    - Added `unique_gift_colors`, `paid_message_star_count` fields to ChatFullInfo
  - Streaming:
    - Added `sendMessageDraft` method for streaming partial messages

## v1.17.0 (2025-08-18)

- api 9.2 (#207) 
- fix: hide token from logs (#206) 
- use io.Pipe for build request (#205)
- 🛠️ fix: models.InputSticker model handling/usage (#201)
- style: replace empty `interface{}` with `any` (#200) 

## v1.16.0 (2025-07-08)

- support API 9.1 (#194)

## v1.15.0 (2025-04-29)

- support API 9.0 (#176)
- fix json 'omitempty' fields for message struct - pinned_message/pinned_message (#175) 
- Add MessageEntity Types (#169) 
- fix: rawRequest - use errorsHandler for error on close resp body (#170) 

## v1.14.2 (2025-02-12)

- add `MatchTypeCommand` and `MatchTypeCommandStartOnly`
- updated UploadStickerFile method to match Telegram Bot API (#165)

## v1.14.1 (2025-02-12)

- remove ci args for use default config
- make MaskPosition optional 
- Add check for nil in addFormFieldInputFileUpload (#161) 
- Change type of Stickers field in CreateNewStickerSetParams struct (#160)

## v1.14.0 (2025-02-12)
 
- support API 8.3 

## v1.13.3 (2025-01-11)

- add option `WithInitialOffset(offset int64)` - allows to set initial offset for getUpdates method

## v1.13.2 (2025-01-11)

- change field type `WebAppUser.ID` from `int` to `int64`

## v1.13.1 (2025-01-10)

- add method `bot.ID() int64`
- add method `bot.Token() string`

## v1.13.0 (2025-01-10)

- support API 8.2 (#144)
- fix unmarshal ChatBackground 
- ValidateWebappRequest - now returns model WebAppUser (#143)

## v1.12.1 (2024-12-19)

- add handler type for photo captions (#138)

## v1.12.0 (2024-12-19)

- support API v8.1

## v1.11.1 (2024-11-21)

- fix CreateNewStickerSetParams (#132) 

## v1.11.0 (2024-11-18)

- support API v8.0

## v1.10.1 (2024-11-08)

- Fix arm64 panic (#130) 

## v1.10.0 (2024-10-31)

- support API v7.11

## v1.9.1 (2024-10-21)

- fix unmarshal `ChatBackground` type (#126)

## v1.9.0 (2024-10-17)

- IMPORTANT! New option `WithNotAsyncHandlers` allows to run handlers in the main goroutine. Now, by default, all handlers are run in separate goroutines.

## v1.8.4 (2024-10-10)

- add method GetBusinessConnection (#123)

## v1.8.3 (2024-10-07)

- add function `bot.SetToken`
- update GitHub action versions

## v1.8.2 (2024-09-23)

- change field type `FromChatID` from string to any for `ForwardMessageParams`, `ForwardMessagesParams`, `CopyMessageParams` and `CopyMessagesParams` params  

## v1.8.1 (2024-09-16)

- change handlers map to slice (#115) 
- feat: Ability to process updates across multiple gorutines (#112)
- add 'HandlerTypeCallbackQueryGameShortName' (#108)
- feat: add middlewares for handler (#105)

## v1.8.0 (2024-09-13)

- support API v7.10
- change type for field Type in models.Chat and models.ChatFullInfo from `string` to `models.ChatType`
- add consts for ChatType
  - models.ChatTypePrivate
  - models.ChatTypeGroup
  - models.ChatTypeSupergroup
  - models.ChatTypeChannel


## v1.7.3 (2024-09-10)

- Fix findHandler behavior

## v1.7.2 (2024-08-23)

- fix: pass error with `%w` instead `%v` after rawRequest

## v1.7.1 (2024-08-22)

- add option `UseTestEnvironment` for use test environment in API requests

## v1.7.0 (2024-08-14)

- support API v7.9

## v1.6.1 (2024-07-25)

- add ValidateWebappRequest func for validate MiniApp requests

## v1.6.0 (2024-07-18)

- support API v7.6, 7.7
- add const `models.ParseModeMarkdownV1`

## v1.5.0 (2024-06-24)

- support API v7.5

## v1.4.1 (2024-06-19)

- fix: getGameHighScores returns an array of high scores instead of a single object (#94)  
- Use any type for ChatID in SetGameScoreParams and GetGameHighScoreParams (#88)

## v1.4.0 (2024-05-29)

- support API v7.4

## v1.3.1 (2024-05-22)

- add Marshal functions for struct with many types
  - ChatBoostSource
  - ChatBackground
  - ChatMember
  - MenuButton
  - MaybeInaccessibleMessage
  - ReactionType
  - MessageOrigin

## v1.3.0 (2024-05-20)

- support API v7.3

## v1.2.2 (2024-04-25)

- fix race in test 
- add example inline_keyboard_multiselect 

## v1.2.1 (2024-04-03)

- Added error handling for specific error codes (#69) 
- fix: exit from waitUpdates function when context is terminated (#75) 

## v1.2.0 (2024-04-02)

- support API v7.2
- remove worker pool
- add option `WithUpdatesChannelCap`

## v1.1.7 (2024-03-11)

- add error `ErrorForbidden` for responses with error code 403
- fix CopyMessages capture response 
- ForwardMessages properly unmarshal result (#68) 

## v1.1.6 (2024-03-05)

- ForwardMessages return slice of MessageID (#66)

## v1.1.5 (2024-03-04)

- add option WithAllowedUpdates (#65)

## v1.1.4 (2024-02-27)

- fix `CallbackQuery.Message` field type from `InaccessibleMessage` to `MaybeInaccessibleMessage`

## v1.1.3 (2024-02-22)

- fix json tag for DeleteMessagesParams.MessageIDs

## v1.1.2 (2024-02-21)

- fix SetMessageReaction marshal func, fix get response for this method

## v1.1.1 (2024-02-21)

- fix typo in json tag `models.UsersShared` for field UserIDs 

## v1.1.0 (2024-02-19)

- support API v7.1

## v1.0.1 (2024-01-15)

- fix: add 'omitempty' to LinkPreviewOptions.URL

## v1.0.0 (2024-01-10)

- support API v7.0

## v0.8.3 (2023-12-07)

- Fix typo for setChatDescription params (#49)
- add example handler_match_func
- add function bot.FileDownloadLink

## v0.8.2 (2023-10-16)

- add missed field HasSpoiler to InputMedia types

## v0.8.1 (2023-10-09)

- json tag typo fix (#41) vvok12* 

## v0.8.0 (2023-09-28)

- support bot api 6.9 

## v0.7.15 (2023-08-24)

- support bot api 6.8 

## v0.7.14 (2023-08-14)

- update `defaultUpdatesChanCap` from 64 to 1024

## v0.7.13 (2023-06-14)

- revert `v0.7.7` changes

## v0.7.12 (2023-06-13)

- check for empty token on bot init

## v0.7.11 (2023-05-26)

- add missed ChatID to BotCommandScopeChat
- add missed BotCommandScopeChatAdministrators.MarshalCustom

## v0.7.10 (2023-05-22)

- add ChatAction type with consts for `sendChatAction` method

## v0.7.9 (2023-05-16)

- add option `WithSkipGetMe()`

## v0.7.8 (2023-04-26)

- [BUGFIX] fix type of field `Message.ReplyMarkup` (#30)
- improve examples (#31)

## v0.7.7 (2023-04-24)

- change `models.ReplyMarkup` from `any` to interface

## v0.7.6 (2023-04-24)

- support bot api 6.7

## v0.7.5 (2023-04-13)

- add option `WithDebugHandler`

## v0.7.4 (2023-04-10)

- [BUGFIX] change field `SendPollParams.IsAnonymous` to *bool (#26)
- add helpers `bot.True()` and `bot.False()` for define *bool values

## v0.7.3 (2023-04-05)

- make `bot.ProcessUpdate` public 

## v0.7.2 (2023-04-03)

- fix copyMessage method (#24)

## v0.7.1 (2023-03-20)

- fix field name in MenuButtonWebApp #21

## v0.7.0 (2023-03-14)

- support bot api 6.6

## v0.6.0 (2023-03-01)

- [BREAKING] change UserID field type in methods params and models from `int` to `int64` #19

## v0.5.1 (2023-02-10)

- [BUGFIX] send http.NoBody if all params fields are empty. For example, method `getMyCommands` has not required fields

## v0.5.0 (2023-02-06)

- support bot api 6.5 

## v0.4.3 (2023-02-05)

- [BUGFIX] SendChatAction now calls `sendChatAction` instead `sendDice`

## v0.4.2 (2023-01-30)

- [BUGFIX] change field Thumb to InputFile type

## v0.4.1 (2023-01-19)

- add func `EscapeMarkdownUnescaped` for escape only unescaped symbols

## v0.4.0 (2023-01-13)

- [BREAKING] change some types from `int` to `int64` #11

## v0.3.4 (2023-01-10)

- support bot api 6.4

## v0.3.3 (2022-12-28)

- add `RegisterHandlerMatchFunc` 

## v0.3.2 (2022-11-28)

- fix field type SendDocumentParams.Document from string to InputFile, add example

## v0.3.1 (2022-11-05)

- support bot api 6.3

## v0.3.0 (2022-10-14)

- **[API CHANGE]** method New now call `getMe` after init and returns error as second result on fail

## v0.2.2 (2022-08-23)

- support bot api v6.2

## v0.2.1 (2022-07-08)

- support bot api v6.1

## v0.2.0 (2022-05-06)

- change API. Use bot funcs instead of`methods` package.

## v0.1.1 (2022-05-02)

- add webhook support
- API refactoring
  - use bot.GetUpdates() instead of bot.Start()

## v0.1.0 (2022-05-02)

- initial release
