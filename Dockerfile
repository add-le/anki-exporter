# Build on the machine's own platform, cross-compile for the target one
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /anki-exporter .

FROM gcr.io/distroless/static:nonroot
COPY --from=build /anki-exporter /anki-exporter
EXPOSE 9765
USER nonroot:nonroot
ENTRYPOINT ["/anki-exporter"]
