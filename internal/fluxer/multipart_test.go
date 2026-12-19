package fluxer

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateMessageWithFiles(t *testing.T) {
	filePath := filepath.Join(t.TempDir(), "banner.png")

	if err := os.WriteFile(filePath, []byte("test-image-data"), 0600); err != nil {
		t.Fatal(err)
	}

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

		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}

		if !strings.HasPrefix(
			r.Header.Get("Content-Type"),
			"multipart/form-data;",
		) {
			t.Errorf("expected multipart content type")
		}

		if err := r.ParseMultipartForm(2 << 20); err != nil {
			t.Errorf("parse multipart body: %v", err)
			return
		}

		var payload map[string]any

		if err := json.Unmarshal(
			[]byte(r.FormValue("payload_json")),
			&payload,
		); err != nil {
			t.Errorf("decode payload_json: %v", err)
			return
		}

		if payload["content"] != "Hello with an image!" {
			t.Errorf("unexpected content: %#v", payload["content"])
		}

		attachments, ok := payload["attachments"].([]any)
		if !ok || len(attachments) != 1 {
			t.Fatal("expected one attachment metadata entry")
		}

		metadata := attachments[0].(map[string]any)

		if metadata["filename"] != "banner.png" {
			t.Errorf("unexpected filename: %#v", metadata["filename"])
		}

		if metadata["id"] != float64(0) {
			t.Errorf("unexpected attachment ID: %#v", metadata["id"])
		}

		file, header, err := r.FormFile("files[0]")
		if err != nil {
			t.Errorf("read files[0]: %v", err)
			return
		}
		defer file.Close()

		if header.Filename != "banner.png" {
			t.Errorf("filename = %q", header.Filename)
		}

		data, err := io.ReadAll(file)
		if err != nil {
			t.Errorf("read attachment: %v", err)
		}

		if string(data) != "test-image-data" {
			t.Errorf("incorrect file contents: %q", data)
		}

		w.Header().Set("Content-Type", "application/json")

		_ = json.NewEncoder(w).Encode(Message{
			ID:        "987654321098765432",
			ChannelID: "123456789012345678",
			Content:   "Hello with an image!",
		})
	}))
	defer server.Close()

	client := NewClient()
	client.DiscoveryURL = server.URL + "/.well-known/fluxer"
	client.HTTPClient = server.Client()

	payload := map[string]any{
		"content": "Hello with an image!",
		"attachments": []DirectAttachment{
			{
				ID:          0,
				Filename:    "banner.png",
				ContentType: "image/png",
			},
		},
	}

	message, err := client.CreateMessageWithFiles(
		context.Background(),
		"test-token",
		"123456789012345678",
		payload,
		[]FilePart{
			{
				Index:       0,
				Path:        filePath,
				Filename:    "banner.png",
				ContentType: "image/png",
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	if message.ID != "987654321098765432" {
		t.Errorf("message ID = %q", message.ID)
	}
}

func TestMultipartBodyRejectsMissingFile(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.png")

	payload := []byte(`{"content":"Hello"}`)

	reader, _, done, err := multipartBody(
		payload,
		[]FilePart{
			{
				Index:    0,
				Path:     missing,
				Filename: "missing.png",
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	_, copyErr := io.Copy(io.Discard, reader)
	writerErr := <-done

	reader.Close()

	if copyErr == nil && writerErr == nil {
		t.Fatal("expected missing file to fail multipart creation")
	}
}
