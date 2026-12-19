# Anki Exporter

[![GPLv3 License](https://img.shields.io/badge/License-GPL%20v3-yellow.svg)](https://opensource.org/licenses/)
[![Language Go](https://img.shields.io/badge/Language-go-blue)](https://go.dev/)
[![Prometheus](https://img.shields.io/badge/Metrics-prometheus-orange)](https://prometheus.io/)
[![CI](https://github.com/add-le/anki-exporter/actions/workflows/ci.yml/badge.svg)](https://github.com/add-le/anki-exporter/actions/workflows/ci.yml)

Prometheus exporter for [Anki](https://apps.ankiweb.net/): the cards due in each deck and the reviews of the day, read from the [AnkiConnect](https://ankiweb.net/shared/info/2055492159) add-on, ready for a Grafana dashboard.

## Features

- Reads Anki on each scrape, so the numbers are always those of the moment
- Per deck: new, learning and review cards due today, and the deck size
- Cards reviewed today, number of decks, and whether Anki answered (`anki_up`)
- When Anki is closed, only `anki_up 0` is sent: no stale numbers
- AnkiConnect API key support
- One static binary, or a 20 MB distroless image for amd64 and arm64
- Tested against a fake AnkiConnect; CI runs `go vet`, the race detector and golangci-lint

## Installation

With Go:

```bash
  go install github.com/add-le/anki-exporter@latest
```

With Docker:

```bash
  docker run -d -p 9765:9765 -e ANKICONNECT_URL=http://192.168.1.10:8765 ghcr.io/add-le/anki-exporter:0.1
```

From the sources:

```bash
  git clone https://github.com/add-le/anki-exporter.git
  cd anki-exporter
  go build .
```

## Usage

Anki desktop must be running with AnkiConnect. When the exporter runs on another machine, let AnkiConnect listen on the network: in Anki, Tools → Add-ons → AnkiConnect → Config, set `"webBindAddress": "0.0.0.0"`.

```bash
  anki-exporter -ankiconnect-url http://localhost:8765
```

| Flag | Environment variable | Default | |
|---|---|---|---|
| `-listen` | `ANKI_EXPORTER_LISTEN` | `:9765` | address of the metrics page |
| `-ankiconnect-url` | `ANKICONNECT_URL` | `http://localhost:8765` | AnkiConnect address |
| `-ankiconnect-api-key` | `ANKICONNECT_API_KEY` | | AnkiConnect API key, if set in its config |
| `-timeout` | | `5s` | time limit for reading Anki on each scrape |
| `-version` | | | print the version |

Metrics, on `http://localhost:9765/metrics`:

```
anki_up 1
anki_reviews_today 57
anki_decks 2
anki_deck_cards{deck="Default"} 0
anki_deck_cards{deck="Japanese"} 1234
anki_deck_cards_new{deck="Japanese"} 20
anki_deck_cards_learning{deck="Japanese"} 3
anki_deck_cards_review{deck="Japanese"} 42
anki_scrape_duration_seconds 0.003
```

Prometheus scrape configuration:

```yaml
scrape_configs:
  - job_name: anki
    static_configs:
      - targets: ["localhost:9765"]
```

Cards left to study today, for a Grafana panel:

```promql
sum(anki_deck_cards_new + anki_deck_cards_learning + anki_deck_cards_review)
```

On Kubernetes, [deploy/kubernetes.yaml](deploy/kubernetes.yaml) has a Deployment and a Service: set `ANKICONNECT_URL` to the machine running Anki.

## Running Tests

```bash
  go test -race ./...
```

## Authors

- [@add-le](https://github.com/add-le)

## License

[GPL v3](https://github.com/add-le/anki-exporter/blob/main/LICENSE)
