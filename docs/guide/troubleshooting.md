# Troubleshooting

Run with `DEBUG=1` for verbose logs. Errors that need attention are logged at error level.

## I cannot sign in

| Symptom | Cause and fix |
| --- | --- |
| "Invalid credentials" | Wrong email or password. Both failures show the same message. For the first admin, use `INIT_ADMIN_EMAIL` (default `admin@archivr.local`) and `INIT_PASSWORD`. |
| Too many attempts (`429`) | Sign-in is rate limited for 15 minutes. Wait, or sign in from a browser the account already knows. |
| Busy (`503`) | Too many password checks at once. Retry after the number of seconds in `Retry-After`. |
| Local login is disabled | **Disable local login** is on. Use single sign-on. |
| Locked out after turning SSO on | Set the admin group **before** the first SSO sign-in. An admin who signs in without it is demoted. |
| Password reset on every restart | `INIT_PASSWORD` is still set. Remove it. |

## Everyone is signed out after a restart, and share links break

`JWT_SECRET` is not set, so a random key is made on each run. Set it. See [Configuration](../configuration).

## Single sign-on fails

- Register the callback URL shown in **Admin → Sign-in** with your provider. It must match `PUBLIC_URL`.
- Behind a proxy, set `PUBLIC_URL` and `TRUST_PROXY` ([Deployment](./deployment#reverse-proxy)).
- If sign-out does not end the provider session, set `OIDC_LOGOUT_URL`.

## Requests from a script return `403 CROSS_ORIGIN`

A request that is not `GET`, `HEAD` or `OPTIONS` is refused when the browser marks it as coming from another site. Clients outside a browser send neither `Sec-Fetch-Site` nor a mismatching `Origin`, so check that your tool does not add them. JSON bodies need `Content-Type: application/json`.

## A document is stuck, or has no text

| Status | What to do |
| --- | --- |
| `skipped` | Tesseract is not installed. Install it, then **Run OCR again**. |
| `failed` | Read the error on the document. A page past its time limit fails the document: raise the limit in **Admin → Text recognition**. |
| `pending` | It is queued. A scanner re-queues pending work every 30 seconds. |
| `done` but empty | The scan may be blank or unreadable. Turn it upright and read it again. |
| No preview, PDF has no text | Poppler is missing. |

## Files in the watch folder are not imported

- A file must be unchanged for at least two scans and two seconds old. Wait a moment.
- A PDF that is not complete (no end-of-file marker) is held until it changes.
- Look in `.rejected/` inside the watch folder. Unsupported files are moved there.
- A duplicate (same bytes) is not stored again.
- Check that `WATCH_DIR` points where your scanner writes.

## Mail intake finds nothing

- Only **unread** messages are read.
- Only attachments with a real file name are imported.
- Use **Test connection** in **Admin**. A `502 IMAP_FAILED` carries the server's reason.

## Upload fails

| Error | Meaning |
| --- | --- |
| `409 DUPLICATE` | The same bytes are already filed. The message names the document number. |
| `413 TOO_LARGE` | Over 100 MB, Archivr's limit. A reverse proxy with a smaller body limit also stops uploads: raise it to 100 MB. |
| `415 UNSUPPORTED_TYPE` | Not PDF, PNG, JPEG, TIFF or WebP. HEIC is not supported. |

## Archivr will not start with Litestream

"no replica ... but archivr.db exists": seed the replica from the existing database before enabling replication. See [Backups](./backups#rules-to-follow).

## The log reports a file that nobody owns

At startup Archivr repairs interrupted moves, and **reports and leaves alone** what it cannot fix: a file missing everywhere, two files claiming one number, or a file no row owns. Look at the paths in the error log and fix them by hand. See [Architecture](../architecture#interrupted-moves-and-the-startup-reconciler).

## Still stuck?

Open an issue at [github.com/ybizeul/Archivr/issues](https://github.com/ybizeul/Archivr/issues) with the version, how you run it and the relevant log lines. Remove secrets first.
