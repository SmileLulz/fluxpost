package fluxer

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetCurrentApplication(t *testing.T) {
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

		case "/v1/applications/@me":
			if got := r.Header.Get("Authorization"); got != "Bot test-token" {
				t.Errorf("Authorization = %q", got)
			}

			w.Header().Set("Content-Type", "application/json")

			json.NewEncoder(w).Encode(Application{
				ID:   "123456789012345678",
				Name: "Original Bot Name",
				Bot: &Bot{
					ID:       "123456789012345678",
					Username: "original_bot_name",
				},
			})

		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewClient()
	client.DiscoveryURL = server.URL + "/.well-known/fluxer"
	client.HTTPClient = server.Client()

	app, err := client.GetCurrentApplication(
		context.Background(),
		"test-token",
	)
	if err != nil {
		t.Fatal(err)
	}

	if app.ID != "123456789012345678" {
		t.Errorf("ID = %q", app.ID)
	}

	if app.Name != "Original Bot Name" {
		t.Errorf("Name = %q", app.Name)
	}

	if app.SuggestedName() != "Original Bot Name" {
		t.Errorf("SuggestedName = %q", app.SuggestedName())
	}
}

func TestGetCurrentApplicationRejectsInvalidToken(t *testing.T) {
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

		http.Error(w, `{"message":"invalid token"}`, http.StatusUnauthorized)
	}))
	defer server.Close()

	client := NewClient()
	client.DiscoveryURL = server.URL + "/.well-known/fluxer"
	client.HTTPClient = server.Client()

	_, err := client.GetCurrentApplication(
		context.Background(),
		"invalid-token",
	)

	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}

	if err.Error() == "invalid-token" {
		t.Fatal("token was exposed in the error")
	}
}
