package fluxer

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestModifyMessage(t *testing.T) {
	var server *httptest.Server

	server = httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		switch r.URL.Path {
		case "/.well-known/fluxer":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"endpoints": map[string]string{
					"api_public": server.URL,
				},
			})

		case "/v1/channels/123456789012345678/messages/987654321098765432":
			if r.Method != http.MethodPatch {
				t.Errorf("method = %s, want PATCH", r.Method)
			}

			if got := r.Header.Get("Authorization"); got != "Bot test-token" {
				t.Errorf("incorrect authorization: %q", got)
			}

			var body map[string]json.RawMessage

			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode body: %v", err)
			}

			var content string
			if err := json.Unmarshal(body["content"], &content); err != nil {
				t.Errorf("decode content: %v", err)
			}

			if content != "Updated announcement" {
				t.Errorf("unexpected content: %q", content)
			}

			if string(body["embeds"]) != "[]" {
				t.Errorf("expected an empty embeds array, got %s", body["embeds"])
			}

			if _, exists := body["channel_id"]; exists {
				t.Error("channel_id must not be in the JSON body")
			}

			if _, exists := body["message_id"]; exists {
				t.Error("message_id must not be in the JSON body")
			}

			w.Header().Set("Content-Type", "application/json")

			_ = json.NewEncoder(w).Encode(Message{
				ID:        "987654321098765432",
				ChannelID: "123456789012345678",
				Content:   "Updated announcement",
			})

		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewClient()
	client.DiscoveryURL = server.URL + "/.well-known/fluxer"
	client.HTTPClient = server.Client()

	content := "Updated announcement"
	embeds := []struct{}{}

	payload := map[string]any{
		"content": content,
		"embeds":  embeds,
	}

	message, err := client.ModifyMessage(
		context.Background(),
		"test-token",
		"123456789012345678",
		"987654321098765432",
		payload,
	)
	if err != nil {
		t.Fatal(err)
	}

	if message.ID != "987654321098765432" {
		t.Errorf("ID = %q", message.ID)
	}
}

func TestModifyMessageRejectsInvalidIDs(t *testing.T) {
	client := NewClient()

	tests := []struct {
		name      string
		channelID string
		messageID string
	}{
		{
			name:      "invalid channel",
			channelID: "invalid",
			messageID: "987654321098765432",
		},
		{
			name:      "invalid message",
			channelID: "123456789012345678",
			messageID: "invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := client.ModifyMessage(
				context.Background(),
				"test-token",
				tt.channelID,
				tt.messageID,
				map[string]any{"content": "Updated"},
			)

			if err == nil {
				t.Fatal("expected invalid ID to be rejected")
			}
		})
	}
}

func TestModifyMessageRejectsUnexpectedResponseID(t *testing.T) {
	var server *httptest.Server

	server = httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path == "/.well-known/fluxer" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"endpoints": map[string]string{
					"api_public": server.URL,
				},
			})
			return
		}

		_ = json.NewEncoder(w).Encode(Message{
			ID:        "111111111111111111",
			ChannelID: "123456789012345678",
		})
	}))
	defer server.Close()

	client := NewClient()
	client.DiscoveryURL = server.URL + "/.well-known/fluxer"
	client.HTTPClient = server.Client()

	_, err := client.ModifyMessage(
		context.Background(),
		"test-token",
		"123456789012345678",
		"987654321098765432",
		map[string]any{"content": "Updated"},
	)

	if err == nil {
		t.Fatal("expected unexpected message ID to be rejected")
	}
}
