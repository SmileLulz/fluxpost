package fluxer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const DefaultDiscoveryURL = "https://fluxer.app/.well-known/fluxer"

var ErrInvalidToken = errors.New("invalid Fluxer bot token")

type Client struct {
	DiscoveryURL string
	HTTPClient   *http.Client

	mu      sync.Mutex
	apiBase string
}

type Application struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Bot  *Bot   `json:"bot"`
}

type Bot struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

type discoveryResponse struct {
	Endpoints struct {
		APIPublic string `json:"api_public"`
	} `json:"endpoints"`
}

func NewClient() *Client {
	return &Client{
		DiscoveryURL: DefaultDiscoveryURL,
		HTTPClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

func (a Application) SuggestedName() string {
	if name := strings.TrimSpace(a.Name); name != "" {
		return name
	}

	if a.Bot != nil {
		return strings.TrimSpace(a.Bot.Username)
	}

	return ""
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}

	return &http.Client{
		Timeout: 120 * time.Second,
	}
}

// discoverAPIBase retrieves the public HTTP API endpoint from
// the Fluxer instance discovery document.
func (c *Client) discoverAPIBase(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.apiBase != "" {
		return c.apiBase, nil
	}

	discoveryURL := c.DiscoveryURL
	if discoveryURL == "" {
		discoveryURL = DefaultDiscoveryURL
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		discoveryURL,
		nil,
	)
	if err != nil {
		return "", fmt.Errorf("create discovery request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Fluxpost")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return "", fmt.Errorf("Fluxer endpoint discovery failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf(
			"Fluxer discovery returned HTTP %d",
			resp.StatusCode,
		)
	}

	var discovery discoveryResponse

	if err := json.NewDecoder(
		io.LimitReader(resp.Body, 1<<20),
	).Decode(&discovery); err != nil {
		return "", fmt.Errorf("decode Fluxer discovery: %w", err)
	}

	apiURL, err := url.Parse(discovery.Endpoints.APIPublic)
	if err != nil {
		return "", fmt.Errorf("invalid public API URL: %w", err)
	}

	if apiURL.Host == "" ||
		(apiURL.Scheme != "https" && apiURL.Scheme != "http") ||
		apiURL.User != nil {
		return "", fmt.Errorf(
			"Fluxer discovery returned an invalid public API URL",
		)
	}

	c.apiBase = strings.TrimRight(apiURL.String(), "/") + "/v1"

	return c.apiBase, nil
}

// GetCurrentApplication validates a bot token and retrieves its
// application identity.
func (c *Client) GetCurrentApplication(
	ctx context.Context,
	token string,
) (Application, error) {
	token = strings.TrimSpace(token)

	if token == "" {
		return Application{}, fmt.Errorf("bot token cannot be empty")
	}

	base, err := c.discoverAPIBase(ctx)
	if err != nil {
		return Application{}, err
	}

	endpoint := base + "/applications/@me"

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return Application{}, fmt.Errorf("create application request: %w", err)
	}

	req.Header.Set("Authorization", "Bot "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Fluxpost")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return Application{}, fmt.Errorf("Fluxer request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return Application{}, ErrInvalidToken
	}

	if resp.StatusCode != http.StatusOK {
		return Application{}, fmt.Errorf(
			"Fluxer API returned HTTP %d",
			resp.StatusCode,
		)
	}

	var application Application

	if err := json.NewDecoder(
		io.LimitReader(resp.Body, 1<<20),
	).Decode(&application); err != nil {
		return Application{}, fmt.Errorf(
			"decode application response: %w",
			err,
		)
	}

	if strings.TrimSpace(application.ID) == "" {
		return Application{}, fmt.Errorf(
			"Fluxer returned an application without an ID",
		)
	}

	if application.SuggestedName() == "" {
		return Application{}, fmt.Errorf(
			"Fluxer returned an application without a usable name",
		)
	}

	return application, nil
}
