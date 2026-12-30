package bot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"

	"github.com/go-telegram/bot/models"
)

type httpClient struct {
	resp      string
	reqPath   string
	reqFields map[string]string
	reqFiles  map[string]string // multipart file parts by name, with expected content
	absent    []string
	present   []string
	emptyBody bool
	t         *testing.T
}

func (c *httpClient) Do(req *http.Request) (*http.Response, error) {
	if c.reqPath != "" && req.URL.Path != c.reqPath {
		return nil, fmt.Errorf("invalid request path %q, expect %q", req.URL.Path, c.reqPath)
	}
	if c.emptyBody {
		if req.ContentLength != 0 || req.Header.Get("Content-Type") != "" {
			c.t.Errorf("expected empty body, content-type %q length %d", req.Header.Get("Content-Type"), req.ContentLength)
			return nil, fmt.Errorf("expected empty body")
		}
	}
	if c.reqFields != nil {
		for k, v := range c.reqFields {
			if v != req.FormValue(k) {
				c.t.Errorf("invalid field %q value %q, expect %q", k, req.FormValue(k), v)
				return nil, fmt.Errorf("invalid field %q value %q, expect %q", k, req.FormValue(k), v)
			}
		}
	}
	if len(c.absent) > 0 || len(c.present) > 0 {
		if err := req.ParseMultipartForm(32 << 20); err != nil {
			c.t.Errorf("parse form: %v", err)
			return nil, fmt.Errorf("parse form: %w", err)
		}
		for _, name := range c.absent {
			if _, ok := req.MultipartForm.Value[name]; ok {
				c.t.Errorf("field %q must be absent, got %q", name, req.MultipartForm.Value[name])
				return nil, fmt.Errorf("field %q must be absent", name)
			}
		}
		for _, name := range c.present {
			if _, ok := req.MultipartForm.Value[name]; !ok {
				c.t.Errorf("field %q must be present", name)
				return nil, fmt.Errorf("field %q must be present", name)
			}
		}
	}
	for k, v := range c.reqFiles {
		f, _, err := req.FormFile(k)
		if err != nil {
			c.t.Errorf("missing file %q: %v", k, err)
			return nil, fmt.Errorf("missing file %q: %w", k, err)
		}
		data, _ := io.ReadAll(f)
		if string(data) != v {
			c.t.Errorf("invalid file %q content %q, expect %q", k, data, v)
			return nil, fmt.Errorf("invalid file %q content %q, expect %q", k, data, v)
		}
	}

	resp := &http.Response{}
	resp.Body = io.NopCloser(bytes.NewReader([]byte(`{"ok":true,"result":` + c.resp + `}`)))
	resp.StatusCode = http.StatusOK
	return resp, nil
}

func assertNoErr(t *testing.T, err error) {
	if err != nil {
		t.Errorf("unexpected error %v", err)
	}
}

func assertTrue(t *testing.T, v bool) {
	if !v {
		t.Errorf("unexpected not true")
	}
}

func assertEqualString(t *testing.T, v, e string) {
	if v != e {
		t.Errorf("strings is not equals, value %q, expect %q", v, e)
	}
}

func assertEqualInt(t *testing.T, v, e int) {
	if v != e {
		t.Errorf("ints is not equals, value %d, expect %d", v, e)
	}
}

