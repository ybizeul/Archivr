# Installation

The easiest way to run Archivr is the official image, `ghcr.io/ybizeul/archivr`. It includes Tesseract (English, French, German, Spanish, Italian, Portuguese, Dutch and Polish) and Poppler, so text recognition and previews work out of the box. You do not need to build anything.

## Run with Docker

```sh
docker run -p 8080:8080 -v archivr-data:/data -v archivr-db:/db \
  -e PUBLIC_URL=http://localhost:8080 -e INIT_PASSWORD=change-me \
  ghcr.io/ybizeul/archivr:latest
```

Open <http://localhost:8080> and sign in with `admin@archivr.local` and the password you set in `INIT_PASSWORD`.

::: warning Remove INIT_PASSWORD once you can sign in
While `INIT_PASSWORD` is set, it resets that account's password and role on **every** start. Remove it from the container's settings after your first sign-in.
:::

The `-v archivr-data:/data` volume holds your documents, the trash holding area, preview images and the watch folder. The `-v archivr-db:/db` volume holds the SQLite database (`archivr.db`) and **must not be an NFS volume** (SQLite WAL is unreliable on NFS). See [Files on disk](../files-on-disk).

## Run with Docker Compose

```yaml
services:
  archivr:
    image: ghcr.io/ybizeul/archivr:latest
    ports:
      - "8080:8080"
    environment:
      PUBLIC_URL: http://localhost:8080
      JWT_SECRET: "<a long random string>"
      INIT_PASSWORD: change-me
    volumes:
      - archivr-data:/data
      - archivr-db:/db
    restart: unless-stopped

volumes:
  archivr-data:
  archivr-db:
```

::: tip Set JWT_SECRET
Without `JWT_SECRET`, a random key is used on every start. Everyone is signed out after a restart, and every [share link](./sharing) stops working. Generate one with `openssl rand -hex 32`.
:::

## Choosing a version

The image is published to the GitHub container registry by the repository's `Container` workflow:

| Tag | Contents |
| --- | --- |
| `latest` | The most recent build from the `main` branch, and the most recent release tag. |
| `<tag>`, such as `v1.2.0` | The build for a release tag. Use it to stay on one version. |
| `dev` | The most recent build from any other branch. It changes with every push to those branches. |

For a server you do not want to change without warning, pin a release tag and update it deliberately. Back up first (see [Backups](./backups)).

## Run from source

If you want to change Archivr itself, or build your own image, see the [development guide](../development). Without Tesseract, documents are marked OCR `skipped`. Without Poppler, PDFs get no text and no preview. **Admin → Text recognition** says what is missing, and **Run OCR again** fixes skipped documents once the tools are installed.

## Next

- [First steps](./first-steps)
- [Deployment behind a reverse proxy or on Kubernetes](./deployment)
- [All configuration variables](../configuration)
