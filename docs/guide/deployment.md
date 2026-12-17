# Deployment

Archivr is one process: the API, the web app, the OCR workers and the two intake loops. It keeps its state in one SQLite file and one directory tree, both under `DATA_DIR`.

::: warning One instance per data directory
SQLite and the file tree are not shared between instances. Never run two Archivr processes against the same data directory.
:::

## Container

Run the official image, `ghcr.io/ybizeul/archivr`, pinned to a release tag where you can (see [Choosing a version](./installation#choosing-a-version)). It listens on port 8080, keeps documents in the `/data` volume, and keeps the SQLite database in the `/db` volume. Defaults baked into the image:

| Variable | Value |
| --- | --- |
| `LISTEN_ADDR` | `:8080` |
| `DATA_DIR` | `/data` |
| `DB_PATH` | `/db/archivr.db` |
| `WATCH_DIR` | `/data/ingest` |

The container runs as the unprivileged user `archivr`, so both `/data` and `/db` must be writable by it. On Kubernetes, set `fsGroup: 1000`. The `/db` volume must be local/block storage and **not an NFS volume** (Archivr refuses to open a SQLite database on an NFS mount). The readiness endpoint is `GET /healthz`, which returns `{ "status": "ok" }`.

Always set:

- `PUBLIC_URL`: the address people use, for SSO callbacks and links.
- `JWT_SECRET`: so sessions and share links survive restarts.
- `INIT_PASSWORD` for the first start only. Remove it afterwards.

See the [configuration reference](../configuration).

## Reverse proxy {#reverse-proxy}

Put Archivr behind a proxy that terminates HTTPS. Set:

```sh
PUBLIC_URL=https://archive.example.org
TRUST_PROXY=1
```

`TRUST_PROXY` is the number of proxies in front of Archivr: `1` for Traefik alone, `2` for a CDN in front of Traefik. Archivr then reads `X-Forwarded-For`, `X-Forwarded-Host` and `X-Forwarded-Proto`.

::: danger Do not set it too high
Too high a number lets clients choose their own address and get around sign-in limits. Use exactly the number of proxies you control.
:::

A Caddy example:

```
archive.example.org {
    reverse_proxy archivr:8080
}
```

An nginx example:

```nginx
server {
    server_name archive.example.org;
    client_max_body_size 100m;

    location / {
        proxy_pass http://archivr:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $remote_addr;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

`client_max_body_size 100m` matches Archivr's 100 MB upload limit.

## Kubernetes

`deploy/k8s/archivr.yaml` is an example with a Traefik `IngressRoute`. It already uses the official image. Replace the placeholders (host, admin email) before applying it. It uses:

- a **StatefulSet** with `replicas: 1`, a 50 GiB `data` volume claim (`/data`) and a 5 GiB `db` volume claim (`/db`, must be non-NFS local/block storage)
- `terminationGracePeriodSeconds: 30`, so running OCR jobs can finish or stop cleanly
- `fsGroup: 1000` for the volume
- a readiness probe on `/healthz`
- a secret for `JWT_SECRET` and `INIT_PASSWORD`

Create the secret first:

```sh
kubectl -n archivr create secret generic archivr-secrets \
  --from-literal=JWT_SECRET="$(openssl rand -hex 32)" \
  --from-literal=INIT_PASSWORD="<first admin password>"
kubectl apply -f deploy/k8s/archivr.yaml
```

Once you can sign in, remove `INIT_PASSWORD` from the secret and from the manifest.

Use a StatefulSet (as in the example) or a Deployment with `strategy: Recreate`, never the default `RollingUpdate`, so that two instances never run against the same data.

## Upgrading

1. Pull the new image, for example `docker pull ghcr.io/ybizeul/archivr:<tag>`.
2. Stop the old container, then start the new one on the same volume. Database migrations are embedded in the binary and run on start, each in its own transaction.
3. At startup, Archivr repairs any interrupted file move (see [Architecture](../architecture#interrupted-moves-and-the-startup-reconciler)).

Take a [backup](./backups) first.

## Resources

The Kubernetes example asks for 100m CPU and 256 MiB of memory, with a 1 GiB memory limit. OCR is the heavy part, and each sign-in password check briefly holds 64 MiB.
