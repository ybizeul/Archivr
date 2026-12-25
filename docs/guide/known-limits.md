# Known limits

- **Deleting a document files it in Trash.** Open Trash, at the bottom of the folder list, to restore it or delete it for good. Deleting it from Trash removes the file and its sidecar. That step cannot be undone.
- **HEIC photos are rejected** with a message. Convert them to JPEG or PNG first.
- **Word thumbnails are approximate.** Archivr draws the first page itself, with substitute fonts and without footers, text boxes or list numbers. Characters outside the Latin, Greek and Cyrillic scripts show as grey blocks. The document itself is not affected.
- **Email intake reads unread messages only.** Mail is marked read after its attachments are filed.
- **Files over 100 MB are refused.**
- **One server process per data directory.** SQLite and the file tree are not shared between instances.
- **Text recognition depends on installed tools.** The Docker image includes Tesseract (English, French, German, Spanish, Italian, Portuguese, Dutch and Polish) and Poppler. Outside the container, without Tesseract, documents are marked OCR `skipped`, and without Poppler, PDFs get no text and no preview. **Admin → Text recognition** says what is missing, and **Run OCR again** fixes skipped documents once the tools are installed.
- **PDF OCR reads the first 40 pages.** Later pages of a very long scan are not read.
- **No database rebuild from sidecars yet.** The sidecars hold the metadata, but no tool restores the database from them. See [Backups](./backups).
- **A single share link cannot be revoked.** Delete the document, or change `JWT_SECRET` to end every link. See [Sharing](./sharing).
- **The Paperless import progress is kept in memory**, so it is empty after a restart.
