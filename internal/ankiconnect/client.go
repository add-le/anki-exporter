// Package ankiconnect is a small client for the AnkiConnect add-on API.
package ankiconnect

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// apiVersion is the AnkiConnect API version this client speaks.
const apiVersion = 6

// Client calls AnkiConnect over HTTP.
type Client struct {
	url    string
	apiKey string
	http   *http.Client
}

// New returns a client for the AnkiConnect server at url.
// apiKey may be empty when AnkiConnect does not require one.
func New(url, apiKey string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{url: url, apiKey: apiKey, http: httpClient}
}

type request struct {
	Action  string `json:"action"`
	Version int    `json:"version"`
	Key     string `json:"key,omitempty"`
	Params  any    `json:"params,omitempty"`
}

type response struct {
	Result json.RawMessage `json:"result"`
	Error  *string         `json:"error"`
}

// call runs one AnkiConnect action and decodes its result into out.
func (c *Client) call(ctx context.Context, action string, params, out any) error {
	body, err := json.Marshal(request{Action: action, Version: apiVersion, Key: c.apiKey, Params: params})
	if err != nil {
		return fmt.Errorf("encode %s: %w", action, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build %s request: %w", action, err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: AnkiConnect answered HTTP %d", action, res.StatusCode)
	}

	var decoded response
	if err := json.NewDecoder(io.LimitReader(res.Body, 10<<20)).Decode(&decoded); err != nil {
		return fmt.Errorf("decode %s: %w", action, err)
	}
	if decoded.Error != nil {
		return fmt.Errorf("%s: %w", action, errors.New(*decoded.Error))
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(decoded.Result, out); err != nil {
		return fmt.Errorf("decode %s result: %w", action, err)
	}
	return nil
}

// Version returns the AnkiConnect API version.
func (c *Client) Version(ctx context.Context) (int, error) {
	var v int
	err := c.call(ctx, "version", nil, &v)
	return v, err
}

// DeckNames returns the names of every deck.
func (c *Client) DeckNames(ctx context.Context) ([]string, error) {
	var names []string
	err := c.call(ctx, "deckNames", nil, &names)
	return names, err
}

// DeckStats holds the counts Anki shows for one deck today.
type DeckStats struct {
	DeckID      int64  `json:"deck_id"`
	Name        string `json:"name"`
	NewCount    int    `json:"new_count"`
	LearnCount  int    `json:"learn_count"`
	ReviewCount int    `json:"review_count"`
	Total       int    `json:"total_in_deck"`
}

// DeckStats returns today's counts for the given decks, keyed by deck ID.
func (c *Client) DeckStats(ctx context.Context, decks []string) (map[string]DeckStats, error) {
	stats := map[string]DeckStats{}
	if len(decks) == 0 {
		return stats, nil
	}
	err := c.call(ctx, "getDeckStats", map[string]any{"decks": decks}, &stats)
	return stats, err
}

// ReviewsToday returns how many cards were reviewed today, across all decks.
func (c *Client) ReviewsToday(ctx context.Context) (int, error) {
	var n int
	err := c.call(ctx, "getNumCardsReviewedToday", nil, &n)
	return n, err
}
