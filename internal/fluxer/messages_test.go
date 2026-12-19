package fluxer

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateMessage(t *testing.T) {
	var server *httptest.Server

	server = httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		switch r.URL.Path {
		case "/.well-known/fluxer":
			json.NewEncoder(w).Encode(map[string]any{
				"endpoints": map[string]string{
					"api_public": server.URL,
				},
			})

		case "/v1/channels/123456789012345678/messages":
			if r.Method != http.MethodPost {
				t.Errorf("method = %s, want POST", r.Method)
			}

			if got := r.Header.Get("Authorization"); got != "Bot test-token" {
				t.Errorf("incorrect authorization header: %q", got)
			}

			if got := r.Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("incorrect content type: %q", got)
			}

			var body map[string]any

			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode request: %v", err)
			}

			if body["content"] != "Hello Fluxer!" {
				t.Errorf("unexpected content: %#v", body["content"])
			}

			if _, exists := body["message_id"]; exists {
				t.Error("message_id must not be sent to Fluxer")
			}

			if _, exists := body["channel_id"]; exists {
				t.Error("channel_id must not be sent in the JSON body")
			}

			w.Header().Set("Content-Type", "application/json")

			json.NewEncoder(w).Encode(Message{
				ID:        "987654321098765432",
				ChannelID: "123456789012345678",
				Content:   "Hello Fluxer!",
				Timestamp: "2026-12-19T12:00:00Z",
			})

		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewClient()
	client.DiscoveryURL = server.URL + "/.well-known/fluxer"
	client.HTTPClient = server.Client()

	content := "Hello Fluxer!"

	message, err := client.CreateMessage(
		context.Background(),
		"test-token",
		"123456789012345678",
		map[string]any{
			"content": content,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if message.ID != "987654321098765432" {
		t.Errorf("ID = %q", message.ID)
	}

	if message.ChannelID != "123456789012345678" {
		t.Errorf("ChannelID = %q", message.ChannelID)
	}
}

func TestCreateMessageRejectsInvalidChannelID(t *testing.T) {
	client := NewClient()

	_, err := client.CreateMessage(
		context.Background(),
		"token",
		"invalid-channel",
		map[string]any{"content": "Hello"},
	)

	if err == nil {
		t.Fatal("expected invalid channel ID to be rejected")
	}
}

func TestCreateMessageRejectsInvalidToken(t *testing.T) {
	client := NewClient()

	_, err := client.CreateMessage(
		context.Background(),
		"",
		"123456789012345678",
		map[string]any{"content": "Hello"},
	)

	if err == nil {
		t.Fatal("expected empty token to be rejected")
	}
}

func TestCreateMessageHandlesAPIError(t *testing.T) {
	var server *httptest.Server

	server = httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path == "/.well-known/fluxer" {
			json.NewEncoder(w).Encode(map[string]any{
				"endpoints": map[string]string{
					"api_public": server.URL,
				},
			})
			return
		}

		http.Error(
			w,
			`{"message":"Missing SEND_MESSAGES permission"}`,
			http.StatusForbidden,
		)
	}))
	defer server.Close()

	client := NewClient()
	client.DiscoveryURL = server.URL + "/.well-known/fluxer"
	client.HTTPClient = server.Client()

	_, err := client.CreateMessage(
		context.Background(),
		"secret-token",
		"123456789012345678",
		map[string]any{"content": "Hello"},
	)

	var apiErr *APIError

	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}

	if apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("StatusCode = %d", apiErr.StatusCode)
	}

	if err.Error() == "secret-token" {
		t.Fatal("authentication token leaked into error")
	}
}

func TestCreateMessageRejectsMalformedResponse(t *testing.T) {
	var server *httptest.Server

	server = httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path == "/.well-known/fluxer" {
			json.NewEncoder(w).Encode(map[string]any{
				"endpoints": map[string]string{
					"api_public": server.URL,
				},
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"invalid"}`))
	}))
	defer server.Close()

	client := NewClient()
	client.DiscoveryURL = server.URL + "/.well-known/fluxer"
	client.HTTPClient = server.Client()

	_, err := client.CreateMessage(
		context.Background(),
		"token",
		"123456789012345678",
		map[string]any{"content": "Hello"},
	)

	if err == nil {
		t.Fatal("expected malformed response to be rejected")
	}
}
