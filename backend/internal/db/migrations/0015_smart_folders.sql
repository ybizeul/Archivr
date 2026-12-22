-- Smart folders: a saved search shown in the folder list. It holds no documents and has no
-- directory on disk; opening it runs the query. Each user has their own, and the rows go away
-- with the user.
CREATE TABLE smart_folders (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name       TEXT    NOT NULL COLLATE NOCASE CHECK (name <> ''),
    query      TEXT    NOT NULL CHECK (query <> ''),
    created_at TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
    UNIQUE (user_id, name)
);
