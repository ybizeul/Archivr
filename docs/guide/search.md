# Searching

Press `Ctrl/⌘ K` anywhere to search. Archivr looks in the text of every document, as well as titles, tags, types and correspondents.

![Search results with the matching words highlighted](../screenshots/search.png)

## How a query is read

- Your query is split into words. Each word matches from its **start**, so `leas` finds "lease". All words must match.
- **Accents and ligatures are ignored.** `coeur` finds `cœur`, `cafe` finds `Café`, and `o` finds `ø`.
- A number on its own finds that document first, ahead of text matches: `10043`, `No. 10043` and `#10043` all work.
- Quotes, asterisks and other symbols are treated as plain text, so a stray character cannot break a search.
- Results are ranked by relevance, and show where the words were found.

## Search criteria {#criteria}

The library's search bar also takes criteria, which you can mix with words:

| Criterion | Example |
| --- | --- |
| `title:` | `title:lease` (words in the title, from their start, as in plain search) |
| `type:` | `type:Invoice` |
| `correspondent:` | `correspondent:"City Power"` |
| `date:` | `date:2025`, `date:2025-03`, `date:2025-01..2025-06`, `date:>=2025-01-01` |
| `ocr:` | `ocr:failed` (`done`, `pending`, `failed` or `skipped`) |
| `tag:` | `tag:paid` |

Terms next to each other must all match. Use `OR` for either, `NOT` to exclude, and parentheses to group: `(type:Invoice OR type:Receipt) NOT tag:paid`.

To keep a search, save it as a [smart folder](./organizing#smart).

## What is searched

| Searched | Notes |
| --- | --- |
| Document text | From the PDF text layer or [OCR](./ocr). Empty until recognition finishes. |
| Title | |
| Tags | |
| Type | |
| Correspondent | Indexed with the tags. |

Documents in **Trash** are left out of the "all documents" view and of global search. Open the Trash folder to see them.

Private folders of other users never appear. See [Private folders](./organizing#private).

## Combining search with filters

In the library you can filter by folder, type, tag, date range and recognition state while you search. Sort by relevance, newest, oldest, date or title.

## Through the API

`GET /api/v1/documents?q=…` takes the same query, and an [MCP client](./mcp) can use `search_documents`. See the [HTTP API](../api#documents) for every filter.
