# Importing from Paperless-ngx

Archivr can import a whole [Paperless-ngx](https://docs.paperless-ngx.com) library, keeping each document's details.

## Run an import

In **Admin → Paperless**:

1. Enter the address of your Paperless-ngx server.
2. Enter an API token (in Paperless: **My Profile**). The token only needs to read documents.
3. Press **Test connection**.
4. Press **Start import**.

The import runs in the background and the screen shows progress. You can cancel it. Documents already filed stay filed.

## What is carried over

- Each document keeps its title, date, document type, correspondent and tags. Document types that do not exist yet are created.
- The **original file** is imported. When Archivr cannot read the original (a Word file, for example), the PDF that Paperless made of it is used.
- Archivr reads every file again with its own [text recognition](./ocr). The text Paperless extracted is not copied.
- Nothing is changed in Paperless.

## Where documents go

Documents go to the Inbox, or to a folder you pick.

### File by tag

Before you start, you can map Paperless tags to Archivr folders, so documents are filed directly instead of landing in the Inbox.

1. Press **Get tag lists** to read the tags from Paperless. Every tag appears with its document count and a folder picker. Use the filter, or the "only unmapped" switch, to find tags.
2. Pick a folder for each tag you want to map. **New folder** creates one without leaving the screen.
3. Start the import. Starting saves the rules first.

How the rules work:

- Rules are **ordered**. A document goes to the folder of the first rule whose tag it carries.
- A document that matches no rule goes to the folder chosen above.
- Tags match without regard to case.
- Folders must already exist.

### Applying rules to documents already in Archivr

The rules also apply to documents already in the archive, whether an earlier run imported them or the same file is there under another name, but **only** to those still waiting in the Inbox.

- A document that already has a folder, whether a rule or you put it there, is never moved.
- A document that matches no rule is not moved either.
- The result screen counts how many documents were filed this way.

That makes the rules a way to sort out an earlier import that is still in the Inbox: set them, then run the import again.

## Running it again

Running an import again only adds what is new.

- Documents already imported are skipped without being downloaded again.
- A document whose bytes already exist in Archivr is reported as a **duplicate**.
- A run stops at once when Paperless rejects the token, and after ten failures in a row.

## Self-signed certificates

A server with a self-signed or internal certificate needs **Ignore SSL certificate errors**. It is off by default. With it on, the certificate is **not checked at all**, so use it only on a network you trust. Adding your certificate authority to the system trust store is the safer fix.

## Through the API

See [Admin: Paperless import](../api#admin-paperless-import) in the HTTP API.
