package ankiconnect

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeAnki answers AnkiConnect actions from a map and records the requests.
func fakeAnki(t *testing.T, results map[string]string) (*httptest.Server, *[]request) {
	t.Helper()
	var seen []request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("bad request body: %v", err)
		}
		seen = append(seen, req)
		result, ok := results[req.Action]
		if !ok {
			_, _ = w.Write([]byte(`{"result": null, "error": "unsupported action"}`))
			return
		}
		_, _ = w.Write([]byte(`{"result": ` + result + `, "error": null}`))
	}))
	t.Cleanup(srv.Close)
	return srv, &seen
}

func TestCallsSendVersionAndKey(t *testing.T) {
	srv, seen := fakeAnki(t, map[string]string{"version": "6"})
	c := New(srv.URL, "secret", nil)

	v, err := c.Version(context.Background())
	if err != nil || v != 6 {
		t.Fatalf("Version() = %d, %v; want 6, nil", v, err)
	}
	if got := (*seen)[0]; got.Version != apiVersion || got.Key != "secret" || got.Action != "version" {
		t.Fatalf("request = %+v; want action version, version %d, key secret", got, apiVersion)
	}
}

func TestDeckStats(t *testing.T) {
	srv, seen := fakeAnki(t, map[string]string{
		"getDeckStats": `{"1": {"deck_id": 1, "name": "Japanese", "new_count": 20, "learn_count": 3, "review_count": 42, "total_in_deck": 1234}}`,
	})
	c := New(srv.URL, "", nil)

	stats, err := c.DeckStats(context.Background(), []string{"Japanese"})
	if err != nil {
		t.Fatal(err)
	}
	want := DeckStats{DeckID: 1, Name: "Japanese", NewCount: 20, LearnCount: 3, ReviewCount: 42, Total: 1234}
	if stats["1"] != want {
		t.Fatalf("stats = %+v; want %+v", stats["1"], want)
	}
	params, _ := json.Marshal((*seen)[0].Params)
	if string(params) != `{"decks":["Japanese"]}` {
		t.Fatalf("params = %s", params)
	}
}

func TestDeckStatsWithoutDecksSkipsTheCall(t *testing.T) {
	srv, seen := fakeAnki(t, nil)
	stats, err := New(srv.URL, "", nil).DeckStats(context.Background(), nil)
	if err != nil || len(stats) != 0 || len(*seen) != 0 {
		t.Fatalf("got %v, %v, %d calls; want empty, nil, 0 calls", stats, err, len(*seen))
	}
}

func TestAnkiConnectError(t *testing.T) {
	srv, _ := fakeAnki(t, nil)
	_, err := New(srv.URL, "", nil).ReviewsToday(context.Background())
	if err == nil || !strings.Contains(err.Error(), "unsupported action") {
		t.Fatalf("err = %v; want the AnkiConnect error", err)
	}
}

func TestHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "nope", http.StatusForbidden)
	}))
	defer srv.Close()

	_, err := New(srv.URL, "", nil).DeckNames(context.Background())
	if err == nil || !strings.Contains(err.Error(), "HTTP 403") {
		t.Fatalf("err = %v; want HTTP 403", err)
	}
}

func TestUnreachable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()

	if _, err := New(url, "", nil).Version(context.Background()); err == nil {
		t.Fatal("want an error when AnkiConnect is not running")
	}
}
