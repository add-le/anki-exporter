// Package collector turns AnkiConnect answers into Prometheus metrics.
package collector

import (
	"context"
	"log/slog"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/add-le/anki-exporter/internal/ankiconnect"
)

const namespace = "anki"

// Anki is what the collector needs from AnkiConnect.
type Anki interface {
	Version(ctx context.Context) (int, error)
	DeckNames(ctx context.Context) ([]string, error)
	DeckStats(ctx context.Context, decks []string) (map[string]ankiconnect.DeckStats, error)
	ReviewsToday(ctx context.Context) (int, error)
}

// Collector asks Anki for fresh numbers on every scrape.
type Collector struct {
	anki    Anki
	timeout time.Duration
	logger  *slog.Logger

	up            *prometheus.Desc
	scrapeSeconds *prometheus.Desc
	reviewsToday  *prometheus.Desc
	decks         *prometheus.Desc
	cardsNew      *prometheus.Desc
	cardsLearning *prometheus.Desc
	cardsReview   *prometheus.Desc
	cardsTotal    *prometheus.Desc
}

// New returns a collector that gives each scrape at most timeout to answer.
func New(anki Anki, timeout time.Duration, logger *slog.Logger) *Collector {
	deck := []string{"deck"}
	return &Collector{
		anki:    anki,
		timeout: timeout,
		logger:  logger,

		up:            prometheus.NewDesc(namespace+"_up", "Whether the last scrape of AnkiConnect succeeded (1) or not (0).", nil, nil),
		scrapeSeconds: prometheus.NewDesc(namespace+"_scrape_duration_seconds", "Time taken to read the numbers from AnkiConnect.", nil, nil),
		reviewsToday:  prometheus.NewDesc(namespace+"_reviews_today", "Cards reviewed today, across all decks.", nil, nil),
		decks:         prometheus.NewDesc(namespace+"_decks", "Number of decks.", nil, nil),
		cardsNew:      prometheus.NewDesc(namespace+"_deck_cards_new", "New cards Anki will show today in the deck.", deck, nil),
		cardsLearning: prometheus.NewDesc(namespace+"_deck_cards_learning", "Cards in learning due today in the deck.", deck, nil),
		cardsReview:   prometheus.NewDesc(namespace+"_deck_cards_review", "Review cards due today in the deck.", deck, nil),
		cardsTotal:    prometheus.NewDesc(namespace+"_deck_cards", "Cards in the deck.", deck, nil),
	}
}

// Describe sends the descriptions of every metric.
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	for _, d := range []*prometheus.Desc{
		c.up, c.scrapeSeconds, c.reviewsToday, c.decks,
		c.cardsNew, c.cardsLearning, c.cardsReview, c.cardsTotal,
	} {
		ch <- d
	}
}

// Collect reads Anki and sends the metrics. When Anki can't be read,
// only anki_up 0 and the scrape duration are sent.
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()

	metrics, err := c.read(ctx)
	up := 1.0
	if err != nil {
		up = 0
		c.logger.Warn("cannot read Anki", "err", err)
	} else {
		for _, m := range metrics {
			ch <- m
		}
	}
	ch <- prometheus.MustNewConstMetric(c.up, prometheus.GaugeValue, up)
	ch <- prometheus.MustNewConstMetric(c.scrapeSeconds, prometheus.GaugeValue, time.Since(start).Seconds())
}

// read builds every Anki metric, or fails without sending a partial set.
func (c *Collector) read(ctx context.Context) ([]prometheus.Metric, error) {
	if _, err := c.anki.Version(ctx); err != nil {
		return nil, err
	}
	names, err := c.anki.DeckNames(ctx)
	if err != nil {
		return nil, err
	}
	stats, err := c.anki.DeckStats(ctx, names)
	if err != nil {
		return nil, err
	}
	reviews, err := c.anki.ReviewsToday(ctx)
	if err != nil {
		return nil, err
	}

	metrics := []prometheus.Metric{
		prometheus.MustNewConstMetric(c.reviewsToday, prometheus.GaugeValue, float64(reviews)),
		prometheus.MustNewConstMetric(c.decks, prometheus.GaugeValue, float64(len(names))),
	}
	for _, s := range stats {
		metrics = append(metrics,
			prometheus.MustNewConstMetric(c.cardsNew, prometheus.GaugeValue, float64(s.NewCount), s.Name),
			prometheus.MustNewConstMetric(c.cardsLearning, prometheus.GaugeValue, float64(s.LearnCount), s.Name),
			prometheus.MustNewConstMetric(c.cardsReview, prometheus.GaugeValue, float64(s.ReviewCount), s.Name),
			prometheus.MustNewConstMetric(c.cardsTotal, prometheus.GaugeValue, float64(s.Total), s.Name),
		)
	}
	return metrics, nil
}
