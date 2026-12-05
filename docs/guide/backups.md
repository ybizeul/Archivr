# Backups and Litestream

An Archivr archive has three parts to protect:

| Part | Where | Notes |
| --- | --- | --- |
| Your files | `DATA_DIR/documents/` | The documents themselves, in plain folders. |
| The database | `DATA_DIR/archivr.db` | Metadata, folders, users, settings and the search index. |
| Sidecars | beside each document | A small `….archivr.json` with the metadata. |

The preview cache (`cache/`) can always be rebuilt, and `ingest/` only holds files waiting to be imported.

::: warning Sidecars are not a restore path yet
Sidecars keep the metadata next to the files, but **no tool rebuilds the database from them yet**. Back up the database as well as the files.
:::

## A simple backup

Stop writing (or take a volume snapshot), then copy `DATA_DIR`. Any tool works, because documents are plain files: `rsync`, `restic`, `borg`, a ZFS or LVM snapshot, or your NAS.

## Continuous replication with Litestream

The image includes [Litestream](https://litestream.io). It is **off** unless `LITESTREAM_REPLICA_URL` is set. Without it, the database stays in `DATA_DIR` and nothing changes.

```sh
docker run -p 8080:8080 -v archivr-data:/data \
  -e PUBLIC_URL=https://archive.example.org \
  -e LITESTREAM_REPLICA_URL=s3://my-bucket/archivr \
  -e AWS_ACCESS_KEY_ID=… -e AWS_SECRET_ACCESS_KEY=… -e AWS_REGION=eu-west-1 \
  ghcr.io/ybizeul/archivr:latest
```

For S3, set `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, and `AWS_REGION` when your provider needs it. For a local folder, use `file:///path/to/replica`.

### What changes when it is on

- The database runs from the container's **local disk** at `/tmp/archivr.db` (`ARCHIVR_LOCAL_DB` changes this). It is not under `DATA_DIR`, so SQLite never writes its WAL to a network volume. Documents, the ingest folder and the rest stay in `DATA_DIR`.
- On every start, the database is **restored from the newest replica**. Litestream then streams every change while Archivr runs.
- Litestream runs Archivr as its child process and forwards shutdown signals, so `docker stop` and pod termination stop both cleanly.

### Rules to follow

::: danger Run exactly one container per replica
Including during upgrades. Two Litestream processes writing the same replica corrupt it, and every later restore inherits the damage. On Kubernetes, use a StatefulSet (as in `deploy/k8s/archivr.yaml`) or a Deployment with `strategy: Recreate`. The default `RollingUpdate` starts the new pod before it stops the old one.
:::

- **Enabling it on an existing archive.** If there is no replica yet but `DATA_DIR/archivr.db` exists, the container refuses to start. Starting would create an empty database beside your real documents. Copy the database to the local path, then run `litestream replicate -once` with the same config so the first snapshot is written before the first start.
- **Replication covers the database only.** Keep the `documents/` folder backed up as well. Files written after the last replicated change can exist without a database row. Their sidecars still hold the metadata.

## Restoring

1. Start with an empty local database and the same `LITESTREAM_REPLICA_URL`. The entrypoint restores from the newest replica.
2. Make sure `DATA_DIR/documents/` is back in place.
3. Start Archivr. At startup it repairs interrupted moves and reports anything it cannot fix in the log, at error level.

## Secrets in the database

Secrets such as the mail password and the OIDC client secret are stored in plain text in the database, and masked in every API response. Protect backups of the database accordingly.
