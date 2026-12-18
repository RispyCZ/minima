# Minima

Tiny DNS server for local docker compose.

Minima answers **every A query, whatever the name**, with the current IPv4
address(es) of a single target host, typically a compose service name such
as `banna` resolved through Docker's embedded DNS.

- The target is resolved on every query, so a container that is recreated
  with a new IP is picked up immediately.
- Other query types (AAAA, MX, …) get an empty `NOERROR` answer, so clients
  asking for AAAA fall back to A.
- If the target cannot be resolved, the answer is `SERVFAIL`.
- Listens on both UDP and TCP.

## Usage

```sh
minima -target banna [-listen :8953] [-ttl 5]
```

| Flag      | Default | Description                                  |
| --------- | ------- | -------------------------------------------- |
| `-target` |         | Host to resolve, e.g. `banna` (required)     |
| `-listen` | `:8953` | Address to listen on, UDP and TCP            |
| `-ttl`    | `5`     | TTL of the answers in seconds                |

### docker compose

```yaml
services:
  banna:
    image: example/banna

  minima:
    image: ghcr.io/rispycz/minima:v1
    command: ["-target", "banna"]
```

Any other service in the same compose network can now use `minima:8953` as
its resolver, and every name it looks up resolves to `banna`.

To check it from the host, publish the port (for example `"8953:8953/udp"`)
and query any name:

```sh
dig @127.0.0.1 -p 8953 anything.example.com A +short
```

## Development

Requires Go 1.27.

```sh
make test    # go test ./...
make vet     # go vet ./...
make build   # static binary in bin/minima
make run ARGS="-target banna -listen :8953"
```

Build the container image:

```sh
docker build -t minima .
```

## CI

- Pull requests to `main` run `go vet`, `go test` and a build.
- Pushes to `main` build the image, scan it with Trivy (HIGH/CRITICAL), and
  push it to `ghcr.io/<owner>/minima` with the tags `v1` and the commit SHA.
