package models

import (
	"encoding/json"
	"testing"
)

// TestUniqueGiftInfo_Text verifies the 10.3 text, entities and is_private fields decode.
func TestUniqueGiftInfo_Text(t *testing.T) {
	src := `{"gift":{"gift_id":"g","base_name":"b","name":"n","number":1},"origin":"transfer","text":"hi","entities":[{"type":"bold","offset":0,"length":2}],"is_private":true}`
	var info UniqueGiftInfo
	if err := json.Unmarshal([]byte(src), &info); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if info.Text != "hi" {
		t.Fatalf("text = %q", info.Text)
	}
	if len(info.Entities) != 1 || info.Entities[0].Type != "bold" {
		t.Fatalf("entities not decoded: %+v", info.Entities)
	}
	if !info.IsPrivate {
		t.Fatal("is_private not decoded")
	}
}

// TestAcceptedGiftTypes_MarshalJSON_False verifies false values are sent: setBusinessAccountGiftSettings
// rejects a missing premium_subscription and reads a missing gifts_from_channels as true.
func TestAcceptedGiftTypes_MarshalJSON_False(t *testing.T) {
	data, err := json.Marshal(AcceptedGiftTypes{})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	want := `{"unlimited_gifts":false,"limited_gifts":false,"unique_gifts":false,"premium_subscription":false,"gifts_from_channels":false}`
	if string(data) != want {
		t.Fatalf("got %s, want %s", data, want)
	}
}

// TestChatFullInfo_AcceptedGiftTypes verifies premium_subscription decodes and is kept when encoded back.
func TestChatFullInfo_AcceptedGiftTypes(t *testing.T) {
	src := `{"unlimited_gifts":true,"limited_gifts":true,"unique_gifts":true,"premium_subscription":true,"gifts_from_channels":true}`
	var chat ChatFullInfo
	if err := json.Unmarshal([]byte(`{"id":1,"type":"private","accepted_gift_types":`+src+`}`), &chat); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	data, err := json.Marshal(chat.AcceptedGiftTypes)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(data) != src {
		t.Fatalf("got %s, want %s", data, src)
	}
}
