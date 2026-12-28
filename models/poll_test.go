package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInputPollOptionMarshalJSON_embedsInputMediaType(t *testing.T) {
	opt := InputPollOption{
		Text: "opt",
		Media: &InputMediaPhoto{
			Media: "AgACAgIAAxkBAAIC",
		},
	}
	b, err := json.Marshal(opt)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, `"type":"photo"`) {
		t.Fatalf("expected type photo in JSON: %s", s)
	}
}

func TestPollMedia_Link(t *testing.T) {
	var media PollMedia
	if err := json.Unmarshal([]byte(`{"link":{"url":"https://example.com"}}`), &media); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if media.Link == nil || media.Link.URL != "https://example.com" {
		t.Fatalf("link = %+v, want URL https://example.com", media.Link)
	}
}
