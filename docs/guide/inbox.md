# Sorting the Inbox

New documents wait in the **Inbox**, a system folder that cannot be renamed, moved or deleted. Go through them one at a time, fill in the details and file them. Or tick several that share a folder and details, and file them as a batch with **File all**. See [Filing several documents at once](#filing-several-documents-at-once).

![Filing a new document from the inbox](../screenshots/inbox.png)

## What you fill in

| Field | Notes |
| --- | --- |
| Title | Up to 120 characters. It becomes part of the file name. |
| Date | The date on the document. Newest and oldest sorting follows it. |
| Type | For example Letter or Invoice. A type name that does not exist yet is created. |
| Correspondent | Who the document is from or to, up to 200 characters. A new name is added to the list when you save. |
| Tags | As many as you like. |
| Folder | Where the file will live. The **New folder** button next to the picker makes one without leaving the card. |
| Valid until | Optional. See [Trash and expiry](./trash-and-expiry). |

### Suggestions

Archivr proposes dates and titles it finds in the document's text. Nothing is saved until you apply one.

## Moving through the queue

- The up and down arrows move through the queue.
- Tick the box beside a document to add it to a batch. Shift-click ticks a range of documents, and shift-click on a ticked box unticks a range.

### Narrowing the queue

The bar above the queue filters it by **Type** and **Correspondent**, and by **Tags**. Tags match all of the ones you pick. The counts beside each choice show how many documents match.

### Keyboard shortcuts

| Key | Action |
| --- | --- |
| `J` / `K` | Next and previous document in the queue. |
| `F` | File the open document. |
| `T` | Focus the title. |
| `S` | Focus the folder. |
| `Ctrl/⌘ K` | Open search, from any screen. |

## Filing several documents at once

Use **File all** when a batch of documents goes to the same folder and shares some details, such as a scanned bundle from one sender.

1. Tick the documents to file. If you tick none, the batch is the whole queue, or only the documents that match the filters above it.
2. Open any document and fill in its card. **Folder** is required. Change any other field the batch should share.
3. Click **File selected** when you have ticked documents, or **File all** when you have not. The count on the button is the number of documents in the batch.
4. Check the dialog, which lists the changes, and click **File all**.

Only the fields you changed on the card are applied to the batch. Every other field stays as each document has it.

- **Folder** is always applied.
- **Date**, **Type** and **Correspondent** are applied when you enter a value.
- **Valid until** is applied when you change it. Clearing it clears it on every document in the batch.
- **Tags** you add are merged with the tags each document already has. Tags you remove from the card are not taken off the other documents. Emptying the tags field removes every tag from every document in the batch.
- **Title** is never changed. Each document keeps its own, so the title is not needed for a batch.

Archivr files the documents one after another and shows how many could not be filed. Documents that fail stay in the Inbox, and the rest are filed. Ticks are cleared when the batch is done.

**File all** is unavailable until the whole inbox has loaded in the background, so a large inbox may take a moment to become ready.

## Reading the document

Open any document beside the folder list. If it was scanned sideways, turn it. Turning is only a display setting: the file is never changed, and the text is read again with the new orientation. You can also step to the previous or next document, download the file, or use the icon buttons in the top right to favorite, share, replace the file with a new scan, or delete the document. Replacing keeps the number, title, folder and tags.

![A document beside its title, date, type, correspondent, tags and folder](../screenshots/document.png)

## Where the file goes

When you file a document, Archivr renames and moves the file to match, for example `10001 - Lease renewal.pdf` in `Home/Lease/`. See [Files on disk](../files-on-disk).
