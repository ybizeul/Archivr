# Installation

The easiest way to run Archivr is the Docker image. It includes Tesseract (English and French) and Poppler, so text recognition and previews work out of the box.

## Run with Docker

Build the image from the repository, then start it:

```sh
docker build -t archivr .
docker run -p 8080:8080 -v archivr-data:/data \
  -e PUBLIC_URL=http://localhost:8080 -e INIT_PASSWORD=change-me \
  archivr
```

Open <http://localhost:8080> and sign in with `admin@archivr.local` and the password you set in `INIT_PASSWORD`.

::: warning Remove INIT_PASSWORD once you can sign in
While `INIT_PASSWORD` is set, it resets that account's password and role on **every** start. Remove it from the container's settings after your first sign-in.
:::

The `-v archivr-data:/data` volume holds everything: the database, your documents, the trash holding area, preview images and the watch folder. See [Files on disk](../files-on-disk).

## Run with Docker Compose

```yaml
services:
  archivr:
    build: .
    ports:
      - "8080:8080"
    environment:
      PUBLIC_URL: http://localhost:8080
      JWT_SECRET: "<a long random string>"
      INIT_PASSWORD: change-me
    volumes:
      - archivr-data:/data
    restart: unless-stopped

volumes:
  archivr-data:
```

::: tip Set JWT_SECRET
Without `JWT_SECRET`, a random key is used on every start. Everyone is signed out after a restart, and every [share link](./sharing) stops working. Generate one with `openssl rand -hex 32`.
:::

## Use a published image

The repository's `Container` workflow builds the image and publishes it to the GitHub container registry as `ghcr.io/<owner>/archivr`. A push to a branch updates `:latest`, and a tag publishes `:<tag>`. If you fork the project, your own fork publishes to your own namespace.

## Run from source

For development, or to run without a container, see the [development guide](../development). Without Tesseract, documents are marked OCR `skipped`. Without Poppler, PDFs get no text and no preview. **Admin → Text recognition** says what is missing, and **Run OCR again** fixes skipped documents once the tools are installed.

## Next

- [First steps](./first-steps)
- [Deployment behind a reverse proxy or on Kubernetes](./deployment)
- [All configuration variables](../configuration)
