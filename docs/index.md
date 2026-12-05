---
layout: home
title: Archivr
titleTemplate: Documentation

hero:
  name: Archivr
  text: A self-hosted archive for your scanned paper and PDFs
  tagline: Scan it, drop it in a folder, and find it again in seconds. Every file stays on your disk in a plain folder tree.
  image:
    src: /logo.svg
    alt: Archivr
  actions:
    - theme: brand
      text: Get started
      link: /guide/installation
    - theme: alt
      text: What is Archivr?
      link: /guide/introduction
    - theme: alt
      text: View on GitHub
      link: https://github.com/ybizeul/Archivr

features:
  - icon: 📥
    title: Several ways in
    details: A watch folder for your scanner, email attachments, browser upload, drag and drop, or a whole Paperless-ngx library.
    link: /guide/intake
    linkText: Bringing documents in
  - icon: 🗂️
    title: Inbox for sorting
    details: New documents wait in the Inbox. Fill in title, date, type, correspondent, tags and folder, with suggestions taken from the text.
    link: /guide/inbox
    linkText: Sorting the Inbox
  - icon: 🔎
    title: Full-text search
    details: Search the text of every document, plus titles, tags and correspondents. Accents are ignored and results show where the words were found.
    link: /guide/search
    linkText: Searching
  - icon: 🔤
    title: Text recognition
    details: Scans and photos are read with Tesseract, English and French by default. Pages are turned upright before they are read.
    link: /guide/ocr
    linkText: Text recognition
  - icon: 🔒
    title: Private folders and several users
    details: Local accounts or any OpenID Connect provider. A private folder is invisible to everyone else, admins included.
    link: /guide/users-and-sso
    linkText: Users and single sign-on
  - icon: 🤖
    title: MCP server
    details: Let Cursor, Claude or another AI client browse, search and read your archive, and tidy up metadata, with a personal access token.
    link: /guide/mcp
    linkText: MCP server
  - icon: 📁
    title: Plain files on disk
    details: Documents are stored as <code>10001 - Lease renewal.pdf</code> in folders that mirror your own, with a small sidecar holding the metadata.
    link: /files-on-disk
    linkText: Files on disk
  - icon: 🛟
    title: Backups
    details: Optional continuous replication of the database with Litestream, and a document tree you can back up with any tool.
    link: /guide/backups
    linkText: Backups and Litestream
  - icon: 🐳
    title: One container
    details: The Docker image bundles Tesseract, Poppler and Litestream. One process, one SQLite file, one directory tree.
    link: /guide/deployment
    linkText: Deployment
---

## Quick start

```sh
docker build -t archivr .
docker run -p 8080:8080 -v archivr-data:/data \
  -e PUBLIC_URL=http://localhost:8080 -e INIT_PASSWORD=change-me \
  archivr
```

Open <http://localhost:8080> and sign in with `admin@archivr.local` and the password you set. The [installation guide](/guide/installation) covers the rest.

![The Archivr library, with folders, tags and search](./screenshots/library.png)
