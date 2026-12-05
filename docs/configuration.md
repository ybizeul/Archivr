# Configuration

Archivr is configured in two places:

- **Environment variables**, for the server itself. Listed below, and in `.env.example` in the repository.
- **The Admin screens**, for mail intake (IMAP), sign-in (OIDC), text recognition languages and time limits, and the Paperless import. These are stored in the database, not in environment variables.

## Environment variables

| Variable | Default | Purpose |
| --- | --- | --- |
| `LISTEN_ADDR` | `:8080` | Address the server listens on. |
| `PUBLIC_URL` | derived from the request | External address, for the SSO callback and links. When unset, derived from the request, using `X-Forwarded-Host` and `X-Forwarded-Proto` if `TRUST_PROXY` is set. |
| `DATA_DIR` | `./data` | Holds `archivr.db`, `documents/`, `trash/`, `cache/`, and `ingest/` by default. |
| `WATCH_DIR` | `DATA_DIR/ingest` | Folder polled for new files. Imported files move to `.imported/`, rejects to `.rejected/`. |
| `OIDC_LOGOUT_URL` | from the provider's discovery document | Provider logout endpoint used when signing out with SSO. Set it when the provider does not advertise `end_session_endpoint`, or to use a different one. When set, sign-out skips discovery. |
| `TRUST_PROXY` | off | Set behind a proxy you control, to the number of proxies in front of Archivr: `1` for Traefik alone, `2` for a CDN in front of Traefik. Any value that is not a number means `1`. Reads `X-Forwarded-For`, `X-Forwarded-Host` and `X-Forwarded-Proto`. The client address is the `X-Forwarded-For` entry the outermost proxy added. Too high a number lets clients choose their address and get around sign-in limits. |
| `JWT_SECRET` | random per run | Signs session cookies and share links. Set it, or everyone is signed out and every share link stops working on restart. |
| `INIT_ADMIN_EMAIL` | `admin@archivr.local` | The first admin account. |
| `INIT_PASSWORD` | unset | Bootstrap password. **Applied on every start while set.** It resets that account's password and role, so remove it once you can sign in. |
| `DEBUG` | off | Verbose logging. |
| `DB_PATH` | `DATA_DIR/archivr.db` | Location of the SQLite file. Set by the container when Litestream is enabled. |
| `LITESTREAM_REPLICA_URL` | unset | Enables continuous replication with Litestream, for example `s3://bucket/archivr`. See [Backups and Litestream](./guide/backups). |

### Container only

| Variable | Default | Purpose |
| --- | --- | --- |
| `ARCHIVR_LOCAL_DB` | `/tmp/archivr.db` | Where the database lives on the container's local disk when Litestream is enabled. |
| `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_REGION` | unset | Credentials for an S3 replica. |

The container image sets `LISTEN_ADDR=:8080`, `DATA_DIR=/data` and `WATCH_DIR=/data/ingest`.

## Example `.env`

```sh
LISTEN_ADDR=:8080
PUBLIC_URL=https://archive.example.org
DATA_DIR=./data
TRUST_PROXY=1
JWT_SECRET=<output of: openssl rand -hex 32>
INIT_ADMIN_EMAIL=admin@archivr.local
INIT_PASSWORD=changeme   # remove after the first sign-in
```

## Settings in the Admin screens

| Screen | What it holds | Guide |
| --- | --- | --- |
| Sign-in | OIDC issuer, client ID and secret, admin group, disable local login. | [Users and single sign-on](./guide/users-and-sso) |
| Mail intake | IMAP host, port, TLS, user, password, mailbox, poll interval. | [Bringing documents in](./guide/intake#email) |
| Text recognition | Enable, languages, time limit per page. | [Text recognition](./guide/ocr) |
| Paperless | Server address, API token, certificate checks, tag-to-folder rules. | [Importing from Paperless-ngx](./guide/paperless) |
| Users and types | Accounts, roles, document types. | [Users and single sign-on](./guide/users-and-sso) |

Secrets are never returned by the API. A set secret comes back as `********`, and sending `********` back keeps the stored value.

## Limits

| Limit | Value |
| --- | --- |
| Upload size | 100 MB |
| Share link lifetime | 1 minute to 365 days |
| Personal access tokens per user | 50 |
| Minimum password length | 12 characters |
| Document title | 120 characters |
| Correspondent name | 200 characters |
