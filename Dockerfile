# Kestrel server: Go API + embedded web UI, with ffmpeg (video thumbnails)
# and poppler-utils (PDF thumbnails).

FROM node:24-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS server
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
COPY --from=web /web/build ./internal/web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/kestrel ./cmd/kestrel

FROM alpine:3.22
# mailcap provides /etc/mime.types, so files are served with the right type.
# poppler-data and font-liberation let PDF thumbnails show CJK text and text
# in the common fonts that PDFs don't embed.
RUN apk add --no-cache ffmpeg poppler-utils poppler-data font-liberation mailcap ca-certificates tzdata \
    && adduser -D -u 1000 kestrel \
    && mkdir -p /data /cache \
    && chmod 1777 /cache
# /cache is world-writable (with the sticky bit) so the container works with
# any PUID/PGID, not just 1000; a new named volume copies these permissions.
COPY --from=server /out/kestrel /usr/local/bin/kestrel
USER kestrel
# HOME must be writable for any PUID: fontconfig keeps its cache there.
ENV KESTREL_LIBRARY=/data \
    KESTREL_CACHE=/cache \
    HOME=/tmp
VOLUME /cache
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s \
    CMD wget -qO /dev/null http://127.0.0.1:8080/api/health || exit 1
ENTRYPOINT ["kestrel"]