func TestBot_Methods(t *testing.T) {
	t.Parallel()

	t.Run("SetWebhook", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"url":             "https://domain.com",
			"ip_address":      "1.2.3.4",
			"max_connections": "1",
		}}
		b := &Bot{client: c}
		resp, err := b.SetWebhook(context.Background(), &SetWebhookParams{
			URL:            "https://domain.com",
			IPAddress:      "1.2.3.4",
			MaxConnections: 1,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("GetWebhookInfo", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"url":"https://domain.com"}`}
		b := &Bot{client: c}
		resp, err := b.GetWebhookInfo(context.Background())
		assertNoErr(t, err)
		assertEqualString(t, resp.URL, "https://domain.com")
	})

	t.Run("DeleteWebhook", func(t *testing.T) {
		c := &httpClient{t: t, resp: "true", reqFields: map[string]string{
			"drop_pending_updates": "true",
		}}
		b := &Bot{client: c}
		resp, err := b.DeleteWebhook(context.Background(), &DeleteWebhookParams{
			DropPendingUpdates: true,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("GetMe", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"id":1,"is_bot":true,"first_name":"Bot","username":"foo","supports_inline_queries":true,"has_topic_sidebar":true}`}
		b := &Bot{client: c}
		resp, err := b.GetMe(context.Background())
		assertNoErr(t, err)
		assertEqualString(t, resp.Username, "foo")
		if !resp.SupportsInlineQueries || !resp.HasTopicSidebar {
			t.Fatalf("%+v", resp)
		}
	})

	t.Run("Logout", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`}
		b := &Bot{client: c}
		resp, err := b.Logout(context.Background())
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("Close", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`}
		b := &Bot{client: c}
		resp, err := b.Close(context.Background())
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SendMessage", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"text": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.SendMessage(context.Background(), &SendMessageParams{
			Text: "foo",
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("ForwardMessage", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"message_id": "42",
		}}
		b := &Bot{client: c}
		resp, err := b.ForwardMessage(context.Background(), &ForwardMessageParams{
			MessageID: 42,
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("CopyMessage", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"message_id":12}`, reqFields: map[string]string{
			"message_id": "42",
		}}
		b := &Bot{client: c}
		resp, err := b.CopyMessage(context.Background(), &CopyMessageParams{
			MessageID: 42,
		})
		assertNoErr(t, err)
		assertEqualInt(t, 12, resp.ID)
	})

	t.Run("SendPhoto", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"caption": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.SendPhoto(context.Background(), &SendPhotoParams{
			Caption: "foo",
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("SendAudio", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"caption": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.SendAudio(context.Background(), &SendAudioParams{
			Caption: "foo",
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("SendDocument", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"caption": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.SendDocument(context.Background(), &SendDocumentParams{
			Caption: "foo",
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("SendVideo", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"caption": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.SendVideo(context.Background(), &SendVideoParams{
			Caption: "foo",
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("SendAnimation", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"caption": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.SendAnimation(context.Background(), &SendAnimationParams{
			Caption: "foo",
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("SendVoice", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"caption": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.SendVoice(context.Background(), &SendVoiceParams{
			Caption: "foo",
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("SendVideoNote", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"thumbnail": `foo`,
		}}
		b := &Bot{client: c}
		resp, err := b.SendVideoNote(context.Background(), &SendVideoNoteParams{
			Thumbnail: &models.InputFileString{Data: "foo"},
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("SendMediaGroup", func(t *testing.T) {
		c := &httpClient{t: t, resp: `[{"caption":"bar"}]`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SendMediaGroup(context.Background(), &SendMediaGroupParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp[0].Caption)
	})

	t.Run("SendLocation", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SendLocation(context.Background(), &SendLocationParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("EditMessageLiveLocation", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.EditMessageLiveLocation(context.Background(), &EditMessageLiveLocationParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("StopMessageLiveLocation", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.StopMessageLiveLocation(context.Background(), &StopMessageLiveLocationParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("SendVenue", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SendVenue(context.Background(), &SendVenueParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("SendContact", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SendContact(context.Background(), &SendContactParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("SendPoll", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SendPoll(context.Background(), &SendPollParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("SendDice", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"bar"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SendDice(context.Background(), &SendDiceParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Text)
	})

	t.Run("SendChatAction", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SendChatAction(context.Background(), &SendChatActionParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("GetUserProfilePhotos", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"total_count":12}`, reqFields: map[string]string{
			"user_id": "234",
		}}
		b := &Bot{client: c}
		resp, err := b.GetUserProfilePhotos(context.Background(), &GetUserProfilePhotosParams{
			UserID: 234,
		})
		assertNoErr(t, err)
		assertEqualInt(t, 12, resp.TotalCount)
	})

	t.Run("GetFile", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"file_id":"123"}`, reqFields: map[string]string{
			"file_id": "234",
		}}
		b := &Bot{client: c}
		resp, err := b.GetFile(context.Background(), &GetFileParams{
			FileID: "234",
		})
		assertNoErr(t, err)
		assertEqualString(t, "123", resp.FileID)
	})

	t.Run("BanChatMember", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.BanChatMember(context.Background(), &BanChatMemberParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("UnbanChatMember", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.UnbanChatMember(context.Background(), &UnbanChatMemberParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("RestrictChatMember", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.RestrictChatMember(context.Background(), &RestrictChatMemberParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("PromoteChatMember", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id":                   "123",
			"can_send_welcome_messages": "true",
		}}
		b := &Bot{client: c}
		resp, err := b.PromoteChatMember(context.Background(), &PromoteChatMemberParams{
			ChatID:                 123,
			CanSendWelcomeMessages: true,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetChatAdministratorCustomTitle", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetChatAdministratorCustomTitle(context.Background(), &SetChatAdministratorCustomTitleParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("BanChatSenderChat", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.BanChatSenderChat(context.Background(), &BanChatSenderChatParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("UnbanChatSenderChat", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.UnbanChatSenderChat(context.Background(), &UnbanChatSenderChatParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetChatPermissions", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetChatPermissions(context.Background(), &SetChatPermissionsParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("ExportChatInviteLink", func(t *testing.T) {
		c := &httpClient{t: t, resp: `"foo"`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.ExportChatInviteLink(context.Background(), &ExportChatInviteLinkParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp)
	})

	t.Run("CreateChatInviteLink", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"name":"foo"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.CreateChatInviteLink(context.Background(), &CreateChatInviteLinkParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Name)
	})

	t.Run("EditChatInviteLink", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"name":"foo"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.EditChatInviteLink(context.Background(), &EditChatInviteLinkParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Name)
	})

	t.Run("RevokeChatInviteLink", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"name":"foo"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.RevokeChatInviteLink(context.Background(), &RevokeChatInviteLinkParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Name)
	})

	t.Run("ApproveChatJoinRequest", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.ApproveChatJoinRequest(context.Background(), &ApproveChatJoinRequestParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("DeclineChatJoinRequest", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.DeclineChatJoinRequest(context.Background(), &DeclineChatJoinRequestParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("AnswerChatJoinRequestQuery", func(t *testing.T) {
		for _, tc := range []struct {
			result models.ChatJoinRequestQueryResult
			want   string
		}{
			{models.ChatJoinRequestQueryResultApprove, "approve"},
			{models.ChatJoinRequestQueryResultDecline, "decline"},
			{models.ChatJoinRequestQueryResultQueue, "queue"},
		} {
			c := &httpClient{
				t:       t,
				resp:    `true`,
				reqPath: "/bot/answerChatJoinRequestQuery",
				reqFields: map[string]string{
					"chat_join_request_query_id": "q1",
					"result":                     tc.want,
				},
			}
			b := &Bot{client: c}
			resp, err := b.AnswerChatJoinRequestQuery(context.Background(), &AnswerChatJoinRequestQueryParams{
				ChatJoinRequestQueryID: "q1",
				Result:                 tc.result,
			})
			assertNoErr(t, err)
			assertTrue(t, resp)
		}
	})

	t.Run("SendChatJoinRequestWebApp", func(t *testing.T) {
		c := &httpClient{
			t:       t,
			resp:    `true`,
			reqPath: "/bot/sendChatJoinRequestWebApp",
			reqFields: map[string]string{
				"chat_join_request_query_id": "q1",
				"web_app_url":                "https://example.com/app",
			},
		}
		b := &Bot{client: c}
		resp, err := b.SendChatJoinRequestWebApp(context.Background(), &SendChatJoinRequestWebAppParams{
			ChatJoinRequestQueryID: "q1",
			WebAppURL:              "https://example.com/app",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetChatPhoto", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetChatPhoto(context.Background(), &SetChatPhotoParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("DeleteChatPhoto", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.DeleteChatPhoto(context.Background(), &DeleteChatPhotoParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetChatTitle", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetChatTitle(context.Background(), &SetChatTitleParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetChatDescription", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetChatDescription(context.Background(), &SetChatDescriptionParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("PinChatMessage", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.PinChatMessage(context.Background(), &PinChatMessageParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("UnpinChatMessage", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.UnpinChatMessage(context.Background(), &UnpinChatMessageParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("UnpinAllChatMessages", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.UnpinAllChatMessages(context.Background(), &UnpinAllChatMessagesParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("LeaveChat", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.LeaveChat(context.Background(), &LeaveChatParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("GetChat", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"title":"foo"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.GetChat(context.Background(), &GetChatParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Title)
	})

	t.Run("GetChatAdministrators", func(t *testing.T) {
		c := &httpClient{t: t, resp: `[]`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.GetChatAdministrators(context.Background(), &GetChatAdministratorsParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualInt(t, 0, len(resp))
	})

	t.Run("GetChatMemberCount", func(t *testing.T) {
		c := &httpClient{t: t, resp: `42`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.GetChatMemberCount(context.Background(), &GetChatMemberCountParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualInt(t, 42, resp)
	})

	t.Run("GetChatMember", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"status":"administrator"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.GetChatMember(context.Background(), &GetChatMemberParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, string(models.ChatMemberTypeAdministrator), string(resp.Type))
	})

	t.Run("SetChatStickerSet", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetChatStickerSet(context.Background(), &SetChatStickerSetParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("GetForumTopicIconStickers", func(t *testing.T) {
		c := &httpClient{t: t, resp: `[]`, reqFields: map[string]string{}}
		b := &Bot{client: c}
		resp, err := b.GetForumTopicIconStickers(context.Background())
		assertNoErr(t, err)
		assertEqualInt(t, 0, len(resp))
	})

	t.Run("CreateForumTopic", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"name":"foo"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.CreateForumTopic(context.Background(), &CreateForumTopicParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Name)
	})

	t.Run("EditForumTopic", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.EditForumTopic(context.Background(), &EditForumTopicParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("CloseForumTopic", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.CloseForumTopic(context.Background(), &CloseForumTopicParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("ReopenForumTopic", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.ReopenForumTopic(context.Background(), &ReopenForumTopicParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("UnpinAllForumTopicMessages", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.UnpinAllForumTopicMessages(context.Background(), &UnpinAllForumTopicMessagesParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("EditGeneralForumTopic", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.EditGeneralForumTopic(context.Background(), &EditGeneralForumTopicParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("CloseGeneralForumTopic", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.CloseGeneralForumTopic(context.Background(), &CloseGeneralForumTopicParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("ReopenGeneralForumTopic", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.ReopenGeneralForumTopic(context.Background(), &ReopenGeneralForumTopicParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("HideGeneralForumTopic", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.HideGeneralForumTopic(context.Background(), &HideGeneralForumTopicParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("UnhideGeneralForumTopic", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.UnhideGeneralForumTopic(context.Background(), &UnhideGeneralForumTopicParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("DeleteForumTopic", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.DeleteForumTopic(context.Background(), &DeleteForumTopicParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("DeleteChatStickerSet", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.DeleteChatStickerSet(context.Background(), &DeleteChatStickerSetParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("AnswerCallbackQuery", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"text": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.AnswerCallbackQuery(context.Background(), &AnswerCallbackQueryParams{
			Text: "foo",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetMyCommands", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"language_code": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.SetMyCommands(context.Background(), &SetMyCommandsParams{
			LanguageCode: "foo",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("DeleteMyCommands", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"language_code": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.DeleteMyCommands(context.Background(), &DeleteMyCommandsParams{
			LanguageCode: "foo",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("GetMyCommands", func(t *testing.T) {
		c := &httpClient{t: t, resp: `[]`, reqFields: map[string]string{
			"language_code": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.GetMyCommands(context.Background(), &GetMyCommandsParams{
			LanguageCode: "foo",
		})
		assertNoErr(t, err)
		assertEqualInt(t, 0, len(resp))
	})

	t.Run("SetMyName", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"name":          "bar",
			"language_code": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.SetMyName(context.Background(), &SetMyNameParams{
			Name:         "bar",
			LanguageCode: "foo",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("GetMyName", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"name":"bar"}`, reqFields: map[string]string{
			"language_code": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.GetMyName(context.Background(), &GetMyNameParams{
			LanguageCode: "foo",
		})
		assertNoErr(t, err)
		assertEqualString(t, "bar", resp.Name)
	})

	t.Run("SetMyDescription", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"language_code": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.SetMyDescription(context.Background(), &SetMyDescriptionParams{
			LanguageCode: "foo",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("GetMyDescription", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"description":"foo"}`, reqFields: map[string]string{
			"language_code": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.GetMyDescription(context.Background(), &GetMyDescriptionParams{
			LanguageCode: "foo",
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Description)
	})

	t.Run("SetMyShortDescription", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"language_code": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.SetMyShortDescription(context.Background(), &SetMyShortDescriptionParams{
			LanguageCode: "foo",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("GetMyShortDescription", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"short_description":"foo"}`, reqFields: map[string]string{
			"language_code": "foo",
		}}
		b := &Bot{client: c}
		resp, err := b.GetMyShortDescription(context.Background(), &GetMyShortDescriptionParams{
			LanguageCode: "foo",
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.ShortDescription)
	})

	t.Run("SetChatMenuButton", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetChatMenuButton(context.Background(), &SetChatMenuButtonParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("GetChatMenuButton", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"type":"commands"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.GetChatMenuButton(context.Background(), &GetChatMenuButtonParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp.Type == models.MenuButtonTypeCommands)
	})

	t.Run("SetMyDefaultAdministratorRights", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"for_channels": "true",
		}}
		b := &Bot{client: c}
		resp, err := b.SetMyDefaultAdministratorRights(context.Background(), &SetMyDefaultAdministratorRightsParams{
			ForChannels: true,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("GetMyDefaultAdministratorRights", func(t *testing.T) {
		c := &httpClient{
			t:       t,
			resp:    `{"can_edit_messages":true}`,
			reqPath: "/bot/getMyDefaultAdministratorRights",
			reqFields: map[string]string{
				"for_channels": "true",
			},
		}
		b := &Bot{client: c}
		resp, err := b.GetMyDefaultAdministratorRights(context.Background(), &GetMyDefaultAdministratorRightsParams{
			ForChannels: true,
		})
		assertNoErr(t, err)
		assertTrue(t, resp.CanEditMessages)
	})

	t.Run("EditMessageText", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"foo"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.EditMessageText(context.Background(), &EditMessageTextParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Text)
	})

	t.Run("EditMessageCaption", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"foo"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.EditMessageCaption(context.Background(), &EditMessageCaptionParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Text)
	})

	t.Run("EditMessageMedia", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"foo"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.EditMessageMedia(context.Background(), &EditMessageMediaParams{
			ChatID: 123,
			Media:  &models.InputMediaPhoto{},
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Text)
	})

	t.Run("EditMessageReplyMarkup", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"foo"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.EditMessageReplyMarkup(context.Background(), &EditMessageReplyMarkupParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Text)
	})

	t.Run("StopPoll", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"id":"foo"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.StopPoll(context.Background(), &StopPollParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.ID)
	})

	t.Run("DeleteMessage", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.DeleteMessage(context.Background(), &DeleteMessageParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SendSticker", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"foo"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SendSticker(context.Background(), &SendStickerParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Text)
	})

	t.Run("GetStickerSet", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"name":"foo"}`, reqFields: map[string]string{
			"name": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.GetStickerSet(context.Background(), &GetStickerSetParams{
			Name: "123",
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Name)
	})

	t.Run("GetCustomEmojiStickers", func(t *testing.T) {
		c := &httpClient{t: t, resp: `[]`, reqFields: map[string]string{}}
		b := &Bot{client: c}
		resp, err := b.GetCustomEmojiStickers(context.Background(), &GetCustomEmojiStickersParams{})
		assertNoErr(t, err)
		assertEqualInt(t, 0, len(resp))
	})

	t.Run("UploadStickerFile", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"file_id":"foo"}`, reqFields: map[string]string{
			"user_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.UploadStickerFile(context.Background(), &UploadStickerFileParams{
			UserID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.FileID)
	})

	t.Run("CreateNewStickerSet", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"user_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.CreateNewStickerSet(context.Background(), &CreateNewStickerSetParams{
			UserID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("AddStickerToSet", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"user_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.AddStickerToSet(context.Background(), &AddStickerToSetParams{
			UserID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetStickerPositionInSet", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"sticker": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetStickerPositionInSet(context.Background(), &SetStickerPositionInSetParams{
			Sticker: "123",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("DeleteStickerFromSet", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"sticker": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.DeleteStickerFromSet(context.Background(), &DeleteStickerFromSetParams{
			Sticker: "123",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetStickerEmojiList", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"sticker": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetStickerEmojiList(context.Background(), &SetStickerEmojiListParams{
			Sticker: "123",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetStickerKeywords", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"sticker": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetStickerKeywords(context.Background(), &SetStickerKeywordsParams{
			Sticker: "123",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetStickerMaskPosition", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"sticker": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetStickerMaskPosition(context.Background(), &SetStickerMaskPositionParams{
			Sticker: "123",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetStickerSetTitle", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"title": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetStickerSetTitle(context.Background(), &SetStickerSetTitleParams{
			Title: "123",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetStickerSetThumbnail", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"name": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetStickerSetThumbnail(context.Background(), &SetStickerSetThumbnailParams{
			Name: "123",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetCustomEmojiStickerSetThumbnail", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"name": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetCustomEmojiStickerSetThumbnail(context.Background(), &SetCustomEmojiStickerSetThumbnailParams{
			Name: "123",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("DeleteStickerSet", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"name": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.DeleteStickerSet(context.Background(), &DeleteStickerSetParams{
			Name: "123",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("AnswerInlineQuery", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"inline_query_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.AnswerInlineQuery(context.Background(), &AnswerInlineQueryParams{
			InlineQueryID: "123",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("AnswerWebAppQuery", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"inline_message_id":"foo"}`, reqFields: map[string]string{
			"web_app_query_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.AnswerWebAppQuery(context.Background(), &AnswerWebAppQueryParams{
			WebAppQueryID: "123",
			Result:        &models.InlineQueryResultArticle{},
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.InlineMessageID)
	})

	t.Run("SendInvoice", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"foo"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SendInvoice(context.Background(), &SendInvoiceParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Text)
	})

	t.Run("CreateInvoiceLink", func(t *testing.T) {
		c := &httpClient{t: t, resp: `"foo"`, reqFields: map[string]string{
			"title": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.CreateInvoiceLink(context.Background(), &CreateInvoiceLinkParams{
			Title: "123",
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp)
	})

	t.Run("AnswerShippingQuery", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"ok": "true",
		}}
		b := &Bot{client: c}
		resp, err := b.AnswerShippingQuery(context.Background(), &AnswerShippingQueryParams{
			OK: true,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("AnswerPreCheckoutQuery", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"ok": "true",
		}}
		b := &Bot{client: c}
		resp, err := b.AnswerPreCheckoutQuery(context.Background(), &AnswerPreCheckoutQueryParams{
			OK: true,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetPassportDataErrors", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"user_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetPassportDataErrors(context.Background(), &SetPassportDataErrorsParams{
			UserID: 123,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SetPassportDataErrors with errors", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"user_id": "123",
			"errors": `[` +
				`{"source":"data","type":"passport","field_name":"first_name","data_hash":"h1","message":"m1"},` +
				`{"source":"front_side","type":"driver_license","file_hash":"h2","message":"m2"},` +
				`{"source":"reverse_side","type":"identity_card","file_hash":"h3","message":"m3"},` +
				`{"source":"selfie","type":"internal_passport","file_hash":"h4","message":"m4"},` +
				`{"source":"file","type":"utility_bill","file_hash":"h5","message":"m5"},` +
				`{"source":"files","type":"bank_statement","file_hashes":["h6","h7"],"message":"m6"},` +
				`{"source":"translation_file","type":"rental_agreement","file_hash":"h8","message":"m7"},` +
				`{"source":"translation_files","type":"passport_registration","file_hashes":["h9","h10"],"message":"m8"},` +
				`{"source":"unspecified","type":"temporary_registration","element_hash":"h11","message":"m9"}` +
				`]`,
		}}
		b := &Bot{client: c}
		resp, err := b.SetPassportDataErrors(context.Background(), &SetPassportDataErrorsParams{
			UserID: 123,
			Errors: []models.PassportElementError{
				&models.PassportElementErrorDataField{Type: "passport", FieldName: "first_name", DataHash: "h1", Message: "m1"},
				&models.PassportElementErrorFrontSide{Type: "driver_license", FileHash: "h2", Message: "m2"},
				&models.PassportElementErrorReverseSide{Type: "identity_card", FileHash: "h3", Message: "m3"},
				&models.PassportElementErrorSelfie{Type: "internal_passport", FileHash: "h4", Message: "m4"},
				&models.PassportElementErrorFile{Type: "utility_bill", FileHash: "h5", Message: "m5"},
				&models.PassportElementErrorFiles{Type: "bank_statement", FileHashes: []string{"h6", "h7"}, Message: "m6"},
				&models.PassportElementErrorTranslationFile{Type: "rental_agreement", FileHash: "h8", Message: "m7"},
				&models.PassportElementErrorTranslationFiles{Type: "passport_registration", FileHashes: []string{"h9", "h10"}, Message: "m8"},
				&models.PassportElementErrorUnspecified{Type: "temporary_registration", ElementHash: "h11", Message: "m9"},
			},
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SendGame", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"foo"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SendGame(context.Background(), &SendGameParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Text)
	})

	t.Run("SetGameScore", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"text":"foo"}`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.SetGameScore(context.Background(), &SetGameScoreParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualString(t, "foo", resp.Text)
	})

	t.Run("SetGameScoreInline", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"inline_message_id": "im",
		}}
		b := &Bot{client: c}
		resp, err := b.SetGameScore(context.Background(), &SetGameScoreParams{
			InlineMessageID: "im",
		})
		assertNoErr(t, err)
		if resp != nil {
			t.Fatalf("expected no message, got %+v", resp)
		}
	})

	t.Run("GetGameHighScores", func(t *testing.T) {
		c := &httpClient{t: t, resp: `[{"score":42}]`, reqFields: map[string]string{
			"chat_id": "123",
		}}
		b := &Bot{client: c}
		resp, err := b.GetGameHighScores(context.Background(), &GetGameHighScoresParams{
			ChatID: 123,
		})
		assertNoErr(t, err)
		assertEqualInt(t, 42, resp[0].Score)
	})

	t.Run("GetGameHighScoresInline", func(t *testing.T) {
		c := &httpClient{t: t, resp: `[{"score":42}]`, reqFields: map[string]string{
			"inline_message_id": "im",
		}}
		b := &Bot{client: c}
		resp, err := b.GetGameHighScores(context.Background(), &GetGameHighScoresParams{
			InlineMessageID: "im",
		})
		assertNoErr(t, err)
		assertEqualInt(t, 42, resp[0].Score)
	})

}

func TestBot_RichMessageMethods(t *testing.T) {
	t.Parallel()

	t.Run("SendRichMessage", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"message_id":7,"date":1,"chat":{"id":123,"type":"private"}}`, reqFields: map[string]string{
			"chat_id":      "123",
			"rich_message": `{"html":"hello"}`,
		}}
		b := &Bot{client: c}
		resp, err := b.SendRichMessage(context.Background(), &SendRichMessageParams{
			ChatID:      123,
			RichMessage: models.InputRichMessage{HTML: "hello"},
		})
		assertNoErr(t, err)
		assertEqualInt(t, 7, resp.ID)
	})

	t.Run("SendRichMessageDraft", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id":      "123",
			"draft_id":     "1",
			"rich_message": `{"html":"hello"}`,
		}}
		b := &Bot{client: c}
		resp, err := b.SendRichMessageDraft(context.Background(), &SendRichMessageDraftParams{
			ChatID:      123,
			DraftID:     1,
			RichMessage: models.InputRichMessage{HTML: "hello"},
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SendRichMessageRejectsLegacyExpandableQuoteText", func(t *testing.T) {
		b := &Bot{client: getUpdatesClientFunc(func(*http.Request) (*http.Response, error) {
			t.Fatal("request made with legacy quotation text")
			return nil, nil
		})}
		_, err := b.SendRichMessage(context.Background(), &SendRichMessageParams{
			ChatID: 123,
			RichMessage: models.InputRichMessage{Blocks: []models.InputRichBlock{{
				Type: models.RichBlockTypeExpandableBlockQuotation,
				InputRichBlockExpandableBlockQuotation: &models.InputRichBlockExpandableBlockQuotation{
					Text: models.RichText{PlainText: "legacy quotation"},
				},
			}}},
		})
		if err == nil || !strings.Contains(err.Error(), "Text is deprecated; use Blocks") {
			t.Fatalf("got %v, want deprecated Text error", err)
		}
	})

	t.Run("SendRichMessageWithAttachment", func(t *testing.T) {
		c := &httpClient{
			t:    t,
			resp: `{"message_id":7,"date":1,"chat":{"id":123,"type":"private"}}`,
			reqFields: map[string]string{
				"chat_id":      "123",
				"rich_message": `{"html":"tg://document?id=doc1","media":[{"id":"doc1","media":{"type":"document","media":"attach://doc1.pdf"}}]}`,
			},
			reqFiles: map[string]string{"doc1.pdf": "PDF-BYTES-HERE"},
		}
		b := &Bot{client: c}
		resp, err := b.SendRichMessage(context.Background(), &SendRichMessageParams{
			ChatID: 123,
			RichMessage: models.InputRichMessage{
				HTML: "tg://document?id=doc1",
				Media: []models.InputRichMessageMedia{
					{
						ID: "doc1",
						Media: &models.InputMediaDocument{
							Media:           "attach://doc1.pdf",
							MediaAttachment: strings.NewReader("PDF-BYTES-HERE"),
						},
					},
				},
			},
		})
		assertNoErr(t, err)
		assertEqualInt(t, 7, resp.ID)
	})
}

func TestBot_EphemeralMessageMethods(t *testing.T) {
	t.Parallel()

	t.Run("EditEphemeralMessageText", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id":              "123",
			"receiver_user_id":     "9",
			"ephemeral_message_id": "5",
			"text":                 "hi",
		}}
		b := &Bot{client: c}
		resp, err := b.EditEphemeralMessageText(context.Background(), &EditEphemeralMessageTextParams{
			ChatID:             123,
			ReceiverUserID:     9,
			EphemeralMessageID: 5,
			Text:               "hi",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("EditEphemeralMessageCaption", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id":              "123",
			"receiver_user_id":     "9",
			"ephemeral_message_id": "5",
			"caption":              "cap",
		}}
		b := &Bot{client: c}
		resp, err := b.EditEphemeralMessageCaption(context.Background(), &EditEphemeralMessageCaptionParams{
			ChatID:             123,
			ReceiverUserID:     9,
			EphemeralMessageID: 5,
			Caption:            "cap",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("EditEphemeralMessageReplyMarkup", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id":              "123",
			"receiver_user_id":     "9",
			"ephemeral_message_id": "5",
		}}
		b := &Bot{client: c}
		resp, err := b.EditEphemeralMessageReplyMarkup(context.Background(), &EditEphemeralMessageReplyMarkupParams{
			ChatID:             123,
			ReceiverUserID:     9,
			EphemeralMessageID: 5,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("EditEphemeralMessageMedia", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id":              "123",
			"receiver_user_id":     "9",
			"ephemeral_message_id": "5",
		}}
		b := &Bot{client: c}
		resp, err := b.EditEphemeralMessageMedia(context.Background(), &EditEphemeralMessageMediaParams{
			ChatID:             123,
			ReceiverUserID:     9,
			EphemeralMessageID: 5,
			Media:              &models.InputMediaPhoto{Media: "file_id"},
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("DeleteEphemeralMessage", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id":              "123",
			"receiver_user_id":     "9",
			"ephemeral_message_id": "5",
		}}
		b := &Bot{client: c}
		resp, err := b.DeleteEphemeralMessage(context.Background(), &DeleteEphemeralMessageParams{
			ChatID:             123,
			ReceiverUserID:     9,
			EphemeralMessageID: 5,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("EditEphemeralMessageTextRichMessage", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id":              "123",
			"receiver_user_id":     "9",
			"ephemeral_message_id": "5",
			"rich_message":         `{"html":"hello"}`,
		}}
		b := &Bot{client: c}
		resp, err := b.EditEphemeralMessageText(context.Background(), &EditEphemeralMessageTextParams{
			ChatID:             123,
			ReceiverUserID:     9,
			EphemeralMessageID: 5,
			RichMessage:        &models.InputRichMessage{HTML: "hello"},
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("EditEphemeralMessageCaptionShowCaptionAboveMedia", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id":                  "123",
			"receiver_user_id":         "9",
			"ephemeral_message_id":     "5",
			"caption":                  "cap",
			"show_caption_above_media": "true",
		}}
		b := &Bot{client: c}
		resp, err := b.EditEphemeralMessageCaption(context.Background(), &EditEphemeralMessageCaptionParams{
			ChatID:                123,
			ReceiverUserID:        9,
			EphemeralMessageID:    5,
			Caption:               "cap",
			ShowCaptionAboveMedia: true,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	// Bot API 10.3 allows uploading new files in editEphemeralMessageMedia; the
	// attach:// part must reach the form alongside the media JSON.
	t.Run("EditEphemeralMessageMediaUpload", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id":              "123",
			"receiver_user_id":     "9",
			"ephemeral_message_id": "5",
			"media":                `{"type":"photo","media":"attach://new.png"}`,
		}, reqFiles: map[string]string{
			"new.png": "png bytes",
		}}
		b := &Bot{client: c}
		resp, err := b.EditEphemeralMessageMedia(context.Background(), &EditEphemeralMessageMediaParams{
			ChatID:             123,
			ReceiverUserID:     9,
			EphemeralMessageID: 5,
			Media:              &models.InputMediaPhoto{Media: "attach://new.png", MediaAttachment: strings.NewReader("png bytes")},
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})
}

func TestBot_EditMessageCaption_ShowCaptionAboveMedia(t *testing.T) {
	t.Parallel()

	c := &httpClient{t: t, resp: `{"message_id":1}`, reqFields: map[string]string{
		"chat_id":                  "123",
		"message_id":               "5",
		"caption":                  "cap",
		"show_caption_above_media": "true",
	}}
	b := &Bot{client: c}
	resp, err := b.EditMessageCaption(context.Background(), &EditMessageCaptionParams{
		ChatID:                123,
		MessageID:             5,
		Caption:               "cap",
		ShowCaptionAboveMedia: true,
	})
	assertNoErr(t, err)
	assertEqualInt(t, resp.ID, 1)
}

// TestEditEphemeralMessageTextParams_TextOptional verifies text is omitted when
// only rich_message is given; text is required only if rich_message isn't specified.
func TestEditEphemeralMessageTextParams_TextOptional(t *testing.T) {
	out, err := json.Marshal(&EditEphemeralMessageTextParams{
		ChatID:             123,
		ReceiverUserID:     9,
		EphemeralMessageID: 5,
		RichMessage:        &models.InputRichMessage{HTML: "hello"},
	})
	assertNoErr(t, err)
	if strings.Contains(string(out), `"text"`) {
		t.Fatalf("text should be omitted when empty: %s", out)
	}
}

func TestBot_EphemeralMessageParameters(t *testing.T) {
	t.Parallel()

	t.Run("SendMessage", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"message_id":7,"date":1,"chat":{"id":123,"type":"private"}}`, reqFields: map[string]string{
			"chat_id":                      "123",
			"text":                         "hi",
			"ephemeral_message_parameters": `{"receiver_user_id":9,"callback_query_id":"q","replace_callback_query_message":true}`,
		}}
		b := &Bot{client: c}
		resp, err := b.SendMessage(context.Background(), &SendMessageParams{
			ChatID: 123,
			Text:   "hi",
			EphemeralMessageParameters: &models.EphemeralMessageParameters{
				ReceiverUserID:              9,
				CallbackQueryID:             "q",
				ReplaceCallbackQueryMessage: true,
			},
		})
		assertNoErr(t, err)
		assertEqualInt(t, 7, resp.ID)
	})

	t.Run("SendRichMessage", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"message_id":7,"date":1,"chat":{"id":123,"type":"private"}}`, reqFields: map[string]string{
			"chat_id":                      "123",
			"rich_message":                 `{"html":"hello"}`,
			"ephemeral_message_parameters": `{"receiver_user_id":9}`,
		}}
		b := &Bot{client: c}
		resp, err := b.SendRichMessage(context.Background(), &SendRichMessageParams{
			ChatID:                     123,
			RichMessage:                models.InputRichMessage{HTML: "hello"},
			EphemeralMessageParameters: &models.EphemeralMessageParameters{ReceiverUserID: 9},
		})
		assertNoErr(t, err)
		assertEqualInt(t, 7, resp.ID)
	})
}

func TestBot_MessageDraftMethods(t *testing.T) {
	t.Parallel()

	t.Run("SendMessageDraftCanStop", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id":      "123",
			"draft_id":     "1",
			"text":         "partial",
			"can_stop":     "true",
			"keep_on_stop": "true",
		}}
		b := &Bot{client: c}
		resp, err := b.SendMessageDraft(context.Background(), &SendMessageDraftParams{
			ChatID:     123,
			DraftID:    "1",
			Text:       "partial",
			CanStop:    true,
			KeepOnStop: true,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SendRichMessageDraftCanStop", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"chat_id":      "123",
			"draft_id":     "1",
			"rich_message": `{"html":"hello"}`,
			"can_stop":     "true",
			"keep_on_stop": "true",
		}}
		b := &Bot{client: c}
		resp, err := b.SendRichMessageDraft(context.Background(), &SendRichMessageDraftParams{
			ChatID:      123,
			DraftID:     1,
			RichMessage: models.InputRichMessage{HTML: "hello"},
			CanStop:     true,
			KeepOnStop:  true,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})
}

func TestBot_API104(t *testing.T) {
	t.Parallel()

	t.Run("SendWidget", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"message_id":7,"date":1,"chat":{"id":123,"type":"private"}}`, reqFields: map[string]string{
			"chat_id":       "123",
			"html":          "<b>x</b>",
			"allow_queries": "true",
			"is_shared":     "true",
		}}
		b := &Bot{client: c}
		resp, err := b.SendWidget(context.Background(), &SendWidgetParams{
			ChatID:       123,
			HTML:         "<b>x</b>",
			AllowQueries: true,
			IsShared:     true,
		})
		assertNoErr(t, err)
		assertEqualInt(t, 7, resp.ID)
	})

	t.Run("SendSharedWidget", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"message_id":8,"date":1,"chat":{"id":123,"type":"private"}}`, reqFields: map[string]string{
			"chat_id":   "123",
			"widget_id": "w",
			"chat_data": "room",
		}}
		b := &Bot{client: c}
		resp, err := b.SendSharedWidget(context.Background(), &SendSharedWidgetParams{
			ChatID:   123,
			WidgetID: "w",
			ChatData: "room",
		})
		assertNoErr(t, err)
		assertEqualInt(t, 8, resp.ID)
	})

	t.Run("AnswerWidgetQuery", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"widget_query_id": "q",
			"data":            "ok",
		}}
		b := &Bot{client: c}
		resp, err := b.AnswerWidgetQuery(context.Background(), &AnswerWidgetQueryParams{
			WidgetQueryID: "q",
			Data:          "ok",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("EditMessageWidgetDataOmitsNil", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"inline_message_id": "im",
		}, absent: []string{"public_data", "chat_data", "chat_id"}}
		b := &Bot{client: c}
		resp, err := b.EditMessageWidgetData(context.Background(), &EditMessageWidgetDataParams{
			InlineMessageID: "im",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("EditMessageWidgetDataPreservesEscapedCharacters", func(t *testing.T) {
		public := "{\"count\":1,\"path\":\"a\\\\b\"}"
		chat := "line1\nline2 <b>&amp;</b> \"quoted\""
		buf := &bytes.Buffer{}
		w := multipart.NewWriter(buf)
		_, err := buildRequestForm(w, &EditMessageWidgetDataParams{
			ChatID:     123,
			MessageID:  7,
			PublicData: &public,
			ChatData:   &chat,
		})
		assertNoErr(t, err)
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		form, err := multipart.NewReader(buf, w.Boundary()).ReadForm(1 << 20)
		assertNoErr(t, err)
		for name, want := range map[string]string{"public_data": public, "chat_data": chat} {
			got, ok := form.Value[name]
			if !ok || len(got) != 1 || got[0] != want {
				t.Fatalf("field %q: got %v, want %q", name, got, want)
			}
		}
	})

	t.Run("EditMessageWidgetDataEmptyAndQuoted", func(t *testing.T) {
		empty := ""
		quoted := "say \"hi\""
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"message_id":  "4",
			"public_data": "",
			"chat_data":   quoted,
		}, present: []string{"public_data"}}
		b := &Bot{client: c}
		resp, err := b.EditMessageWidgetData(context.Background(), &EditMessageWidgetDataParams{
			MessageID:  4,
			PublicData: &empty,
			ChatData:   &quoted,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("EditSharedWidgetDataClears", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"widget_id":   "w",
			"public_data": "",
			"cache_time":  "30",
		}, present: []string{"public_data"}}
		b := &Bot{client: c}
		resp, err := b.EditSharedWidgetData(context.Background(), &EditSharedWidgetDataParams{
			WidgetID:   "w",
			PublicData: "",
			CacheTime:  30,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("SendMessageEphemeralCallbackOmitsChat", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"message_id":9,"date":1,"chat":{"id":1,"type":"private"}}`, reqFields: map[string]string{
			"text":                         "hi",
			"ephemeral_message_parameters": `{"callback_query_id":"q"}`,
		}, absent: []string{"chat_id"}}
		b := &Bot{client: c}
		resp, err := b.SendMessage(context.Background(), &SendMessageParams{
			Text: "hi",
			EphemeralMessageParameters: &models.EphemeralMessageParameters{
				CallbackQueryID: "q",
			},
		})
		assertNoErr(t, err)
		assertEqualInt(t, 9, resp.ID)
	})

	t.Run("GetUniqueGift", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"name":"PlushPepe-1"}`, reqFields: map[string]string{
			"name": "PlushPepe-1",
		}}
		b := &Bot{client: c}
		resp, err := b.GetUniqueGift(context.Background(), &GetUniqueGiftParams{Name: "PlushPepe-1"})
		assertNoErr(t, err)
		assertEqualString(t, resp.Name, "PlushPepe-1")
	})

	t.Run("DeleteBusinessAccountGift", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"business_connection_id": "bc",
			"owned_gift_id":          "g",
		}}
		b := &Bot{client: c}
		resp, err := b.DeleteBusinessAccountGift(context.Background(), &DeleteBusinessAccountGiftParams{
			BusinessConnectionID: "bc",
			OwnedGiftID:          "g",
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("GetChatShareThemeBackdrops", func(t *testing.T) {
		c := &httpClient{t: t, resp: `{"backdrops":[{"id":7,"name":"Sunset","colors":{"center_color":1,"edge_color":2,"symbol_color":3,"text_color":4}}]}`}
		b := &Bot{client: c}
		resp, err := b.GetChatShareThemeBackdrops(context.Background())
		assertNoErr(t, err)
		if len(resp.Backdrops) != 1 || resp.Backdrops[0].Name != "Sunset" {
			t.Fatalf("%+v", resp)
		}
	})
}

func TestAnswerInlineQuery_CacheTime(t *testing.T) {
	t.Parallel()

	t.Run("DisableCache", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"inline_query_id": "test-query-id",
			"cache_time":      "0",
		}}
		b := &Bot{client: c}
		params := &AnswerInlineQueryParams{
			InlineQueryID: "test-query-id",
			CacheTime:     0,
			DisableCache:  true,
		}
		resp, err := b.AnswerInlineQuery(context.Background(), params)
		assertNoErr(t, err)
		assertTrue(t, resp)

		data, err := json.Marshal(params)
		assertNoErr(t, err)
		if !strings.Contains(string(data), `"cache_time":0`) {
			t.Errorf("json %s, expect cache_time 0", data)
		}
	})

	t.Run("CacheTime", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"inline_query_id": "test-query-id",
			"cache_time":      "30",
		}}
		b := &Bot{client: c}
		params := &AnswerInlineQueryParams{
			InlineQueryID: "test-query-id",
			CacheTime:     30,
		}
		resp, err := b.AnswerInlineQuery(context.Background(), params)
		assertNoErr(t, err)
		assertTrue(t, resp)

		data, err := json.Marshal(params)
		assertNoErr(t, err)
		if !strings.Contains(string(data), `"cache_time":30`) {
			t.Errorf("json %s, expect cache_time 30", data)
		}
	})

	t.Run("ZeroOmitted", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"inline_query_id": "test-query-id",
		}, absent: []string{"cache_time"}}
		b := &Bot{client: c}
		params := &AnswerInlineQueryParams{
			InlineQueryID: "test-query-id",
			CacheTime:     0,
		}
		resp, err := b.AnswerInlineQuery(context.Background(), params)
		assertNoErr(t, err)
		assertTrue(t, resp)

		data, err := json.Marshal(params)
		assertNoErr(t, err)
		if strings.Contains(string(data), `"cache_time"`) {
			t.Errorf("json %s, cache_time must be absent", data)
		}
	})

	t.Run("DisableCacheOverridesCacheTime", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"inline_query_id": "test-query-id",
			"cache_time":      "0",
			"is_personal":     "true",
		}}
		b := &Bot{client: c}
		params := &AnswerInlineQueryParams{
			InlineQueryID: "test-query-id",
			CacheTime:     30,
			IsPersonal:    true,
			DisableCache:  true,
		}
		resp, err := b.AnswerInlineQuery(context.Background(), params)
		assertNoErr(t, err)
		assertTrue(t, resp)

		data, err := json.Marshal(params)
		assertNoErr(t, err)
		if !strings.Contains(string(data), `"cache_time":0`) || strings.Contains(string(data), `"cache_time":30`) {
			t.Errorf("json %s, expect cache_time 0", data)
		}
	})
}

func TestBot_SetMySettings(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		c := &httpClient{t: t, resp: `true`, emptyBody: true}
		b := &Bot{client: c}
		resp, err := b.SetMySettings(context.Background(), &SetMySettingsParams{})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("explicit values", func(t *testing.T) {
		empty := ""
		zero := 0
		c := &httpClient{t: t, resp: `true`, reqFields: map[string]string{
			"can_join_groups":                   "false",
			"inline_query_placeholder":          "",
			"inline_feedback_share_denominator": "0",
			"callback_query_mode":               "inline",
		}, present: []string{"inline_query_placeholder"}, absent: []string{
			"supports_inline_queries",
			"has_topic_sidebar",
		}}
		b := &Bot{client: c}
		resp, err := b.SetMySettings(context.Background(), &SetMySettingsParams{
			CanJoinGroups:                  False(),
			InlineQueryPlaceholder:         &empty,
			InlineFeedbackShareDenominator: &zero,
			CallbackQueryMode:              CallbackQueryModeInline,
		})
		assertNoErr(t, err)
		assertTrue(t, resp)
	})

	t.Run("preserves placeholder characters", func(t *testing.T) {
		placeholder := "{\"count\":1,\"path\":\"a\\\\b\"}\n<b>&amp;</b> \"quoted\""
		buf := &bytes.Buffer{}
		w := multipart.NewWriter(buf)
		_, err := buildRequestForm(w, &SetMySettingsParams{
			InlineQueryPlaceholder: &placeholder,
		})
		assertNoErr(t, err)
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		form, err := multipart.NewReader(buf, w.Boundary()).ReadForm(1 << 20)
		assertNoErr(t, err)
		got, ok := form.Value["inline_query_placeholder"]
		if !ok || len(got) != 1 || got[0] != placeholder {
			t.Fatalf("placeholder: got %v, want %q", got, placeholder)
		}
	})
}
