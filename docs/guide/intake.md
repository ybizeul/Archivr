# Bringing documents in

A new document always lands in the [Inbox](./inbox), whichever way it arrived. Archivr then reads its text and waits for you to file it.

| Way in | Best for |
| --- | --- |
| [Watch folder](#watch-folder) | A scanner, or a folder kept in sync by another tool. |
| [Email](#email) | Forwarding bills and letters that arrive as attachments. |
| [Upload](#upload) | One-off files from your browser. |
| [Paperless-ngx](./paperless) | Moving an existing library. |

## Supported files

Archivr decides what a file is from its **bytes**, not from its name or from the mail header. These types are accepted:

- PDF
- PNG
- JPEG
- TIFF
- WebP

HEIC photos are recognised and rejected with a message. Convert them to JPEG or PNG first. Files over 100 MB are refused.

## Duplicates

Every document has a SHA-256 checksum. A second copy of the same bytes is reported as a duplicate and is not stored again, whatever its name or where it came from. The message names the document number that already holds it.

Each import also records a source reference, so repeated scans and polls do nothing new and retries are safe.

## Watch folder

Point your scanner, or a sync tool, at the watch folder. By default it is `ingest/` inside the data directory. Change it with [`WATCH_DIR`](../configuration).

- A file is imported only when its size and modification time are unchanged across scans and it is at least two seconds old, so a file that is still being copied is never read.
- A PDF with no end-of-file marker is held in place and read again when it changes.
- Imported files move to `.imported/` inside the watch folder, and rejected ones to `.rejected/`. A name clash gets " (n)" added.

## Email

Configure mail intake in **Admin** after the first start. It is stored in the database, not in environment variables: host, port, TLS mode, user, password, mailbox and poll interval. Use **Test connection** to check the settings, and the mailbox list to pick the folder to watch.

- Only **unread** messages are read.
- Attachments with a real file name are imported.
- The message is marked read after its attachments are handled.
- Connections retry on transient errors, with backoff.

::: tip
Give Archivr its own mailbox, or a folder that a mail rule fills. Because it reads unread messages only, it will not touch the mail you have already read.
:::

## Upload

Press **Upload** in the web app, or drop files anywhere on the page. The same rules apply as for the other ways in. An incomplete PDF is refused as unsupported.

You can also send a file to the API with `POST /api/v1/documents`. See the [HTTP API](../api#documents).

## After intake

- Each document gets a number, starting at 10000. Numbers are never reused.
- Text recognition is queued. See [Text recognition](./ocr).
- The document waits in the Inbox. See [Sorting the Inbox](./inbox).
