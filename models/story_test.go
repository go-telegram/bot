package models

import (
	"encoding/json"
	"testing"
)

func TestStoryArea_MarshalType(t *testing.T) {
	cases := []struct {
		name string
		area StoryAreaType
		want string
	}{
		{
			name: "location",
			area: StoryAreaType{Type: StoryAreaTypeTypeLocation, StoryAreaTypeLocation: &StoryAreaTypeLocation{Latitude: 1.5, Longitude: 2.5}},
			want: `{"type":"location","latitude":1.5,"longitude":2.5}`,
		},
		{
			name: "suggested_reaction",
			area: StoryAreaType{Type: StoryAreaTypeTypeSuggestedReaction, StoryAreaTypeSuggestedReaction: &StoryAreaTypeSuggestedReaction{
				ReactionType: ReactionType{Type: ReactionTypeTypeEmoji, ReactionTypeEmoji: &ReactionTypeEmoji{Emoji: "👍"}},
			}},
			want: `{"type":"suggested_reaction","reaction_type":{"type":"emoji","emoji":"👍"}}`,
		},
		{
			name: "link",
			area: StoryAreaType{Type: StoryAreaTypeTypeLink, StoryAreaTypeLink: &StoryAreaTypeLink{URL: "https://example.com"}},
			want: `{"type":"link","url":"https://example.com"}`,
		},
		{
			name: "weather",
			area: StoryAreaType{Type: StoryAreaTypeTypeWeather, StoryAreaTypeWeather: &StoryAreaTypeWeather{Temperature: 20, Emoji: "☀️", BackgroundColor: 255}},
			want: `{"type":"weather","temperature":20,"emoji":"☀️","background_color":255}`,
		},
		{
			name: "unique_gift",
			area: StoryAreaType{Type: StoryAreaTypeTypeUniqueGift, StoryAreaTypeUniqueGift: &StoryAreaTypeUniqueGift{Name: "gift"}},
			want: `{"type":"unique_gift","name":"gift"}`,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, err := json.Marshal(StoryArea{Type: c.area})
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				Type json.RawMessage `json:"type"`
			}
			if err := json.Unmarshal(out, &got); err != nil {
				t.Fatal(err)
			}
			if string(got.Type) != c.want {
				t.Fatalf("type = %s, want %s", got.Type, c.want)
			}

			var back StoryAreaType
			if err := json.Unmarshal(got.Type, &back); err != nil {
				t.Fatalf("encoded type does not decode: %v", err)
			}
			if back.Type != c.area.Type {
				t.Fatalf("decoded type %q, want %q", back.Type, c.area.Type)
			}
		})
	}
}

func TestStoryAreaType_MarshalNilVariant(t *testing.T) {
	if _, err := json.Marshal(StoryAreaType{Type: StoryAreaTypeTypeLink}); err == nil {
		t.Fatal("expected an error for a Type without its variant")
	}
}

func TestStoryAreaType_MarshalDoesNotMutate(t *testing.T) {
	link := &StoryAreaTypeLink{URL: "https://example.com"}
	if _, err := json.Marshal(StoryAreaType{Type: StoryAreaTypeTypeLink, StoryAreaTypeLink: link}); err != nil {
		t.Fatal(err)
	}
	if link.Type != "" {
		t.Fatalf("variant Type = %q after marshal, want it unchanged", link.Type)
	}
}
