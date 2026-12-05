# Files on disk

Archivr keeps every document in a plain folder tree that mirrors your folders, so your archive stays usable without Archivr.

```
DATA_DIR/
  archivr.db                     index, metadata, search
  documents/
    INBOX/10000 - Landlord letter.pdf
    Home/Lease/10001 - Lease renewal.pdf
  cache/thumbs/                  preview images, named by content hash
  ingest/                        watch folder
```

## Naming

Documents are named `<number> - <title>.<ext>`, for example `10001 - Lease renewal.pdf`.

- Numbers start at **10000** and are never reused, even after a document is deleted.
- The title is sanitised before it becomes a file name. Names are checked for path traversal and reserved characters.
- Filing, renaming or moving a document renames or moves the file, and its sidecar goes with it.

## Sidecars

Each document also has a small `….archivr.json` sidecar beside it with its number, title, date, type, tags and checksum:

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

The sidecars keep the metadata next to the files, but **no tool rebuilds the database from them yet**. A failed sidecar write is logged, and the change still stands: the database is the source of truth.

## Other folders

| Path | Purpose |
| --- | --- |
| `documents/` | Your files, in folders that mirror the folder list. `INBOX` and `Trash` are ordinary folders on disk. |
| `trash/` | A short-lived holding area used while a document is being deleted, so a failed delete can be rolled back. It is **not** a recovery bin. Use the Trash folder in the library for that. |
| `cache/thumbs/` | Preview images, named by content hash. Safe to delete: they are rebuilt. |
| `ingest/` | The watch folder. Imported files move to `.imported/`, rejects to `.rejected/`. |

## Working with the files directly

You can read, copy and back up `documents/` with any tool. Do not rename, move or delete files by hand while Archivr runs: the database decides where each file belongs. At startup, Archivr moves a stray file back to where the database says it belongs, and reports files it cannot account for.

See [Data model](./data-model#on-disk) and [Architecture](./architecture#interrupted-moves-and-the-startup-reconciler) for the details.
