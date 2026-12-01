# Stage 1: Builder
FROM golang:1.27.4-trixie AS builder

# Install build tools and download utilities used by setup/build steps.
RUN apt-get update \
    && apt-get install -y --no-install-recommends build-essential curl ca-certificates git make \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Download the Linux FFI library so a fresh clone can build and open the dev container.
ARG RELATE_VERSION=v1.5.0
RUN curl -fsSL "https://github.com/relatedb/relate/releases/download/${RELATE_VERSION}/relate-ffi-x86_64-unknown-linux-gnu.tar.gz" -o /tmp/relate-ffi.tar.gz \
    && mkdir -p /tmp/relate-ffi \
    && tar -xzf /tmp/relate-ffi.tar.gz -C /tmp/relate-ffi --strip-components=1 \
    && cp /tmp/relate-ffi/librelate_ffi.so /usr/local/lib/librelate_ffi.so

# Copy the Go module files
COPY go.mod go.sum main.go ./

# Initialize module and download dependencies
RUN go mod download

# The Go module's cgo directives add -lrelate_ffi; provide the staged library path.
ENV CGO_LDFLAGS="-L/usr/local/lib"

# Build the Go module
RUN go build -o main main.go

# Stage 2: Runtime
# Use a minimal image that supports the C library dependencies
FROM debian:trixie-slim

# Install runtime dependencies for the C library (e.g., libgcc)
RUN apt-get update && apt-get install -y --no-install-recommends libgcc-s1 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy the compiled binary from the builder stage
COPY --from=builder /app/main /app/main

# Copy the Relate library downloaded in the builder stage.
COPY --from=builder /usr/local/lib/librelate_ffi.so /usr/local/lib/

# Set environment variables for the dynamic linker to find the library
ENV LD_LIBRARY_PATH="/usr/local/lib"

# Command to run the application
CMD ["./main"]