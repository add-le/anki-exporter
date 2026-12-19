package collector

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/add-le/anki-exporter/internal/ankiconnect"
)

type fakeAnki struct {
	err     error
	decks   []string
	stats   map[string]ankiconnect.DeckStats
	reviews int
}

func (f fakeAnki) Version(context.Context) (int, error) { return 6, f.err }
func (f fakeAnki) DeckNames(context.Context) ([]string, error) {
	return f.decks, nil
}
func (f fakeAnki) DeckStats(context.Context, []string) (map[string]ankiconnect.DeckStats, error) {
	return f.stats, nil
}
func (f fakeAnki) ReviewsToday(context.Context) (int, error) { return f.reviews, nil }

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestCollect(t *testing.T) {
	anki := fakeAnki{
		decks: []string{"Default", "Japanese"},
		stats: map[string]ankiconnect.DeckStats{
			"1": {DeckID: 1, Name: "Default", Total: 0},
			"2": {DeckID: 2, Name: "Japanese", NewCount: 20, LearnCount: 3, ReviewCount: 42, Total: 1234},
		},
		reviews: 57,
	}
	c := New(anki, time.Second, quiet)

	want := `
# HELP anki_deck_cards Cards in the deck.
# TYPE anki_deck_cards gauge
anki_deck_cards{deck="Default"} 0
anki_deck_cards{deck="Japanese"} 1234
# HELP anki_deck_cards_learning Cards in learning due today in the deck.
# TYPE anki_deck_cards_learning gauge
anki_deck_cards_learning{deck="Default"} 0
anki_deck_cards_learning{deck="Japanese"} 3
# HELP anki_deck_cards_new New cards Anki will show today in the deck.
# TYPE anki_deck_cards_new gauge
anki_deck_cards_new{deck="Default"} 0
anki_deck_cards_new{deck="Japanese"} 20
# HELP anki_deck_cards_review Review cards due today in the deck.
# TYPE anki_deck_cards_review gauge
anki_deck_cards_review{deck="Default"} 0
anki_deck_cards_review{deck="Japanese"} 42
# HELP anki_decks Number of decks.
# TYPE anki_decks gauge
anki_decks 2
# HELP anki_reviews_today Cards reviewed today, across all decks.
# TYPE anki_reviews_today gauge
anki_reviews_today 57
# HELP anki_up Whether the last scrape of AnkiConnect succeeded (1) or not (0).
# TYPE anki_up gauge
anki_up 1
`
	err := testutil.CollectAndCompare(c, strings.NewReader(want),
		"anki_up", "anki_reviews_today", "anki_decks",
		"anki_deck_cards", "anki_deck_cards_new", "anki_deck_cards_learning", "anki_deck_cards_review")
	if err != nil {
		t.Fatal(err)
	}
}

func TestCollectWhenAnkiIsDown(t *testing.T) {
	c := New(fakeAnki{err: errors.New("connection refused")}, time.Second, quiet)

	want := `
# HELP anki_up Whether the last scrape of AnkiConnect succeeded (1) or not (0).
# TYPE anki_up gauge
anki_up 0
`
	if err := testutil.CollectAndCompare(c, strings.NewReader(want), "anki_up", "anki_reviews_today", "anki_deck_cards"); err != nil {
		t.Fatal(err)
	}
	// Only anki_up and the scrape duration: no stale or partial numbers.
	if n := testutil.CollectAndCount(c); n != 2 {
		t.Fatalf("got %d metrics; want 2", n)
	}
}

func TestDescribeMatchesCollect(t *testing.T) {
	anki := fakeAnki{decks: []string{"A"}, stats: map[string]ankiconnect.DeckStats{"1": {Name: "A"}}}
	problems, err := testutil.CollectAndLint(New(anki, time.Second, quiet))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Errorf("lint: %s: %s", p.Metric, p.Text)
	}
}
