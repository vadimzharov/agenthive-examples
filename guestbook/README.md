# Guestbook

A small guestbook: a Go HTTP service that stores entries in Redis.

| Route | What it does |
|---|---|
| `GET /` | The guestbook page |
| `GET /api/entries?limit=N` | The newest entries (default 20) |
| `POST /api/entries` | Add an entry: `{"name": "...", "message": "..."}` |
| `GET /metrics` | Prometheus text metrics |
| `GET /healthz` | Liveness: the process is up |
| `GET /readyz` | Readiness: Redis is reachable |

Configuration: `LISTEN_ADDR` (default `:8080`) and `REDIS_ADDR`
(`host:port`; without it the service keeps entries in memory).

## Develop

```sh
make test      # gofmt, go vet, unit tests
make run       # run locally with the in-memory store
```

## Test on Kubernetes

`make e2e` builds the image with BuildKit, pushes it, deploys Redis and the
guestbook from `deploy/` into a namespace, and checks the API through a
port-forward:

```sh
make e2e IMAGE_REPO=<registry>/<project>/guestbook   # namespace: $K8S_SANDBOX_NAMESPACE
```

The manifests meet the `restricted` Pod Security Standard. `KEEP=1` leaves
the deployment running after the test.
