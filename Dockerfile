# syntax=docker/dockerfile:1

# 1. Web app: the React build that the Go binary embeds.
FROM node:25-alpine AS web
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
COPY frontend/scripts ./scripts
RUN npm ci
COPY frontend/ ./
RUN npm run build

# 2. Server: one static binary with the web app inside.
FROM golang:1.27-alpine AS api
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=web /src/frontend/dist/ ./cmd/archivr/dist/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/archivr ./cmd/archivr

# 3. Runtime: the server plus the OCR tools it calls. Tesseract reads the western
# languages below (English and French are on by default, the rest are ticked in
# Admin -> Text recognition), and the OSD data lets it detect sideways pages.
FROM alpine:3.25
ARG TARGETARCH

# Litestream is kept only for one-time migration restores when LITESTREAM_REPLICA_URL
# is set and no database exists at DB_PATH yet. Pinned by version and checksum.
ARG LITESTREAM_VERSION=0.5.20
RUN set -eux; \
    case "$TARGETARCH" in \
      amd64) ls_arch=x86_64; ls_sha=4e1688865b0b3e064de9ca3c6b4145389c4835b05c416e584f034b9c3bf424f6 ;; \
      arm64) ls_arch=arm64;  ls_sha=3d6161620c67fbaa040e17a3cc829216199ecb6b0e0773d77ea93b0c75230328 ;; \
      *) echo "unsupported architecture: $TARGETARCH" >&2; exit 1 ;; \
    esac; \
    wget -qO /tmp/litestream.tar.gz "https://github.com/benbjohnson/litestream/releases/download/v${LITESTREAM_VERSION}/litestream-${LITESTREAM_VERSION}-linux-${ls_arch}.tar.gz"; \
    echo "${ls_sha}  /tmp/litestream.tar.gz" | sha256sum -c -; \
    tar -xzf /tmp/litestream.tar.gz -C /usr/local/bin litestream; \
    rm /tmp/litestream.tar.gz

RUN apk add --no-cache \
      ca-certificates tzdata \
      tesseract-ocr tesseract-ocr-data-osd \
      tesseract-ocr-data-eng tesseract-ocr-data-fra tesseract-ocr-data-deu tesseract-ocr-data-spa \
      tesseract-ocr-data-ita tesseract-ocr-data-por tesseract-ocr-data-nld tesseract-ocr-data-pol \
      poppler-utils \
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
