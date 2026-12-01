# Stage 1: Builder
FROM golang:1.27.4-trixie AS builder

# Install necessary build tools for CGO (GCC/Clang and dependencies)
RUN apt-get update && apt-get install -y build-essential git

WORKDIR /app

# IMPORTANT: Copy the Relate C library and headers here.
# You must download the appropriate release archive (e.g., relate-ffi-x86_64-unknown-linux-gnu.tar.gz)
# and extract librelate_ffi into this directory.
COPY ./relate-ffi-x86_64-unknown-linux-gnu/librelate_ffi.so /usr/local/lib/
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

# IMPORTANT: Copy the Relate C library and headers here.
# You must download the appropriate release archive (e.g., relate-ffi-x86_64-unknown-linux-gnu.tar.gz)
# and extract librelate_ffi into this directory.
COPY ./relate-ffi-x86_64-unknown-linux-gnu/librelate_ffi.so /usr/local/lib/

# Set environment variables for the dynamic linker to find the library
ENV LD_LIBRARY_PATH="/usr/local/lib"

# Command to run the application
CMD ["./main"]