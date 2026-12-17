#!/bin/sh
# Starts Archivr with its SQLite database at DB_PATH (default /db/archivr.db)
# and documents in DATA_DIR (/data).
#
# Litestream replication is no longer used. If LITESTREAM_REPLICA_URL is still set
# and no database exists at DB_PATH yet, perform a one-time restore from the replica
# into DB_PATH before starting Archivr.
set -eu

DB_PATH="${DB_PATH:-/db/archivr.db}"
export DB_PATH

if [ -n "${LITESTREAM_REPLICA_URL:-}" ]; then
	if [ ! -f "$DB_PATH" ]; then
		echo "entrypoint: migrating database from Litestream replica to $DB_PATH (one-time restore)" >&2
		litestream restore -config /etc/litestream.yml -if-db-not-exists -if-replica-exists "$DB_PATH"
		echo "entrypoint: Litestream replication is no longer used; you can remove LITESTREAM_REPLICA_URL once verified." >&2
	else
		echo "entrypoint: $DB_PATH already exists; Litestream replication is no longer used and LITESTREAM_REPLICA_URL is ignored." >&2
	fi
fi

exec /usr/local/bin/archivr
