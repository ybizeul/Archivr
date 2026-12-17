# Backups and Litestream

An Archivr archive has three parts to protect:

| Part | Where | Notes |
| --- | --- | --- |
| Your files | `DATA_DIR/documents/` | The documents themselves, in plain folders. |
| The database | `/db/archivr.db` (`DB_PATH`) | Metadata, folders, users, settings and the search index. |
| Sidecars | beside each document | A small `….archivr.json` with the metadata. |

The preview cache (`cache/`) can always be rebuilt, and `ingest/` only holds files waiting to be imported.

::: warning Sidecars are not a restore path yet
Sidecars keep the metadata next to the files, but **no tool rebuilds the database from them yet**. Back up the database as well as the files.
:::

## A simple backup

Stop writing (or take volume snapshots), then copy both `DATA_DIR` and the `/db` directory (`DB_PATH`). Any tool works, because documents are plain files: `rsync`, `restic`, `borg`, a ZFS or LVM snapshot, or your NAS.

## Migrating from Litestream

Continuous replication with Litestream is no longer used; the SQLite database now lives on a dedicated, non-NFS `/db` volume (`DB_PATH=/db/archivr.db`).

If you are upgrading an existing deployment that had `LITESTREAM_REPLICA_URL` enabled and there is no database at `DB_PATH` yet, the container entrypoint performs a **one-time restore** from `LITESTREAM_REPLICA_URL` into `DB_PATH` before starting Archivr:

- Once the database is restored and verified, remove `LITESTREAM_REPLICA_URL` (and any `AWS_*` credentials) from your environment.
- If `DB_PATH` already exists, `LITESTREAM_REPLICA_URL` is ignored and Archivr starts normally without Litestream.

## Secrets in the database

Secrets such as the mail password and the OIDC client secret are stored in plain text in the database, and masked in every API response. Protect backups of the database accordingly.
