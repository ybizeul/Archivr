# Development guide

This page is for people who build, change or test Archivr. If you only want to run it, see the [installation guide](./guide/installation).

## Stack

- **Backend:** Go, SQLite (FTS5 search), no CGO.
- **Frontend:** React, Mantine, TanStack Query. The web app is embedded in the Go binary.
- **OCR:** Tesseract (English and French by default) and Poppler for PDFs.
- **Sign-in:** OpenID Connect (SSO), or local accounts.

## Design notes

- [Architecture](./architecture): packages, mutation rules, intake, OCR, search, security notes.
- [Data model](./data-model): tables and what they hold.
- [HTTP API](./api): every route under `/api/v1`.

## Repository layout

| Path | Contents |
| --- | --- |
| `backend/` | The Go module. `cmd/archivr` is the entry point, `internal/` holds the packages. |
| `frontend/` | The React app (Vite). |
| `docs/` | This documentation site (VitePress), including the architecture, data model and API notes, and the README screenshots. |
| `deploy/` | Deployment examples, including Kubernetes. |
| `Dockerfile` | The container image: Archivr, Tesseract, Poppler and Litestream. |
| `mise.toml` | Tool versions and the development tasks. |

## Running in development

Requirements: Go 1.27, Node 24 or later, `tesseract` with `eng` and `fra` data, and `poppler` (`pdftoppm`, `pdftotext`). On macOS:

```sh
brew install tesseract tesseract-lang poppler
mise install            # Go and Node, per mise.toml
cp .env.example .env    # then set INIT_PASSWORD for the first sign-in
mise run dev            # backend on :8080, Vite on :5173
```

Open <http://localhost:5173> and sign in with `INIT_ADMIN_EMAIL` and `INIT_PASSWORD`.

Without Tesseract the app still runs. Documents are marked OCR `skipped`, and **Admin → Text recognition** says what is missing. Without Poppler, PDFs get no text and no preview. Installing the tools and pressing **Run OCR again** fixes skipped documents.

Useful tasks (see `mise.toml`):

| Task | What it does |
| --- | --- |
| `mise run dev` | Backend and Vite dev server together. |
| `mise run back` | Backend only, with `.env` loaded. |
| `mise run front` | Vite dev server only. |
| `mise run test` | Backend tests, all packages. |
| `mise run build-frontend` | Builds the web app and copies it into the Go embed directory. |
| `mise run security` | Runs `govulncheck` on the backend and `npm audit` on `frontend/` and `docs/`. |

`mise run build-frontend` keeps `backend/cmd/archivr/dist/.gitkeep`, so a fresh checkout still builds. Run it before `go build` when you want a binary that serves the current web app.

## Testing

```sh
mise run test                      # backend, all packages
cd backend && go test -race ./...  # with the race detector
cd frontend && npm run lint && npm run build
mise run security                  # Go toolchain/deps + npm audit
```

`.github/workflows/security.yml` runs these checks plus a Trivy container image scan on pushes to `main`, pull requests, and a weekly schedule. `renovate.json` configures Renovate to open weekly update PRs for Go modules, npm packages, container base images, Litestream, and GitHub Actions.

## Building the image

The official image, `ghcr.io/ybizeul/archivr`, is built and published by the `Container` workflow, so you only need this to test a change to the `Dockerfile` or the code before it is pushed:

```sh
docker build -t archivr .
```

## Screenshots

The images in `docs/screenshots/` come from a throwaway instance filled with made-up documents. Do not use screenshots of a real archive.

## Working on this documentation

The documentation is a [VitePress](https://vitepress.dev) site in `docs/`. Pages are Markdown files.

```sh
cd docs
npm install
npm run dev        # live preview at http://localhost:5173/
npm run build      # production build into docs/.vitepress/dist
npm run preview    # serve the production build
```

| Path | Contents |
| --- | --- |
| `docs/index.md` | The home page. |
| `docs/guide/` | User and administrator guides. |
| `docs/configuration.md`, `files-on-disk.md` | Reference pages. |
| `docs/api.md`, `data-model.md`, `architecture.md` | Technical reference. |
| `docs/.vitepress/config.mts` | Site title, navigation and sidebar. |
| `docs/.vitepress/theme/` | Theme colours, shared with the web app. |
| `docs/public/` | Files served as they are: logo and icons. |

To add a page, create the Markdown file and add it to the `sidebar` in `docs/.vitepress/config.mts`. The build fails on a broken internal link, so run `npm run build` before you push.

### Publishing

`.github/workflows/docs.yml` builds the site and deploys it to GitHub Pages on every push to `main` that touches `docs/`. Pull requests that touch `docs/` are built but not deployed.

One-time setup: in the repository, open **Settings → Pages** and set **Source** to **GitHub Actions**.

The site is served from the custom domain `archivr.tynsoe.org`, set in **Settings → Pages**, so its files live at the root. The workflow reads the base path from the Pages URL and passes it as `DOCS_BASE`: `/` with a custom domain, `/<repo>/` without one. When you build locally, `DOCS_BASE` defaults to `/`.
