# Sharing a document

Send one document to someone who has no account, with a link that expires when you choose.

## Create a link

Open the document and choose the **Share** icon in the top right. Pick an expiry between one minute and one year. Copy the link and send it.

The link opens at `/share/{token}` in the web app. The person sees the title, date and file, and can view or download it.

## What the recipient can see

| Visible | Not visible |
| --- | --- |
| Title, document date, file name, file type and size | Folder, tags, correspondent and OCR text |
| The file itself | Any other document |

The link grants nothing else. It is not a session.

## How links work

A share link is a signed token (HS256) that holds the document number and its own expiry. Nothing is stored on the server.

- **Expiry.** After the expiry, the link answers "expired".
- **Revoking.** A single link cannot be cancelled. Deleting the document ends it, and so does changing `JWT_SECRET`, which ends **every** link.
- **Restarts.** Both sessions and links are signed with keys derived from `JWT_SECRET`. If you do not set it, a random key is used per run, and every link stops working when Archivr restarts.
- **Privacy.** Responses are sent with `Cache-Control: private, no-store` and `Referrer-Policy: no-referrer`.

::: warning
Set `JWT_SECRET` before you send links you expect to last. See [Configuration](../configuration).
:::

## Through the API

`POST /api/v1/documents/{id}/share` creates a link. `GET /api/v1/shares/{token}` and `GET /api/v1/shares/{token}/file` need no sign-in. See [Share links in the HTTP API](../api#share-links).
