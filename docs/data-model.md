# Data model

SQLite, in `DATA_DIR/archivr.db`. Migrations are embedded in the binary from `backend/internal/db/migrations/` and applied in order, each in its own transaction. `schema_migrations` records what has run.

Connections are set to WAL mode, with foreign keys on and one open connection, so writes never contend.

## Tables

### `folders`

Mirrors the folder tree under `DATA_DIR/documents`.

| Column | Notes |
| --- | --- |
| `id` | Row ID. `1` is the INBOX system folder, created by the first migration. |
| `parent_id` | `NULL` at the top level. `ON DELETE RESTRICT`: a folder with children cannot be removed. |
| `name` | No `/`, not empty. |
| `path` | Full path such as `Home/Lease`. Unique, and unique case-insensitively (`folders_path_nocase`). |
| `private_owner_id` | `NULL` for a shared folder. Otherwise the user it is private to (`ON DELETE RESTRICT`: an account that owns private data cannot be deleted). The folder and everything beneath it are visible to that user only. The check walks the folder's own path and its ancestors, so a subfolder needs no flag of its own. A folder created inside a private folder, or moved out of one, is flagged with the same owner. |
| `is_system` | `1` for INBOX and Trash. They cannot be renamed, moved or deleted. Trash (path `Trash`) is where deleted documents and expired documents go. It is an ordinary folder on disk, separate from `DATA_DIR/trash`. |

### `documents`

One row per archived file.

| Column | Notes |
| --- | --- |
| `id` | The document number, shown as "No. 10000". `AUTOINCREMENT`, with the sequence seeded to `9999`, so the first issued number is 10000 and numbers are never reused. |
| `title` | Free text, up to 120 characters. Sanitised before it becomes a file name. |
| `document_date` | `YYYY-MM-DD`, or `NULL` until someone sets it. A check constraint enforces the format. |
| `type_id` | Optional. `ON DELETE RESTRICT`: a type in use cannot be removed. |
| `correspondent_id` | Who the document is from or to. Optional, `ON DELETE RESTRICT`: see `correspondents`. Searchable: its name is indexed with the tags. |
| `stamp` | Optional short label (up to 100 characters) overlaid on the document and its thumbnail. Empty string when unset. |
| `folder_id` | Where the file lives. Required. |
| `filename` | Name on disk, relative to its folder: `<ID> - <title>.<ext>`. |
| `mime` | From content sniffing, not from the file name. |
| `size`, `sha256` | Bytes and checksum. `sha256` is unique (`documents_sha256_unique`). |
| `source` | `upload`, `watch`, `imap` or `paperless`. |
| `source_ref` | `name\|size` for uploads and watch files, Message-ID for mail, `host#id` (the Paperless server and document ID) for Paperless. |
| `ocr_status` | `pending`, `done`, `failed` or `skipped` (no OCR engine installed). |
| `ocr_error` | Last error message from OCR, empty otherwise. |
| `rotation` | `0`, `90`, `180` or `270`: degrees clockwise the browser turns the document for display, and OCR turns its pages the same way. The file on disk is never rotated. Default `0`, set by the rotate buttons. Changing it reads the text again. |
| `valid_until` | `YYYY-MM-DD`, the last day the document is valid, or `NULL` when it does not expire. The day after, a sweep moves the document into the Trash folder. The date stays on the document. Taking an expired document out of Trash clears it, so it is not trashed again. |
| `private_owner_id` | `NULL` for nearly every document: it is private through its folder. Set only when a document leaves a private folder for the shared Trash, by hand or by expiry, so it stays hidden from other users there. Moving it anywhere else clears it. `ON DELETE RESTRICT`, like the folder column. |
| `created_at`, `updated_at` | UTC timestamps. |

Indexes: folder, type, OCR status, date, created, valid until.

### `document_types`

`name` is unique and case-insensitive. `color` is a free-form value the UI maps to a palette colour.

### `correspondents`

The correspondent value list. `name` is unique and case-insensitive, and names are at most 200 characters. A name typed on a document that is not in the list yet is added when the document is saved, in the same transaction.

### `tags`, `document_tags`

Tags are unique and case-insensitive. Links are cascade-deleted with the document or tag.

### `document_favorites`

One row per user and document that the user marked as favorite, so every user has their own list. Rows are cascade-deleted with the user or the document.

### `folder_favorites`

One row per user and folder that the user pinned to their favorites, so every user has their own list. Rows are cascade-deleted with the user or the folder. Only folders the user can see are listed, so a private folder pinned by its owner stays hidden from everyone else.

### `smart_folders`

One row per saved search: `user_id`, `name` (unique per user, case-insensitive) and `query`, in the search grammar. Matching documents are found each time the smart folder is opened, so nothing links it to documents or to the disk. Rows are cascade-deleted with the user.

