# Introduction

Archivr is a self-hosted archive for your scanned paper and PDFs.

Documents arrive from a scanner folder, by email, or by upload. Each one gets a number, is read with OCR so you can search its text, and is filed into folders you choose. Every file is also kept on disk in a plain folder tree, so your archive stays usable without Archivr.

![The library, with folders, tags and search](../screenshots/library.png)

## How it works

1. **Intake.** A document arrives through the [watch folder, email, upload or a Paperless import](./intake). Archivr checks what the file really is, refuses duplicates, and gives it a number starting at 10000.
2. **Recognition.** The text is read in the background: from the text layer of a PDF, or with Tesseract for scans and photos. See [Text recognition](./ocr).
3. **Sorting.** The document waits in the [Inbox](./inbox) until you give it a title, a date, a type, a correspondent, tags and a folder.
4. **Finding.** The library, filters and [full-text search](./search) bring it back, whether you remember the title or a single sentence from page two.

## Features

- **Several ways in.** Watch folder, email attachments, browser upload, drag and drop, and [Paperless-ngx import](./paperless).
- **Inbox for sorting.** Go through new documents one at a time, with suggested dates and titles, or file a ticked group in one go.
- **Full-text search.** Accents and ligatures are ignored, words match from their start, and results show where the words were found. `Ctrl/⌘ K` searches from anywhere.
- **Text recognition.** English and French by default, with pages turned upright before they are read.
- **Folders, types, tags.** Browse as cards or as a list, and narrow by type, tag, date range or recognition state.
- **Favorites.** Bookmark documents and folders. Each user has their own.
- **Private folders.** Visible to you only, in the folder list, in search, in tags and in counts.
- **Previews you can fix.** Turn a sideways scan without changing the file, download it, or replace it with a new scan that keeps its number, title, folder and tags.
- **Expiry dates.** A document with a "valid until" date moves to Trash the day after.
- **Trash.** Deleted documents go to Trash first.
- **Share links.** Send one document to someone without an account, with a link that expires when you choose.
- **MCP server.** Connect an [AI client](./mcp) to browse, search and read your documents.
- **Several users.** Local accounts, or single sign-on with any OpenID Connect provider.
- **Plain files on disk.** See [Files on disk](../files-on-disk).
- **Backups.** Back up the database and the document tree with any tool. See [Backups](./backups).

## What it is made of

Archivr is one Go process with SQLite for the index and a React web app embedded in the binary. OCR uses Tesseract and Poppler. If you want the details, read the [architecture](../architecture) and the [data model](../data-model).

## Where to go next

- New here? [Install Archivr](./installation) and follow the [first steps](./first-steps).
- Running it for a household or a team? See [users and single sign-on](./users-and-sso) and [deployment](./deployment).
- Building against it? See the [HTTP API](../api) and the [MCP server](./mcp).
