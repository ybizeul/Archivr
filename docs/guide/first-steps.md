# First steps

Once Archivr is [running](./installation), sign in and follow these steps.

## 1. Bring in a few documents

Put some files in the watch folder, which is `ingest/` inside the data directory, or press **Upload** in the web app. You can also drop files anywhere on the page.

See [Bringing documents in](./intake) for every way to get documents into Archivr.

## 2. Sort the Inbox

Open **Inbox**. Give each document a title and a folder, and file it. Archivr suggests dates and titles it finds in the text.

![Filing a new document from the inbox](../screenshots/inbox.png)

See [Sorting the Inbox](./inbox) for the shortcuts and for filing several documents at once.

## 3. Set up what you need in Admin

In **Admin**, configure whatever applies to you:

| Setting | Guide |
| --- | --- |
| Mail intake (IMAP) | [Bringing documents in](./intake#email) |
| Single sign-on | [Users and single sign-on](./users-and-sso) |
| Text recognition languages and time limit | [Text recognition](./ocr) |
| Document types | [Folders, types and tags](./organizing#types) |
| More accounts | [Users and single sign-on](./users-and-sso) |
| Paperless-ngx import | [Importing from Paperless-ngx](./paperless) |

## 4. Find a document

Press `Ctrl/⌘ K` anywhere to search. A number on its own, such as `10043`, finds that document.

![Search results with the matching words highlighted](../screenshots/search.png)

## Good habits

- Set `JWT_SECRET` so sessions and share links survive a restart.
- Remove `INIT_PASSWORD` after your first sign-in.
- Back up the `documents/` folder, and the database too ([Backups](./backups)).