### `document_content`

One row per document, written by the OCR worker.

| Column | Notes |
| --- | --- |
| `body` | Extracted text. Pages are joined with a blank line. |
| `engine` | Recorded as `tesseract` for every document today, including PDFs read from their text layer. |
| `languages` | Tesseract language codes used, such as `eng+fra`. |

### `documents_fts`

FTS5 virtual table over `title`, `body`, `tags`, `type_name` and `folded`, with `document_id UNINDEXED`. Tokenised with `unicode61 remove_diacritics 2`. `folded` is the same text with accents, ligatures and stroke letters reduced (`Café` matches `cafe`, `cœur` matches `coeur`). Snippets are read from the original columns. The store rewrites the index when the folding rules change.

The store layer keeps it in step with the document rows, inside the same transaction as each change. Nothing else writes to it.

### `users`

| Column | Notes |
| --- | --- |
| `email` | Unique, case-insensitive. The sign-in identifier. |
| `role` | `admin` or `user`. |
| `password_hash` | argon2id. Empty for accounts that only sign in through SSO. |

### `api_tokens`

Personal access tokens, for tools such as MCP clients. Rows go away with their user.

| Column | Notes |
| --- | --- |
| `user_id` | The owner. The token acts as this user, with the same view of private folders. |
| `name` | A label the user chose. |
| `token_hash` | Hex SHA-256 of the token. Unique. The token itself is never stored. |
| `prefix` | The first characters of the token, shown in the list. |
| `created_at`, `last_used_at`, `expires_at`, `revoked_at` | UTC timestamps. `last_used_at` is updated at most once a minute. A token with `revoked_at` set or `expires_at` in the past is not accepted. |

### `settings`

Key and JSON value. Keys in use:

| Key | Contents |
| --- | --- |
| `auth` | SSO settings: enable flag, issuer, client ID and secret, admin group, `disable_local_login`. |
| `imap` | Host, port, TLS mode, user, password, mailbox, poll interval. |
| `ocr` | Languages, time limit per page, enabled flag. |

Secrets are stored here in plain text. They are masked in every API response.

### `ingest_log`

Records what has been imported, so repeated scans and polls do nothing new.

| Column | Notes |
| --- | --- |
| `source`, `source_ref`, `sha256` | Primary key. |
| `document_id` | The document it produced. Set to `NULL` when that document is deleted. A record with no document no longer counts as "already imported", so the same source can be filed again. |

## On disk

```
DATA_DIR/documents/<folder path>/<ID> - <title>.<ext>
DATA_DIR/documents/<folder path>/<ID> - <title>.<ext>
DATA_DIR/documents/<folder path>/<ID> - <title>.<ext>.archivr.json   (sidecar)
DATA_DIR/trash/<id>-<nanoseconds>-<name>                             (short-lived, see Delete)
DATA_DIR/cache/thumbs/<sha[:2]>/<sha>-480.jpg                        (previews)
```

### Sidecar

Written after each commit, and rewritten on each change. Its fields are the document's number, title, date, type name, correspondent, tags, source, source reference and checksum:

```json
{
  "id": 10000,
  "title": "Landlord letter",
  "document_date": "2026-03-04",
  "type": "Letter",
  "tags": ["lease", "2026"],
  "source": "watch",
  "source_ref": "scan-0001.pdf|482113",
  "sha256": "…"
}
```

A sidecar write that fails is logged, and the change still stands. The database is the source of truth. The sidecar is a copy kept beside the file. There is no rebuild command yet.

### Expiry

On start and then every hour, `archive.Service.ExpireDocuments` moves each document whose `valid_until` is before today (server local time) into the Trash folder, the same way a manual move works: the file, sidecar and row change together. Deleting a document from the app files it there too. Documents in Trash can be moved back out. The library's "all documents" view and global search leave Trash out; opening the Trash folder shows them. Deleting a document that is already in Trash removes the row and the file. |

### Delete

`DELETE /documents/{id}` moves the file and its sidecar into `DATA_DIR/trash/` inside the transaction, then removes the row. If the transaction fails, the files move back. After the commit the trashed copy is removed. **This removal is permanent.** The app uses it for a document that is already in the Trash folder, and for Empty Trash, which deletes every document in that folder. The Delete button, and expiry, file a document into that folder instead. That is a folder move, not this.

## Invariants

- `documents.folder_id` always names a folder whose `path` matches the file's directory on disk.
- Every document row has its file in the folder it names, and every file in a folder has a row, except during an operation that is still in progress.
- `documents_fts` has one row per document. It is updated in the same transaction as the document.
- A folder with documents or subfolders cannot be deleted. Renaming or moving a folder moves its directory and its subtree. INBOX and Trash cannot be renamed, moved or deleted.
