# OKF Relate

This repository takes the Open Knowledge Format

This example parses `testdata/bundles/sample` with the OKF Go parser and
upserts its bundle and concepts into a persistent Relate graph. Concepts are
connected to their bundle with `CONTAINS`, and resolvable local Markdown links
become `LINKS_TO` relationships. Concept identity is scoped by the configured
`bundleId` and `conceptId`, so rerunning the example updates the same nodes.

The graph store is `graph/my_graph.rl`. Run the app with:

```bash
go run .
```

The example stores parsed concept metadata, YAML-serialized frontmatter, and
Markdown body. It does not yet create provenance, verification, computation,
or asset nodes from the full model in [docs/graph-spec.md](docs/graph-spec.md).

## Technical Overview

This repository implements the core logic for persisting Open Knowledge Format (OKF) concepts into a graph database (Relate). OKF is a vendor-neutral format that allows metadata, schemata, and computations to be represented as structured Markdown files. This project bridges the gap between unstructured documentation and graph-based knowledge representation.

**Key Concepts:**

*   **Knowledge Bundle:** A collection of OKF concepts.
*   **Concept:** A single unit of knowledge (e.g., a database table, a metric, a playbook) defined by its frontmatter.
*   **Relate Graph:** The persistent store for these concepts and their relationships.

## 🚀 Hackathon Significance

This project was developed as part of the relatedb Hackathon, demonstrating how AI agents can automatically harvest, model, and structure real-world data into a standardized, verifiable knowledge graph using OKF. This capability is crucial for building auditable and trustworthy AI systems, allowing agents to reason over sanctioned data sources (e.g., audited metrics or database schemas).

## Development Environment

Open this repository folder in VS Code, then choose **Dev Containers: Reopen in
Container**. The repository is bind-mounted into `/workspaces/<folder-name>`, so
edits in VS Code update the local checkout and remain available after the container
is rebuilt. Once attached, open a terminal in VS Code to run Make targets. The
container includes Go 1.27, CGO build tools, Make, Git, and the Relate FFI library.
Using this Linux environment is recommended because the Go SDK uses CGO.

The repository exposes standard Make targets:

```bash
make setup       # download the native Relate FFI library
make deps        # download Go dependencies
make fmt         # format Go source
make fmt-check   # verify Go source formatting
make vet         # run go vet ./...
make test        # run go test -count=1 ./...
make build       # build bin/okf-relate
make run         # run the application
make start       # start alias for make run
make check       # fmt-check, vet, and test
make docker-build
make docker-run
```

Alternatively, run the sample bundle export with Docker Compose:

```bash
docker compose up --build
```

The published image is multi-platform for Linux `amd64` and `arm64`. After the
first successful publish, pull and run it with:

```bash
docker pull ghcr.io/wagnerjt/okf-relate:latest
docker run --rm ghcr.io/wagnerjt/okf-relate:latest version
```

Pushes to `main` publish the `main` tag; semantic version tags such as `v1.2.3`
publish `1.2.3`, `1.2`, `1`, and `latest`.
The CLI's `version` command reports the release version, source commit, and UTC
image build time.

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

With Compose, override the sample export command to run another CLI command:

```bash
docker compose run --build --rm relate-example version
```
