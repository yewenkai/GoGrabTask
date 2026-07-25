FROM golang:1.25-alpine AS backend
WORKDIR /src
RUN apk add --no-cache ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/gograbtask ./cmd/server

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S gograbtask \
    && adduser -S -G gograbtask -h /app gograbtask \
    && mkdir -p /app/data/uploads \
    && chown -R gograbtask:gograbtask /app
WORKDIR /app
COPY --from=backend /out/gograbtask /usr/local/bin/gograbtask
USER gograbtask
EXPOSE 8080
VOLUME ["/app/data"]
HEALTHCHECK --interval=15s --timeout=3s --start-period=20s --retries=5 \
  CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1
ENTRYPOINT ["/usr/local/bin/gograbtask"]
