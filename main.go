// Command anki-exporter serves Anki review statistics as Prometheus metrics,
// read from the AnkiConnect add-on.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/add-le/anki-exporter/internal/ankiconnect"
	"github.com/add-le/anki-exporter/internal/collector"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "anki-exporter:", err)
		os.Exit(1)
	}
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func run(args []string) error {
	fs := flag.NewFlagSet("anki-exporter", flag.ContinueOnError)
	listen := fs.String("listen", env("ANKI_EXPORTER_LISTEN", ":9765"), "address to serve the metrics on")
	url := fs.String("ankiconnect-url", env("ANKICONNECT_URL", "http://localhost:8765"), "AnkiConnect address")
	apiKey := fs.String("ankiconnect-api-key", env("ANKICONNECT_API_KEY", ""), "AnkiConnect API key, if it requires one")
	timeout := fs.Duration("timeout", 5*time.Second, "time limit for reading Anki on each scrape")
	showVersion := fs.Bool("version", false, "print the version and exit")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *showVersion {
		fmt.Println(version)
		return nil
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	anki := ankiconnect.New(*url, *apiKey, &http.Client{Timeout: *timeout})
	registry := prometheus.NewRegistry()
	registry.MustRegister(
		collector.New(anki, *timeout, logger),
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, `<!doctype html><title>Anki exporter</title><h1>Anki exporter</h1><p><a href="metrics">Metrics</a></p>`)
	})

	server := &http.Server{
		Addr:              *listen,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errc := make(chan error, 1)
	go func() {
		logger.Info("serving metrics", "listen", *listen, "ankiconnect", *url, "version", version)
		errc <- server.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		logger.Info("shutting down")
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
