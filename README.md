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

## Development environment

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

Alternatively, start the containerized application with Docker Compose:

```bash
docker compose up --build
```
