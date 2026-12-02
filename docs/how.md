---
type: Guide
title: Running the Go example
description: "Instructions and Dockerfile setup for running the Relate Go example using a Distroless runtime environment."
tags: ["end-user", "deployment", "docker", "runtime", "devops"]
status: "draft"
generated:
  by: "agent/okf-skill"
  at: "2026-12-02T12:00:00Z"

verified:
  - by: "human:wagnerjt"
    at: "2026-12-02T12:20:00Z"
---

# Running the Go example

The Relate Go client uses cgo and dynamically links `librelate_ffi.so`. The
library in the Linux release archive requires glibc 2.38, so use a builder and
Distroless runtime based on Debian 13 (Trixie), not an older Debian image.

The `.so` is needed both while linking the Go binary and when running it. The
`.a` is not needed for this dynamic-linking setup. The Go client module
provides its own header.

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

## Containerfile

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

## Build and run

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
