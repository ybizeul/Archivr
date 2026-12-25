# syntax=docker/dockerfile:1

# 1. Web app: the React build that the Go binary embeds.
FROM node:26-alpine AS web
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
COPY frontend/scripts ./scripts
RUN npm ci
COPY frontend/ ./
RUN npm run build

# 2. Server: one static binary with the web app inside.
FROM golang:1.27-alpine AS api
ARG VERSION=dev
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=web /src/frontend/dist/ ./cmd/archivr/dist/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/archivr ./cmd/archivr

# 3. Runtime: the server plus the OCR tools it calls. Tesseract reads the western
# languages below (English and French are on by default, the rest are ticked in
# Admin -> Text recognition), and the OSD data lets it detect sideways pages.
FROM alpine:3.25
ARG TARGETARCH

# Litestream replicates the database when LITESTREAM_REPLICA_URL is set. It is always
# present, but unused unless that variable is set. Pinned by version and checksum.
ARG LITESTREAM_VERSION=0.5.21
RUN set -eux; \
    case "$TARGETARCH" in \
      amd64) ls_arch=x86_64; ls_sha=c6bf22d41d4d33a1b7bdcab72babba74f412d20b3404ac4079dd32902c914cb6 ;; \
      arm64) ls_arch=arm64;  ls_sha=9633042e7586712b44412c8e4326175cb27ffd23f44696a2cea82100685be066 ;; \
      *) echo "unsupported architecture: $TARGETARCH" >&2; exit 1 ;; \
    esac; \
    wget -qO /tmp/litestream.tar.gz "https://github.com/benbjohnson/litestream/releases/download/v${LITESTREAM_VERSION}/litestream-${LITESTREAM_VERSION}-linux-${ls_arch}.tar.gz"; \
    echo "${ls_sha}  /tmp/litestream.tar.gz" | sha256sum -c -; \
    tar -xzf /tmp/litestream.tar.gz -C /usr/local/bin litestream; \
    rm /tmp/litestream.tar.gz

RUN apk upgrade --no-cache

RUN apk add --no-cache \
      ca-certificates tzdata \
      tesseract-ocr tesseract-ocr-data-osd \
      tesseract-ocr-data-eng tesseract-ocr-data-fra tesseract-ocr-data-deu tesseract-ocr-data-spa \
      tesseract-ocr-data-ita tesseract-ocr-data-por tesseract-ocr-data-nld tesseract-ocr-data-pol \
      poppler-utils font-urw-base35 font-liberation \
 && adduser -D -h /data archivr \
 && mkdir -p /db && chown archivr:archivr /db
COPY --from=api /out/archivr /usr/local/bin/archivr
COPY --chmod=755 deploy/docker/entrypoint.sh /usr/local/bin/entrypoint.sh
COPY deploy/docker/litestream.yml /etc/litestream.yml

USER archivr
ENV LISTEN_ADDR=:8080 \
    DATA_DIR=/data \
    DB_PATH=/db/archivr.db \
    WATCH_DIR=/data/ingest
VOLUME ["/data", "/db"]
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
