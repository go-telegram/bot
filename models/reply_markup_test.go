package models

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestInlineKeyboardButton_Disabled verifies a disabled button is encoded as an
// empty object, which is how Telegram represents DisabledButton.
func TestInlineKeyboardButton_Disabled(t *testing.T) {
	out, err := json.Marshal(InlineKeyboardButton{Text: "Off", Disabled: &DisabledButton{}})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if want := `{"text":"Off","disabled":{}}`; string(out) != want {
		t.Fatalf("got %s, want %s", out, want)
	}
}

// TestInlineKeyboardMarkup_ForceReply verifies the 10.3 force_reply flag is sent
// only when set.
func TestInlineKeyboardMarkup_ForceReply(t *testing.T) {
	out, err := json.Marshal(InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{}, ForceReply: true})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(out), `"force_reply":true`) {
		t.Fatalf("missing force_reply in %s", out)
	}

	out, _ = json.Marshal(InlineKeyboardMarkup{InlineKeyboard: [][]InlineKeyboardButton{}})
	if strings.Contains(string(out), `"force_reply"`) {
		t.Fatalf("force_reply should be omitted when false: %s", out)
	}
}

// TestReplyKeyboardMarkup_ForceReply verifies the 10.3 force_reply flag is sent
// only when set.
func TestReplyKeyboardMarkup_ForceReply(t *testing.T) {
	out, err := json.Marshal(ReplyKeyboardMarkup{Keyboard: [][]KeyboardButton{}, ForceReply: true})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(out), `"force_reply":true`) {
		t.Fatalf("missing force_reply in %s", out)
	}

	out, _ = json.Marshal(ReplyKeyboardMarkup{Keyboard: [][]KeyboardButton{}})
	if strings.Contains(string(out), `"force_reply"`) {
		t.Fatalf("force_reply should be omitted when false: %s", out)
	}
}

// TestKeyboardButtonRequest_FalseRestrictions verifies that an explicit false
// restriction is sent: for these fields Telegram treats false (request regular
// users, non-forum chats, ...) differently from an omitted field (no
// restriction), so they must be pointers like KeyboardButtonRequestUser's.
func TestKeyboardButtonRequest_FalseRestrictions(t *testing.T) {
	no := false
	out, err := json.Marshal(KeyboardButtonRequestUsers{
		RequestID:     1,
		UserIsBot:     &no,
		UserIsPremium: &no,
	})
	if err != nil {
		t.Fatalf("marshal users: %v", err)
	}
	if want := `{"request_id":1,"user_is_bot":false,"user_is_premium":false}`; string(out) != want {
		t.Fatalf("users: got %s, want %s", out, want)
	}

	out, err = json.Marshal(KeyboardButtonRequestChat{
		RequestID:       1,
		ChatIsForum:     &no,
		ChatHasUsername: &no,
		ChatIsCreated:   &no,
		BotIsMember:     &no,
	})
	if err != nil {
		t.Fatalf("marshal chat: %v", err)
	}
	want := `{"request_id":1,"chat_is_channel":false,"chat_is_forum":false,"chat_has_username":false,"chat_is_created":false,"bot_is_member":false}`
	if string(out) != want {
		t.Fatalf("chat: got %s, want %s", out, want)
	}

	// Unset restrictions stay omitted.
	out, _ = json.Marshal(KeyboardButtonRequestUsers{RequestID: 1})
	if string(out) != `{"request_id":1}` {
		t.Fatalf("unset users restrictions should be omitted: %s", out)
	}
}
