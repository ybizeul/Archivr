# Trash and expiry

## Trash

Deleting a document files it in **Trash**, a system folder at the bottom of the folder list. Nothing is lost yet.

From Trash you can:

- **Restore** a document by moving it back to a folder.
- **Delete it for good.** This removes the file and its sidecar. It cannot be undone.
- **Empty Trash** (admins only) to delete every document in it in one step.

::: danger Permanent
Deleting from Trash removes the file from disk. Back up before you empty Trash if you are unsure.
:::

The "all documents" view and global search leave Trash out. Open the Trash folder to see its documents.

A **private** document that goes to Trash stays private there, so other users still cannot see it. Emptying Trash only deletes what the person emptying it can see.

## Expiry dates

Give a document a **Valid until** date, such as the last day of an insurance certificate. The date is the last valid day: the day after, Archivr moves the document to Trash.

- On start, and then every hour, Archivr moves every document whose date is before today (server local time).
- The date stays on the document.
- Taking an expired document out of Trash **clears** its date, so it is not trashed again, unless you set a new date at the same time.

You can set the date when you upload, in the Inbox, on the document page, or through the [API](../api#documents).
