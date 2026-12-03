---
type: Develop
title: Developer Guide
description: "How to get started developing, testing, and contributing to the okf-relate repository"
tags: ["contribution", "technical", "info"]
status: "stable"
generated:
  by: "agent/okf-skill"
  at: "2026-12-03T19:51:00Z"

verified:
  - by: "human:wagnerjt"
    at: "2026-12-02T12:20:00Z"
---

# Running the Go example

## Dependencies

1. go v1.27.4+
2. CGO and c compiler

> The RelateDB Go client uses cgo and dynamically links `librelate_ffi.so`. The
> library in the Linux release archive requires glibc 2.38, so use a builder and
> Distroless runtime based on Debian 13 (Trixie), not an older Debian image.
> The `.so` is needed both while linking the Go binary and when running it. The
> `.a` is not needed for this dynamic-linking setup. The Go client module
> provides its own header.

To fetch the files, run this:

```sh
export VERSION=v1.5.0
curl -L https://github.com/relatedb/relate/releases/download/$VERSION/relate-ffi-x86_64-unknown-linux-gnu.tar.gz -o relate-ffi-x86_64-unknown-linux-gnu.tar.gz
mkdir -p relate-ffi-x86_64-unknown-linux-gnu
tar -xzf relate-ffi-x86_64-unknown-linux-gnu.tar.gz -C relate-ffi-x86_64-unknown-linux-gnu
```

You should have a directory like:

```tree
/relate
├── main.go
├── Containerfile
└── relate-ffi-x86_64-unknown-linux-gnu/
    └── include/
    └── librelate_ffi.a
    └── librelate_ffi.so
```

## Development Environment

The repository is bind-mounted into `/workspaces/<folder-name>` in the
development container, so edits in VS Code update the local checkout and
remain available after the container is rebuilt. The container includes Go,
CGO build tools, Make, Git, and the Relate FFI library. Using this Linux
environment is recommended because the Go SDK uses CGO.

The repository exposes these Make targets:

```bash
make setup       # download the native Relate FFI library
make deps        # download the FFI library and Go dependencies
make fmt         # format Go source
make fmt-check   # verify Go source formatting
make vet         # run go vet ./...
make test        # run go test -count=1 ./...
make build       # build bin/okf-relate
make run ARGS="help"
make check       # fmt-check, vet, and test
make docker-build
make docker-run
```

### In DevContainer

For the reproducible development environment, open this folder in VS Code and
choose **Dev Containers: Reopen in Container**. In the container terminal,
download the native Relate library and Go dependencies:

```sh
make deps
```

Start an MCP server over this repository's own OKF documentation bundle:

```sh
make run ARGS="mcp --bundle docs --port 8080"
```

Connect an MCP client to `http://127.0.0.1:8080/mcp`. See the [MCP guide](docs/mcp.md)
for client configuration and the [getting-started and usage guide](docs/how.md)
for more bundle and export examples.

### Containerfile

This example expects `go.mod`, `go.sum`, and `main.go` at the repository root,
and the extracted shared library at
`relate-ffi-x86_64-unknown-linux-gnu/librelate_ffi.so`.

```dockerfile
FROM golang:1.27.4-trixie AS builder
RUN apt-get update && apt-get install -y --no-install-recommends build-essential \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /src
COPY go.mod go.sum main.go ./
COPY relate-ffi-x86_64-unknown-linux-gnu/librelate_ffi.so /usr/local/lib/

RUN go mod download
ENV CGO_LDFLAGS="-L/usr/local/lib"
RUN mkdir -p /out && go build -o /out/main ./main.go

# Prepare a volume mount point owned by the Distroless nonroot user (UID 65532).
RUN mkdir -p /data && chown 65532:65532 /data

FROM gcr.io/distroless/cc-debian13:nonroot
WORKDIR /data

COPY --from=builder /out/main /app/main
COPY --from=builder /usr/local/lib/librelate_ffi.so /usr/local/lib/
COPY --from=builder --chown=65532:65532 /data /data

ENV LD_LIBRARY_PATH=/usr/local/lib
VOLUME ["/data"]
ENTRYPOINT ["/app/main"]
```

The `cc-debian13` image supplies the glibc and C/C++ runtime needed by the Go
binary and Relate shared library. The Relate `.so` is copied into the runtime
image and made discoverable through `LD_LIBRARY_PATH`.

## Build and Docker publish

Alternatively, run the project's `docs/` bundle over MCP with Docker Compose:

```bash
docker compose up --build relate-example
```

The MCP endpoint is `http://127.0.0.1:8080/mcp`. To export that bundle once
instead, run the Compose service with the `export` profile:

```bash
docker compose --profile export run --build --rm export-docs
```

The published image is multi-platform for Linux `amd64` and `arm64`. After the
first successful publish, pull and run it with:

```bash
docker pull ghcr.io/wagnerjt/okf-relate:latest
docker run --rm ghcr.io/wagnerjt/okf-relate:latest version
```

Pushes to `main` publish the `main` tag; semantic version tags such as `v1.2.3`
publish `1.2.3`, `1.2`, `1`, and `latest`. The CLI's `version` command reports
the release version, source commit, and UTC image build time.

The container image is also an `okf-relate` CLI entrypoint. To run a different
command, pass it after the image name:

```bash
make docker-build
docker run --rm \
  --mount "type=bind,source=$PWD,target=/workspace" \
  --workdir /workspace \
  okf-relate export relate \
  --bundle testdata/bundles/sample \
  --bundle-id sample \
  --output graph/my_graph.rl
```

With Compose, override the MCP service command to run another CLI command:

```bash
docker compose run --build --rm relate-example version
```

Run these commands from the repository root so the native library is included
in the Docker build context:

```sh
docker build -f Containerfile -t relate-app .
docker run --rm --mount source=relate-data,target=/data relate-app
```

The named volume persists database files between container runs. The example
uses `./my_graph.rl`, which resolves under `/data` because that is the
container's working directory. Remove any startup code that deletes the
database file (such as `os.Remove(storePath)`) if the data should persist.

For a bind mount instead of a named volume, ensure the host directory is
writable by the container's nonroot user. Docker Desktop's bind-mount
permission behavior may differ from Linux.

Distroless images do not include a shell or debugging utilities. Run the
application directly as the entrypoint; for debugging, use a separate
non-Distroless development image.
