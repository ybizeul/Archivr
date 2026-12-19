# MCP server for AI clients

Archivr includes a [Model Context Protocol](https://modelcontextprotocol.io) (MCP) server. Connect an AI client such as Cursor or Claude, and it can browse your folders, search, and read documents with their metadata and text. It can also fix a document's metadata.

## What it can and cannot do

| Can | Cannot |
| --- | --- |
| Browse folders | Upload documents |
| List and search documents | Replace a file |
| Read a document with its metadata and text | Delete anything |
| Fetch the original file (up to 10 MB) | Change a document's file or text |
| Edit title, date, type, correspondent, stamp, tags, folder and expiry | Manage users, settings or tokens |

It sees and changes only what **its owner** can. Private folders of other users do not exist for it, and admins get no exception.

## 1. Create a token

Sign in, open the account menu and choose **API access**. Create a token with a name, and optionally an expiry (1 to 3650 days).

- A token looks like `arc_…`.
- It is **shown once**. Only its SHA-256 is stored.
- A token opens only `/api/v1/mcp`. It does not work for any other route, and a session does not work for MCP.
- Each user can hold 50 live tokens.
- A token stops working when it is revoked, when it expires, or when its owner is deleted.

## 2. Connect a client

The endpoint is `https://<your archivr>/api/v1/mcp`, over Streamable HTTP, with a bearer token on every request.

### Cursor

Add this to `.cursor/mcp.json`:

```json
{
  "mcpServers": {
    "archivr": {
      "url": "https://archive.example.org/api/v1/mcp",
      "headers": { "Authorization": "Bearer arc_…" }
    }
  }
}
```

### Clients that only speak stdio

Bridge with `mcp-remote`:

```sh
npx mcp-remote https://archive.example.org/api/v1/mcp \
  --header "Authorization: Bearer arc_…"
```

## Tools

The first six are read-only. The last three change metadata.

| Tool | What it does |
| --- | --- |
| `list_folders` | Lists every folder, the top level, or the direct subfolders of one. |
| `list_documents` | Lists documents, with folder, type, tag and date filters and sorting. |
| `search_documents` | Searches, ranked by relevance, with snippets where matching words are in `**bold**`. Same rules as [search](./search). |
| `get_document` | Returns the metadata and the text. Long texts are paged with `offset` and `max_chars`. |
| `get_document_file` | Returns the original file, as an image or as an embedded PDF. |
| `list_catalog` | Lists types, correspondents and tags with their document counts, to find values for filters. |
| `update_document` | Edits title, date, type, correspondent, stamp, tags, folder or expiry. Fields left out stay as they are. |
| `add_document_tags` | Adds tags and keeps the others. |
| `remove_document_tags` | Removes tags, matched without regard to case. |

A resource template, `archivr://documents/{id}`, reads one document as its metadata (JSON) and its text (plain text).

Full parameters and result shapes are in the [HTTP API reference](../api#mcp-server).

## Example prompts

- "Find my 2025 insurance certificates and tell me when each expires."
- "List the documents in Inbox that mention 'electricity' and suggest tags."
- "Tag every document from the Landlord correspondent with `lease`."

## Security

- Every tool acts as the token's owner, never as an unrestricted system user.
- The endpoint is stateless. There is no session to hijack, and a revoked token stops at once.
- Treat a token like a password. Prefer a short expiry, and one token per client so each can be revoked alone.

See the [architecture security notes](../architecture#security-notes) for the reasoning.
